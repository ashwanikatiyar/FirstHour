package service

import (
	"context"
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

// RosterStore is what the roster service needs to change.
type RosterStore interface {
	RemoveSearcher(ctx context.Context, id domain.CallID) error
}

// RosterService keeps the list of people who are out looking up to date.
type RosterService struct{ store RosterStore }

// NewRosterService builds the service.
func NewRosterService(store RosterStore) *RosterService { return &RosterService{store: store} }

// Handle removes a searcher when their call ends.
func (s *RosterService) Handle(ctx context.Context, e event.Event) error {
	ended, ok := e.Payload.(event.CallEnded)
	if !ok {
		return nil
	}
	if err := s.store.RemoveSearcher(ctx, ended.CallID); err != nil {
		return fmt.Errorf("remove searcher: %w", err)
	}
	return nil
}
