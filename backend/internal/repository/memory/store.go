// Package memory keeps searches in memory, for tests and simulation.
package memory

import (
	"context"
	"maps"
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
	drills    map[domain.SearchID]domain.Drill
	families  map[domain.SearchID]bool // whose family is being connected
	neighbors []domain.Neighbor
	signUps   map[string]domain.SignUp
}

type scored struct {
	sighting domain.Sighting
	verdict  domain.Verdict
}

var (
	_ service.SightingStore = (*Store)(nil)
	_ service.RedirectStore = (*Store)(nil)
	_ service.RosterStore   = (*Store)(nil)
	_ service.FamilyStore   = (*Store)(nil)
	_ service.DrillStore    = (*Store)(nil)
	_ service.SearchStore   = (*Store)(nil)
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
		drills:    make(map[domain.SearchID]domain.Drill),
		families:  make(map[domain.SearchID]bool),
		signUps:   make(map[string]domain.SignUp),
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

// SaveDrill adds a drill.
func (s *Store) SaveDrill(_ context.Context, drill domain.Drill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drills[drill.SearchID] = drill
	return nil
}

// Drills returns every drill, in no particular order.
func (s *Store) Drills(context.Context) ([]domain.Drill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Collect(maps.Values(s.drills)), nil
}

// DeleteSearch forgets a search and everything in it. Call minutes stay,
// because the total limit counts every call ever made.
func (s *Store) DeleteSearch(_ context.Context, id domain.SearchID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.searches, id)
	delete(s.searchers, id)
	delete(s.drills, id)
	delete(s.families, id)
	maps.DeleteFunc(s.calls, func(_ domain.CallID, call domain.Call) bool { return call.SearchID == id })
	s.sightings = slices.DeleteFunc(s.sightings, func(saved scored) bool { return saved.sighting.SearchID == id })
	s.redirects = slices.DeleteFunc(s.redirects, func(redirect domain.Redirect) bool { return redirect.SearchID == id })
	return nil
}

// SaveCall adds or replaces a call.
func (s *Store) SaveCall(_ context.Context, call domain.Call) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls[call.ID] = call
	return nil
}

// DeleteCall forgets a call that is over.
func (s *Store) DeleteCall(_ context.Context, id domain.CallID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.calls, id)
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

// HasCall reports whether somebody already has a call in a search.
func (s *Store) HasCall(_ context.Context, id domain.SearchID, witness domain.WitnessID) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, call := range s.calls {
		if call.SearchID == id && call.Witness == witness {
			return true, nil
		}
	}
	return false, nil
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

// RealSearches returns every search that is not a drill, newest first.
func (s *Store) RealSearches(context.Context) ([]domain.Search, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var searches []domain.Search
	for _, search := range s.searches {
		if !search.IsDrill {
			searches = append(searches, search)
		}
	}
	slices.SortFunc(searches, func(a, b domain.Search) int { return b.StartedAt.Compare(a.StartedAt) })
	return searches, nil
}

// CloseSearch returns false if the search was closed already.
func (s *Store) CloseSearch(_ context.Context, id domain.SearchID, at time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	search, found := s.searches[id]
	if !found || !search.ClosedAt.IsZero() {
		return false, nil
	}
	search.ClosedAt = at
	s.searches[id] = search
	return true, nil
}

