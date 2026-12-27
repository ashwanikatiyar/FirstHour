package memory

import (
	"context"
	"maps"
	"slices"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
)

var (
	_ service.NeighborStore = (*Store)(nil)
	_ service.SignUpStore   = (*Store)(nil)
)

// SaveNeighbor adds somebody, or replaces whoever has the same phone.
func (s *Store) SaveNeighbor(_ context.Context, neighbor domain.Neighbor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.neighbors = slices.DeleteFunc(s.neighbors, func(known domain.Neighbor) bool { return known.Phone == neighbor.Phone })
	s.neighbors = append(s.neighbors, neighbor)
	return nil
}

// Neighbors returns everybody on the list.
func (s *Store) Neighbors(context.Context) ([]domain.Neighbor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.neighbors), nil
}

// NeighborByPhone finds somebody by their number.
func (s *Store) NeighborByPhone(_ context.Context, phone domain.PhoneNumber) (domain.Neighbor, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, neighbor := range s.neighbors {
		if neighbor.Phone == phone {
			return neighbor, true, nil
		}
	}
	return domain.Neighbor{}, false, nil
}

// DeleteNeighbor takes somebody off the list.
func (s *Store) DeleteNeighbor(_ context.Context, id domain.NeighborID) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := len(s.neighbors)
	s.neighbors = slices.DeleteFunc(s.neighbors, func(known domain.Neighbor) bool { return known.ID == id })
	return len(s.neighbors) < before, nil
}

// SaveSignUp keeps a sign-up until it is confirmed.
func (s *Store) SaveSignUp(_ context.Context, signUp domain.SignUp) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.signUps[signUp.Code] = signUp
	return nil
}

// SignUps returns every sign-up, in no particular order.
func (s *Store) SignUps(context.Context) ([]domain.SignUp, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Collect(maps.Values(s.signUps)), nil
}

// DeleteSignUp forgets a sign-up.
func (s *Store) DeleteSignUp(_ context.Context, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.signUps, code)
	return nil
}
