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
	// DeleteOld removes drills, and searches for real people, that started before
	// a time. It returns how many there were.
	DeleteOld(ctx context.Context, drillsBefore, searchesBefore time.Time) (int64, error)
}

// JournalService writes down what happens. It listens like any other
// subscriber, so a slow database can never hold up a phone call.
type JournalService struct {
	log          *slog.Logger
	journal      Journal
	keepDrills   time.Duration
	keepSearches time.Duration
}

// NewJournalService builds the service. The times say how long each
// kind of search is kept.
func NewJournalService(log *slog.Logger, journal Journal, keepDrills, keepSearches time.Duration) *JournalService {
	return &JournalService{log: log, journal: journal, keepDrills: keepDrills, keepSearches: keepSearches}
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

// Clean deletes old searches now and then, until ctx ends.
func (s *JournalService) Clean(ctx context.Context) {
	timer := time.NewTicker(constants.JournalCleanEvery)
	defer timer.Stop()
	for {
		deleted, err := s.journal.DeleteOld(ctx, time.Now().Add(-s.keepDrills), time.Now().Add(-s.keepSearches))
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			s.log.WarnContext(ctx, "could not delete old searches", slog.Any(constants.LogKeyError, err))
		case deleted > 0:
			s.log.InfoContext(ctx, "deleted old searches", slog.Int64("count", deleted))
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
