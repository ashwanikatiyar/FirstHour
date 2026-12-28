package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/passphrase"
)

// SearchStore is what the search service needs to remember.
type SearchStore interface {
	SaveSearch(ctx context.Context, search domain.Search) error
	// RealSearches returns every search that is not a drill, newest first.
	RealSearches(ctx context.Context) ([]domain.Search, error)
	// CloseSearch returns false if the search was closed already.
	CloseSearch(ctx context.Context, id domain.SearchID, at time.Time) (bool, error)
	DeleteSearch(ctx context.Context, id domain.SearchID) error
}

// NeighborCaller places calls about a search. It returns at once and calls in
// the given order.
type NeighborCaller interface {
	CallPeople(ctx context.Context, id domain.SearchID, people []domain.Callee)
}

// SearchArchive keeps what is needed to go on with a search after a restart.
type SearchArchive interface {
	// OpenSearches returns searches that began after a time and never ended.
	OpenSearches(ctx context.Context, after time.Time) ([]domain.OpenSearch, error)
	// ClaimRecall returns true once for each search that still goes on.
	ClaimRecall(ctx context.Context, id domain.SearchID) (bool, error)
}

// SearchService runs searches for real people. The worst misuse of this service
// would be to look for somebody who does not want to be found, so a search needs
// a person whose family registered them in advance, and the family's passphrase.
type SearchService struct {
	log       *slog.Logger
	community domain.Community
	store     SearchStore
	neighbors NeighborStore
	caller    NeighborCaller
	events    event.Bus
	archive   SearchArchive // nil if nothing outlives this server
	recall    time.Duration

	starting sync.Mutex // one person has one search at a time
	restored bool       // guarded by starting
}

// NewSearchService builds the service for one community. Archive may be nil.
// Recall is how long to wait after a restart before neighbors are called back.
func NewSearchService(log *slog.Logger, community domain.Community, store SearchStore, neighbors NeighborStore, caller NeighborCaller, events event.Bus, archive SearchArchive, recall time.Duration) *SearchService {
	return &SearchService{
		log: log, community: community, store: store, neighbors: neighbors, caller: caller, events: events,
		archive: archive, recall: recall, restored: archive == nil,
	}
}

// Start begins a search and calls the neighbors, closest first. If a search for
// this person is open already, it returns that one, so a relative can come back
// to it from another device.
func (s *SearchService) Start(ctx context.Context, request domain.SearchRequest) (domain.Search, error) {
	profile, known := s.community.Profile(request.Profile)
	if !known && len(s.community.Profiles) > 0 { // takes as long as a wrong passphrase
		profile = s.community.Profiles[0]
	}
	if !passphrase.Matches(profile.Passphrase, request.Passphrase) || !known {
		s.log.WarnContext(ctx, "refused to start a search")
		return domain.Search{}, apperror.New(apperror.CodeForbidden, "This name and passphrase do not belong together. Check both and try again. In an emergency, call 911 first.")
	}
	last, err := s.check(request)
	if err != nil {
		return domain.Search{}, err
	}

	s.starting.Lock()
	defer s.starting.Unlock()
	searches, err := s.store.RealSearches(ctx)
	if err != nil {
		return domain.Search{}, fmt.Errorf("list searches: %w", err)
	}
	for _, search := range searches {
		if search.Profile == profile.ID && search.ClosedAt.IsZero() {
			return search, nil
		}
	}

	now := time.Now()
	search := s.describe(profile, domain.OpenSearch{
		ID: domain.SearchID(id.New(constants.IDPrefixSearch)), Wearing: tidy(request.Wearing), StartedAt: now,
		LastTrusted: domain.Observation{Point: last.Point, Place: last.Name, At: now.Add(-request.Ago)},
	})
	neighbors, err := s.neighbors.Neighbors(ctx)
	if err != nil {
		return domain.Search{}, fmt.Errorf("list neighbors: %w", err)
	}
	if err := s.store.SaveSearch(ctx, search); err != nil {
		return domain.Search{}, fmt.Errorf("save search: %w", err)
	}
	if err := s.events.Publish(ctx, search.ID, event.SearchStarted{Search: search}); err != nil {
		return domain.Search{}, fmt.Errorf("announce search: %w", err)
	}
	s.log.InfoContext(ctx, "a real search began", slog.String(constants.LogKeySearchID, string(search.ID)), slog.Int("neighbors", len(neighbors)))
	s.caller.CallPeople(ctx, search.ID, s.community.Callees(neighbors, last.Point))
	return search, nil
}

// describe completes a search with what the community knows about the person.
func (s *SearchService) describe(profile domain.Profile, open domain.OpenSearch) domain.Search {
	return domain.Search{
		ID: open.ID, Profile: profile.ID, Wearing: open.Wearing, Subject: profile.Subject.Wearing(open.Wearing),
		LastTrusted: open.LastTrusted, Found: open.Found, StartedAt: open.StartedAt,
		Landmarks: s.community.PlacesFor(profile), Family: &profile.Family,
	}
}

