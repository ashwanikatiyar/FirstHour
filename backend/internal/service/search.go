package service

import (
	"context"
	"fmt"
	"log/slog"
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

// SearchService runs searches for real people. The worst misuse of this service
// would be to look for somebody who does not want to be found, so a search needs
// a person whose family registered them in advance, and the family's passphrase.
type SearchService struct {
	log       *slog.Logger
	community domain.Community
	store     SearchStore
	neighbors NeighborStore
	caller    NeighborCaller
	events    event.Publisher

	starting sync.Mutex // one person has one search at a time
}

// NewSearchService builds the service for one community.
func NewSearchService(log *slog.Logger, community domain.Community, store SearchStore, neighbors NeighborStore, caller NeighborCaller, events event.Publisher) *SearchService {
	return &SearchService{log: log, community: community, store: store, neighbors: neighbors, caller: caller, events: events}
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
	search := domain.Search{
		ID: domain.SearchID(id.New(constants.IDPrefixSearch)), Profile: profile.ID,
		Subject:     profile.Subject.Wearing(tidy(request.Wearing)),
		LastTrusted: domain.Observation{Point: last.Point, Place: last.Name, At: now.Add(-request.Ago)},
		Landmarks:   s.community.PlacesFor(profile), Family: &profile.Family, StartedAt: now,
	}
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