// SetLastTrusted records where the person was found.
func (s *Store) SetLastTrusted(_ context.Context, id domain.SearchID, observation domain.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	search, found := s.searches[id]
	if !found {
		return apperror.New(apperror.CodeNotFound, "This search does not exist or has ended.")
	}
	search.LastTrusted, search.Found = observation, true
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

// SaveSighting records a sighting and what was decided about it. It replaces the
// one with the same ID.
func (s *Store) SaveSighting(_ context.Context, sighting domain.Sighting, assessment domain.Assessment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	saved := scored{sighting: sighting, verdict: assessment.Verdict}
	if i := s.indexOf(sighting.ID); i >= 0 {
		s.sightings[i] = saved
	} else {
		s.sightings = append(s.sightings, saved)
	}
	return nil
}

// Verdict returns what was decided about a sighting, if it is known.
func (s *Store) Verdict(_ context.Context, id domain.SightingID) (domain.Verdict, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if i := s.indexOf(id); i >= 0 {
		return s.sightings[i].verdict, true, nil
	}
	return "", false, nil
}

func (s *Store) indexOf(id domain.SightingID) int {
	return slices.IndexFunc(s.sightings, func(saved scored) bool { return saved.sighting.ID == id })
}

// Sighting returns one sighting.
func (s *Store) Sighting(_ context.Context, id domain.SightingID) (domain.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if i := s.indexOf(id); i >= 0 {
		return s.sightings[i].sighting, nil
	}
	return domain.Sighting{}, apperror.New(apperror.CodeNotFound, "This sighting does not exist.")
}

// UsableSightings returns every sighting of a search that may still be true.
func (s *Store) UsableSightings(_ context.Context, id domain.SearchID) ([]domain.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var usable []domain.Sighting
	for _, saved := range s.sightings {
		if saved.sighting.SearchID == id && saved.verdict != domain.VerdictRejected && saved.verdict != domain.VerdictNotFound {
			usable = append(usable, saved.sighting)
		}
	}
	return usable, nil
}

// NotFound counts the reports of one person where nobody was found.
func (s *Store) NotFound(_ context.Context, search domain.SearchID, by domain.WitnessID) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, saved := range s.sightings {
		if saved.sighting.SearchID == search && saved.sighting.Source() == by && saved.verdict == domain.VerdictNotFound {
			count++
		}
	}
	return count, nil
}

// MarkNotFound withdraws a sighting that one searcher was sent to check.
func (s *Store) MarkNotFound(_ context.Context, id domain.SightingID) (domain.Sighting, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indexOf(id)
	if i < 0 || s.sightings[i].verdict != domain.VerdictCheck {
		return domain.Sighting{}, false, nil
	}
	s.sightings[i].verdict = domain.VerdictNotFound
	return s.sightings[i].sighting, true, nil
}

// LeadsFollowed returns the sightings that this caller was sent to check.
func (s *Store) LeadsFollowed(_ context.Context, by domain.CallID) ([]domain.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var leads []domain.Sighting
	for _, redirect := range s.redirects {
		for _, saved := range s.sightings {
			if redirect.CallID == by && saved.sighting.ID == redirect.SightingID {
				leads = append(leads, saved.sighting)
			}
		}
	}
	return leads, nil
}

// SaveRedirect records an order to a searcher.
func (s *Store) SaveRedirect(_ context.Context, redirect domain.Redirect) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.redirects = append(s.redirects, redirect)
	return nil
}

// ForgetRedirect removes an order that was never heard.
func (s *Store) ForgetRedirect(_ context.Context, id domain.RedirectID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.redirects = slices.DeleteFunc(s.redirects, func(redirect domain.Redirect) bool { return redirect.ID == id })
	return nil
}

// Redirects returns every order of a search.
func (s *Store) Redirects(_ context.Context, id domain.SearchID) ([]domain.Redirect, error) {
	return s.redirectsWhere(func(redirect domain.Redirect) bool { return redirect.SearchID == id }), nil
}

// RedirectsFor returns every order given because of one sighting.
func (s *Store) RedirectsFor(_ context.Context, id domain.SightingID) ([]domain.Redirect, error) {
	return s.redirectsWhere(func(redirect domain.Redirect) bool { return redirect.SightingID == id }), nil
}

func (s *Store) redirectsWhere(match func(domain.Redirect) bool) []domain.Redirect {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var found []domain.Redirect
	for _, redirect := range s.redirects {
		if match(redirect) {
			found = append(found, redirect)
		}
	}
	return found
}

// ClaimFamily returns false if somebody is already being connected.
func (s *Store) ClaimFamily(_ context.Context, id domain.SearchID) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	first := !s.families[id]
	s.families[id] = true
	return first, nil
}

// ReleaseFamily lets another finder be connected.
func (s *Store) ReleaseFamily(_ context.Context, id domain.SearchID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.families, id)
	return nil
}

// Reserve sets minutes aside for a call, unless that would pass a limit.
func (s *Store) Reserve(_ context.Context, usage domain.Usage, limits domain.UsageLimits) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	today, ever := s.used(usage.Day)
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

// Used returns the minutes counted on one day and ever.
func (s *Store) Used(_ context.Context, day time.Time) (today, ever int, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	today, ever = s.used(day)
	return today, ever, nil
}

func (s *Store) used(day time.Time) (today, ever int) {
	for _, usage := range s.usage {
		ever += usage.Minutes
		if usage.Day.Equal(day) {
			today += usage.Minutes
		}
	}
	return today, ever
}
