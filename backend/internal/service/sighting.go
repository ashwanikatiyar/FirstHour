// Package service runs the use cases of a search. Services depend on the small
// interfaces declared beside them, never on a database or a provider.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

// SightingStore is what the sighting service needs to remember.
type SightingStore interface {
	Search(ctx context.Context, id domain.SearchID) (domain.Search, error)
	// UsableSightings returns every sighting of a search that may still be true.
	UsableSightings(ctx context.Context, id domain.SearchID) ([]domain.Sighting, error)
	// SaveSighting adds a sighting, or replaces the one with the same ID.
	SaveSighting(ctx context.Context, sighting domain.Sighting, assessment domain.Assessment) error
	// Verdict returns what was decided about a sighting, if it is known.
	Verdict(ctx context.Context, id domain.SightingID) (domain.Verdict, bool, error)
	// NotFound counts the reports of one person where nobody was found.
	NotFound(ctx context.Context, search domain.SearchID, by domain.WitnessID) (int, error)
	// MarkNotFound withdraws a sighting that one searcher was sent to check. It
	// returns false for any other, such as one that has been confirmed since.
	MarkNotFound(ctx context.Context, id domain.SightingID) (domain.Sighting, bool, error)
	// SetLastTrusted records where the person was found.
	SetLastTrusted(ctx context.Context, id domain.SearchID, observation domain.Observation) error
}

// SightingService decides how far to trust each reported sighting.
type SightingService struct {
	log    *slog.Logger
	store  SightingStore
	events event.Publisher
	rules  domain.ScoringRules
}

// NewSightingService builds the service.
func NewSightingService(log *slog.Logger, store SightingStore, events event.Publisher, rules domain.ScoringRules) *SightingService {
	return &SightingService{log: log, store: store, events: events, rules: rules}
}

// Handle scores reported sightings and withdraws those that lead nowhere.
func (s *SightingService) Handle(ctx context.Context, e event.Event) error {
	switch payload := e.Payload.(type) {
	case event.SightingReported:
		return s.score(ctx, payload.Sighting)
	case event.PlaceEmpty:
		return s.withdraw(ctx, payload)
	}
	return nil
}

func (s *SightingService) withdraw(ctx context.Context, empty event.PlaceEmpty) error {
	sighting, withdrawn, err := s.store.MarkNotFound(ctx, empty.Redirect.SightingID)
	if err != nil {
		return fmt.Errorf("withdraw sighting: %w", err)
	}
	if !withdrawn {
		return nil
	}
	return s.events.Publish(ctx, sighting.SearchID, event.SightingNotFound{Sighting: sighting, By: empty.CallID})
}

func (s *SightingService) score(ctx context.Context, sighting domain.Sighting) error {
	search, err := s.store.Search(ctx, sighting.SearchID)
	if err != nil {
		return fmt.Errorf("load search: %w", err)
	}
	earlier, err := s.store.UsableSightings(ctx, sighting.SearchID)
	if err != nil {
		return fmt.Errorf("load sightings: %w", err)
	}

	if known, repeats := s.rules.Repeats(sighting, earlier); repeats {
		sighting.ID = known.ID
	}
	before, known, err := s.store.Verdict(ctx, sighting.ID)
	if err != nil {
		return fmt.Errorf("load verdict: %w", err)
	}
	notFound, err := s.store.NotFound(ctx, sighting.SearchID, sighting.Source())
	if err != nil {
		return fmt.Errorf("count reports that led nowhere: %w", err)
	}

	assessment := s.rules.Assess(sighting, search.LastTrusted, earlier, notFound, time.Now())
	if err := s.store.SaveSighting(ctx, sighting, assessment); err != nil {
		return fmt.Errorf("save sighting: %w", err)
	}
	if assessment.Verdict == domain.VerdictConfirmed {
		seen := domain.Observation{Point: sighting.Point, Place: sighting.Place, At: sighting.SeenAt}
		if err := s.store.SetLastTrusted(ctx, sighting.SearchID, seen); err != nil {
			return fmt.Errorf("update last trusted place: %w", err)
		}
	}
	if known && before == assessment.Verdict {
		return nil // the caller only added detail, and nothing changes because of it
	}
	s.log.InfoContext(ctx, "sighting scored",
		slog.String("sighting_id", string(sighting.ID)),
		slog.Int("score", assessment.Score),
		slog.String("verdict", string(assessment.Verdict)),
	)
	return s.events.Publish(ctx, sighting.SearchID, event.SightingScored{Sighting: sighting, Assessment: assessment})
}
