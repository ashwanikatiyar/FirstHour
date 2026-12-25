package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

// Journal keeps a permanent record of searches.
type Journal interface {
	// Record saves an event and what it changed, both or neither.
	Record(ctx context.Context, e event.Event) error
	// DeleteDrills removes practice searches that started before a time.
	DeleteDrills(ctx context.Context, before time.Time) (int64, error)
}

// JournalService writes down what happens. It listens like any other
// subscriber, so a slow database can never hold up a phone call.
type JournalService struct {
	log     *slog.Logger
	journal Journal
	keepFor time.Duration
}

// NewJournalService builds the service. KeepFor is how long drills are kept.
func NewJournalService(log *slog.Logger, journal Journal, keepFor time.Duration) *JournalService {
	return &JournalService{log: log, journal: journal, keepFor: keepFor}
}

// Handle records one event, unless it holds what somebody said. The sequence
// numbers of a stored drill therefore have gaps.
func (s *JournalService) Handle(ctx context.Context, e event.Event) error {
	if event.IsPassing(e.Payload.EventType()) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, constants.JournalTimeout)
	defer cancel()
	if err := s.journal.Record(ctx, e); err != nil {
		return fmt.Errorf("record event: %w", err)
	}
	return nil
}

// Clean deletes old drills now and then, until ctx ends.
func (s *JournalService) Clean(ctx context.Context) {
	timer := time.NewTicker(constants.JournalCleanEvery)
	defer timer.Stop()
	for {
		deleted, err := s.journal.DeleteDrills(ctx, time.Now().Add(-s.keepFor))
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			s.log.WarnContext(ctx, "could not delete old drills", slog.Any(constants.LogKeyError, err))
		case deleted > 0:
			s.log.InfoContext(ctx, "deleted old drills", slog.Int64("count", deleted))
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
