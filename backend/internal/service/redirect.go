package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// RedirectStore is what the redirect service needs to remember.
type RedirectStore interface {
	Search(ctx context.Context, id domain.SearchID) (domain.Search, error)
	Sighting(ctx context.Context, id domain.SightingID) (domain.Sighting, error)
	ActiveSearchers(ctx context.Context, id domain.SearchID) ([]domain.Searcher, error)
	SaveRedirect(ctx context.Context, redirect domain.Redirect) error
	RedirectsFor(ctx context.Context, id domain.SightingID) ([]domain.Redirect, error)
}

// RedirectService decides who should hear about a sighting.
//
// One promising report sends only the nearest searcher, so a wrong one cannot
// pull everybody away. Once a second caller agrees, every searcher is told.
type RedirectService struct {
	log      *slog.Logger
	store    RedirectStore
	events   event.Publisher
	lifetime time.Duration
}

// NewRedirectService builds the service. Lifetime is how long a redirect stays
// useful while it waits to be said.
func NewRedirectService(log *slog.Logger, store RedirectStore, events event.Publisher, lifetime time.Duration) *RedirectService {
	return &RedirectService{log: log, store: store, events: events, lifetime: lifetime}
}

// Handle reacts to scored sightings and to redirects that were not heard.
func (s *RedirectService) Handle(ctx context.Context, e event.Event) error {
	switch payload := e.Payload.(type) {
	case event.SightingScored:
		switch payload.Assessment.Verdict {
		case domain.VerdictCheck:
			return s.sendNearest(ctx, payload.Sighting)
		case domain.VerdictConfirmed:
			return s.sendEveryone(ctx, payload.Sighting)
		case domain.VerdictStored, domain.VerdictRejected:
		}
	case event.RedirectUndelivered:
		if !payload.Redirect.Confirmed {
			return s.sendSomeoneElse(ctx, payload.Redirect)
		}
	}
	return nil
}

func (s *RedirectService) sendNearest(ctx context.Context, sighting domain.Sighting) error {
	candidates, err := s.candidates(ctx, sighting)
	if err != nil {
		return err
	}
	if len(candidates) == 0 {
		s.log.WarnContext(ctx, "no searcher is free to check a sighting", slog.String("sighting_id", string(sighting.ID)))
		return nil
	}
	return s.order(ctx, sighting, candidates[0], false)
}

func (s *RedirectService) sendEveryone(ctx context.Context, sighting domain.Sighting) error {
	candidates, err := s.candidates(ctx, sighting)
	if err != nil {
		return err
	}
	for _, searcher := range candidates {
		if err := s.order(ctx, sighting, searcher, true); err != nil {
			return err
		}
	}
	return nil
}

// sendSomeoneElse replaces a searcher who never heard the request, unless the
// search has since learned something newer.
func (s *RedirectService) sendSomeoneElse(ctx context.Context, missed domain.Redirect) error {
	sighting, err := s.store.Sighting(ctx, missed.SightingID)
	if err != nil {
		return fmt.Errorf("load sighting: %w", err)
	}
	search, err := s.store.Search(ctx, missed.SearchID)
	if err != nil {
		return fmt.Errorf("load search: %w", err)
	}
	if !sighting.SeenAt.After(search.LastTrusted.At) {
		return nil
	}
	return s.sendNearest(ctx, sighting)
}

// candidates lists the searchers who could go, nearest first. It leaves out the
// person who reported the sighting and anyone already asked about it.
func (s *RedirectService) candidates(ctx context.Context, sighting domain.Sighting) ([]domain.Searcher, error) {
	searchers, err := s.store.ActiveSearchers(ctx, sighting.SearchID)
	if err != nil {
		return nil, fmt.Errorf("load searchers: %w", err)
	}
	asked, err := s.store.RedirectsFor(ctx, sighting.ID)
	if err != nil {
		return nil, fmt.Errorf("load redirects: %w", err)
	}
	exclude := map[domain.CallID]bool{sighting.CallID: true}
	for _, redirect := range asked {
		exclude[redirect.CallID] = true
	}
	return domain.Nearest(searchers, sighting.Point, exclude), nil
}

func (s *RedirectService) order(ctx context.Context, sighting domain.Sighting, searcher domain.Searcher, confirmed bool) error {
	now := time.Now()
	redirect := domain.Redirect{
		ID:         domain.RedirectID(id.New(constants.IDPrefixRedirect)),
		SearchID:   sighting.SearchID,
		SightingID: sighting.ID,
		CallID:     searcher.CallID,
		Place:      sighting.Place,
		Point:      sighting.Point,
		Confirmed:  confirmed,
		OrderedAt:  now,
		ExpiresAt:  now.Add(s.lifetime),
	}
	if err := s.store.SaveRedirect(ctx, redirect); err != nil {
		return fmt.Errorf("save redirect: %w", err)
	}
	return s.events.Publish(ctx, sighting.SearchID, event.RedirectOrdered{Redirect: redirect})
}
