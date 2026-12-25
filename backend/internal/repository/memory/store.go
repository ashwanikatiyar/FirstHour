// Package memory keeps searches in memory, for tests and simulation.
package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
)

// Store holds everything about every search.
type Store struct {
	mu        sync.RWMutex
	searches  map[domain.SearchID]domain.Search
	searchers map[domain.SearchID][]domain.Searcher
	sightings []scored
	redirects []domain.Redirect
	calls     map[domain.CallID]domain.Call
	usage     map[domain.CallID]domain.Usage
}

type scored struct {
	sighting domain.Sighting
	verdict  domain.Verdict
}

var (
	_ service.SightingStore = (*Store)(nil)
	_ service.RedirectStore = (*Store)(nil)
	_ service.RosterStore   = (*Store)(nil)
	_ service.DrillStore    = (*Store)(nil)
	_ service.CallStore     = (*Store)(nil)
	_ service.UsageStore    = (*Store)(nil)
)

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{
		searches:  make(map[domain.SearchID]domain.Search),
		searchers: make(map[domain.SearchID][]domain.Searcher),
		calls:     make(map[domain.CallID]domain.Call),
		usage:     make(map[domain.CallID]domain.Usage),
	}
}

// SaveSearch adds or replaces a search.
func (s *Store) SaveSearch(_ context.Context, search domain.Search) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.searches[search.ID] = search
	return nil
}

// Search returns one search.
func (s *Store) Search(_ context.Context, id domain.SearchID) (domain.Search, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	search, found := s.searches[id]
	if !found {
		return domain.Search{}, apperror.New(apperror.CodeNotFound, "This search does not exist or has ended.")
	}
	return search, nil
}

// LatestDrill returns the newest drill that began after the given time.
func (s *Store) LatestDrill(_ context.Context, after time.Time) (domain.Search, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest domain.Search
	for _, search := range s.searches {
		if search.IsDrill && search.StartedAt.After(after) && search.StartedAt.After(latest.StartedAt) {
			latest = search
		}
	}
	return latest, latest.ID != "", nil
}

// SaveCall adds or replaces a call.
func (s *Store) SaveCall(_ context.Context, call domain.Call) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls[call.ID] = call
	return nil
}

// Call returns one call.
func (s *Store) Call(_ context.Context, id domain.CallID) (domain.Call, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	call, found := s.calls[id]
	if !found {
		return domain.Call{}, apperror.New(apperror.CodeNotFound, "This call does not exist.")
	}
	return call, nil
}

// CallByProvider returns the call the phone company knows by this name.
func (s *Store) CallByProvider(_ context.Context, providerID string) (domain.Call, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, call := range s.calls {
		if call.ProviderID == providerID {
			return call, true, nil
		}
	}
	return domain.Call{}, false, nil
}

// SetLastTrusted moves the place the search works from.
func (s *Store) SetLastTrusted(_ context.Context, id domain.SearchID, observation domain.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	search, found := s.searches[id]
	if !found {
		return apperror.New(apperror.CodeNotFound, "This search does not exist or has ended.")
	}
	search.LastTrusted = observation
	s.searches[id] = search
	return nil
}

// AddSearcher records that a neighbor is out looking, or moves them if known.
func (s *Store) AddSearcher(_ context.Context, id domain.SearchID, searcher domain.Searcher) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, known := range s.searchers[id] {
		if known.CallID == searcher.CallID {
			s.searchers[id][i] = searcher
			return nil
		}
	}
	s.searchers[id] = append(s.searchers[id], searcher)
	return nil
}

// UncheckedSighting returns the newest sighting that nobody was sent to.
func (s *Store) UncheckedSighting(_ context.Context, id domain.SearchID) (domain.Sighting, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, saved := range slices.Backward(s.sightings) {
		sent := slices.ContainsFunc(s.redirects, func(r domain.Redirect) bool { return r.SightingID == saved.sighting.ID })
		if saved.sighting.SearchID == id && saved.verdict == domain.VerdictCheck && !sent {
			return saved.sighting, true, nil
		}
	}
	return domain.Sighting{}, false, nil
}

// RemoveSearcher records that a neighbor stopped looking.
func (s *Store) RemoveSearcher(_ context.Context, id domain.CallID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for searchID, searchers := range s.searchers {
		s.searchers[searchID] = slices.DeleteFunc(searchers, func(searcher domain.Searcher) bool {
			return searcher.CallID == id
		})
	}
	return nil
}

// ActiveSearchers returns everyone who is out looking.
func (s *Store) ActiveSearchers(_ context.Context, id domain.SearchID) ([]domain.Searcher, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.searchers[id]), nil
}

// SaveSighting records a sighting and what was decided about it.
func (s *Store) SaveSighting(_ context.Context, sighting domain.Sighting, assessment domain.Assessment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sightings = append(s.sightings, scored{sighting: sighting, verdict: assessment.Verdict})
	return nil
}

// Sighting returns one sighting.
func (s *Store) Sighting(_ context.Context, id domain.SightingID) (domain.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, saved := range s.sightings {
		if saved.sighting.ID == id {
			return saved.sighting, nil
		}
	}
	return domain.Sighting{}, apperror.New(apperror.CodeNotFound, "This sighting does not exist.")
}

// UsableSightings returns every sighting of a search that was not rejected.
func (s *Store) UsableSightings(_ context.Context, id domain.SearchID) ([]domain.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var usable []domain.Sighting
	for _, saved := range s.sightings {
		if saved.sighting.SearchID == id && saved.verdict != domain.VerdictRejected {
			usable = append(usable, saved.sighting)
		}
	}
	return usable, nil
}

// SaveRedirect records an order to a searcher.
func (s *Store) SaveRedirect(_ context.Context, redirect domain.Redirect) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.redirects = append(s.redirects, redirect)
	return nil
}

// RedirectsFor returns every order given because of one sighting.
func (s *Store) RedirectsFor(_ context.Context, id domain.SightingID) ([]domain.Redirect, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var found []domain.Redirect
	for _, redirect := range s.redirects {
		if redirect.SightingID == id {
			found = append(found, redirect)
		}
	}
	return found, nil
}

// Reserve sets minutes aside for a call, unless that would pass a limit.
func (s *Store) Reserve(_ context.Context, usage domain.Usage, limits domain.UsageLimits) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var today, ever int
	for _, other := range s.usage {
		ever += other.Minutes
		if other.Day.Equal(usage.Day) {
			today += other.Minutes
		}
	}
	if !limits.Allow(today, ever, usage.Minutes) {
		return false, nil
	}
	s.usage[usage.CallID] = usage
	return true, nil
}

// Settle lowers what a call set aside to what it really used.
func (s *Store) Settle(_ context.Context, callID domain.CallID, minutes int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if usage, found := s.usage[callID]; found {
		usage.Minutes = min(usage.Minutes, minutes)
		s.usage[callID] = usage
	}
	return nil
}