// Restore goes on with the searches that were open when a server stopped. The
// calls of that time are lost, so neighbors are called back after a while, unless
// ctx ends first. Calling Restore again does nothing once it has worked.
func (s *SearchService) Restore(ctx context.Context) error {
	s.starting.Lock()
	defer s.starting.Unlock()
	if s.restored {
		return nil
	}
	loadCtx, cancel := context.WithTimeout(ctx, constants.SearchRestoreTimeout)
	defer cancel()
	open, err := s.archive.OpenSearches(loadCtx, time.Now().Add(-constants.SearchLongest))
	if err != nil {
		return fmt.Errorf("load open searches: %w", err)
	}
	running, err := s.store.RealSearches(ctx)
	if err != nil {
		return fmt.Errorf("list searches: %w", err)
	}
	for _, kept := range open {
		if slices.ContainsFunc(running, func(r domain.Search) bool { return r.Profile == kept.Profile && r.ClosedAt.IsZero() }) {
			continue // the family could not wait for the database and began again
		}
		profile, known := s.community.Profile(kept.Profile)
		if !known {
			s.log.WarnContext(ctx, "a search is not restored, because the person is no longer registered", slog.String(constants.LogKeySearchID, string(kept.ID)))
			continue
		}
		search := s.describe(profile, kept)
		if err := s.store.SaveSearch(ctx, search); err != nil {
			return fmt.Errorf("save search: %w", err)
		}
		// The last server may still be writing down its final events.
		s.events.Resume(search.ID, kept.LastSequence+constants.SearchSequenceGap)
		if err := s.events.Publish(ctx, search.ID, event.SearchStarted{Search: search, Resumed: true}); err != nil {
			return fmt.Errorf("announce search: %w", err)
		}
		s.log.InfoContext(ctx, "a search goes on after a restart", slog.String(constants.LogKeySearchID, string(search.ID)))
		go s.callBack(ctx, search)
	}
	s.restored = true
	return nil
}

// callBack calls the neighbors again whose calls were lost. It waits, because a
// new server often starts while the last one is still talking to them. A server
// that keeps crashing must not keep calling, so this happens once per search.
func (s *SearchService) callBack(ctx context.Context, search domain.Search) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(s.recall):
	}
	if err := s.callBackNow(ctx, search); err != nil && ctx.Err() == nil {
		s.log.ErrorContext(ctx, "could not call the neighbors back", slog.Any(constants.LogKeyError, err))
	}
}

func (s *SearchService) callBackNow(ctx context.Context, search domain.Search) error {
	ctx, cancel := context.WithTimeout(ctx, constants.SearchRestoreTimeout)
	defer cancel()
	open, err := s.archive.OpenSearches(ctx, search.StartedAt.Add(-time.Second))
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(open, func(kept domain.OpenSearch) bool { return kept.ID == search.ID }) {
		return s.Close(ctx, search.ID) // the family ended it on the last server
	}
	claimed, err := s.archive.ClaimRecall(ctx, search.ID)
	if err != nil || !claimed {
		return err
	}
	neighbors, err := s.neighbors.Neighbors(ctx)
	if err != nil {
		return fmt.Errorf("list neighbors: %w", err)
	}
	s.caller.CallPeople(ctx, search.ID, s.community.Callees(neighbors, search.LastTrusted.Point))
	return nil
}

func (s *SearchService) check(request domain.SearchRequest) (domain.Landmark, error) {
	var fields []apperror.Field
	last, known := s.community.Place(request.LastSeen)
	if !known {
		fields = append(fields, apperror.Field{Name: "last_seen", Reason: "choose one of the places"})
	}
	if request.Ago < 0 || request.Ago > constants.SearchOldest {
		fields = append(fields, apperror.Field{Name: "minutes_ago", Reason: "must be between now and one day ago"})
	}
	if length := utf8.RuneCountInString(tidy(request.Wearing)); length == 0 || length > constants.WearingLongest {
		fields = append(fields, apperror.Field{Name: "wearing", Reason: fmt.Sprintf("describe the clothes in at most %d characters", constants.WearingLongest)})
	}
	if len(fields) > 0 {
		return domain.Landmark{}, apperror.Invalid("The search could not start.", fields...)
	}
	return last, nil
}

// Close ends a search. Everybody who is still on the phone is told.
func (s *SearchService) Close(ctx context.Context, id domain.SearchID) error {
	first, err := s.store.CloseSearch(ctx, id, time.Now())
	if err != nil {
		return fmt.Errorf("close search: %w", err)
	}
	if !first {
		return nil
	}
	return s.events.Publish(ctx, id, event.SearchClosed{})
}

// Clean closes searches that were forgotten and forgets those that are closed,
// until ctx ends.
func (s *SearchService) Clean(ctx context.Context) {
	ticker := time.NewTicker(constants.SearchCleanEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.cleanOnce(ctx); err != nil {
				s.log.ErrorContext(ctx, "could not clean up searches", slog.Any(constants.LogKeyError, err))
			}
		}
	}
}

func (s *SearchService) cleanOnce(ctx context.Context) error {
	if err := s.Restore(ctx); err != nil { // the database was not ready when the server started
		return err
	}
	searches, err := s.store.RealSearches(ctx)
	if err != nil {
		return fmt.Errorf("list searches: %w", err)
	}
	for _, search := range searches {
		switch {
		case search.ClosedAt.IsZero() && time.Since(search.StartedAt) > constants.SearchLongest:
			err = s.Close(ctx, search.ID)
		case !search.ClosedAt.IsZero() && time.Since(search.ClosedAt) > constants.SearchKeepClosed:
			err = s.store.DeleteSearch(ctx, search.ID) // by now its last calls are over and counted
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func tidy(text string) string { return strings.Join(strings.Fields(text), " ") }
