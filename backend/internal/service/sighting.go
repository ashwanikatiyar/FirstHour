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
	// UsableSightings returns every sighting of a search that was not rejected.
	UsableSightings(ctx context.Context, id domain.SearchID) ([]domain.Sighting, error)
	SaveSighting(ctx context.Context, sighting domain.Sighting, assessment domain.Assessment) error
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

// Handle scores a reported sighting and announces the result.
func (s *SightingService) Handle(ctx context.Context, e event.Event) error {
	reported, ok := e.Payload.(event.SightingReported)
	if !ok {
		return nil
	}
	sighting := reported.Sighting

	search, err := s.store.Search(ctx, e.SearchID)
	if err != nil {
		return fmt.Errorf("load search: %w", err)
	}
	earlier, err := s.store.UsableSightings(ctx, e.SearchID)
	if err != nil {
		return fmt.Errorf("load sightings: %w", err)
	}

	assessment := s.rules.Assess(sighting, search.LastTrusted, earlier, time.Now())
	if err := s.store.SaveSighting(ctx, sighting, assessment); err != nil {
		return fmt.Errorf("save sighting: %w", err)
	}
	if assessment.Verdict == domain.VerdictConfirmed {
		seen := domain.Observation{Point: sighting.Point, Place: sighting.Place, At: sighting.SeenAt}
		if err := s.store.SetLastTrusted(ctx, e.SearchID, seen); err != nil {
			return fmt.Errorf("update last trusted place: %w", err)
		}
	}
	s.log.InfoContext(ctx, "sighting scored",
		slog.String("sighting_id", string(sighting.ID)),
		slog.Int("score", assessment.Score),
		slog.String("verdict", string(assessment.Verdict)),
	)
	return s.events.Publish(ctx, e.SearchID, event.SightingScored{Sighting: sighting, Assessment: assessment})
}
