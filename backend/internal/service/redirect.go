package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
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
	// AddSearcher records someone who is looking, or moves them if known.
	AddSearcher(ctx context.Context, id domain.SearchID, searcher domain.Searcher) error
	// UncheckedSighting returns the newest sighting that nobody was sent to.
	UncheckedSighting(ctx context.Context, id domain.SearchID) (domain.Sighting, bool, error)
	ActiveSearchers(ctx context.Context, id domain.SearchID) ([]domain.Searcher, error)
	SaveRedirect(ctx context.Context, redirect domain.Redirect) error
	// ForgetRedirect removes an order that was never heard.
	ForgetRedirect(ctx context.Context, id domain.RedirectID) error
	// Redirects returns every order of a search.
	Redirects(ctx context.Context, id domain.SearchID) ([]domain.Redirect, error)
	RedirectsFor(ctx context.Context, id domain.SightingID) ([]domain.Redirect, error)
	// LeadsFollowed returns the sightings that this caller was sent to check.
	LeadsFollowed(ctx context.Context, by domain.CallID) ([]domain.Sighting, error)
}

// RedirectService decides who should hear about a sighting.
//
// One promising report sends only the nearest searcher, so a wrong one cannot
// pull everybody away. Once a second caller agrees, every searcher is told. While
// there is nothing to check, searchers look where the person often goes.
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

// Handle reacts to new searchers, to scored sightings, to empty places and to
// redirects that were not heard.
func (s *RedirectService) Handle(ctx context.Context, e event.Event) error {
	switch payload := e.Payload.(type) {
	case event.SearcherAvailable:
		return s.welcome(ctx, e.SearchID, payload.Searcher)
	case event.SightingScored:
		switch payload.Assessment.Verdict {
		case domain.VerdictCheck:
			return s.sendFirst(ctx, payload.Sighting)
		case domain.VerdictConfirmed:
			return s.sendEveryone(ctx, payload.Sighting)
		case domain.VerdictStored, domain.VerdictRejected:
		}
	case event.PlaceEmpty:
		return s.sendOnward(ctx, e.SearchID, payload.CallID)
	case event.RedirectUndelivered:
		switch payload.Redirect.News {
		case domain.NewsCheck:
			return s.sendSomeoneElse(ctx, payload.Redirect)
		case domain.NewsLook: // somebody else may look there later
			return s.store.ForgetRedirect(ctx, payload.Redirect.ID)
		case domain.NewsConfirmed, domain.NewsThanks, domain.NewsCoach, domain.NewsFamily:
		}
	}
	return nil
}

// welcome adds a searcher. If a sighting is waiting because nobody was free,
// they go to it at once. Otherwise they start with a place the person often goes to.
func (s *RedirectService) welcome(ctx context.Context, searchID domain.SearchID, searcher domain.Searcher) error {
	if err := s.store.AddSearcher(ctx, searchID, searcher); err != nil {
		return fmt.Errorf("add searcher: %w", err)
	}
	sighting, waiting, err := s.store.UncheckedSighting(ctx, searchID)
	if err != nil {
		return fmt.Errorf("find waiting sighting: %w", err)
	}
	if !waiting {
		return s.suggestPlace(ctx, searchID, searcher, true)
	}
	return s.sendIfStillNews(ctx, sighting)
}

// sendOnward gives a searcher who found nobody the next place to look at.
func (s *RedirectService) sendOnward(ctx context.Context, searchID domain.SearchID, callID domain.CallID) error {
	searchers, err := s.store.ActiveSearchers(ctx, searchID)
	if err != nil {
		return fmt.Errorf("load searchers: %w", err)
	}
	for _, searcher := range searchers {
		if searcher.CallID == callID {
			return s.suggestPlace(ctx, searchID, searcher, false)
		}
	}
	return nil
}

// suggestPlace asks a searcher to look where the person often goes, unless the
// person was found or somebody is already looking at every such place nearby. If
// onlyFirst is set, a searcher who has been sent anywhere keeps going there: people
// say more than once that they are looking.
func (s *RedirectService) suggestPlace(ctx context.Context, searchID domain.SearchID, searcher domain.Searcher, onlyFirst bool) error {
	search, err := s.store.Search(ctx, searchID)
	if err != nil {
		return fmt.Errorf("load search: %w", err)
	}
	if search.Found || !search.ClosedAt.IsZero() {
		return nil
	}
	orders, err := s.store.Redirects(ctx, searchID)
	if err != nil {
		return fmt.Errorf("load redirects: %w", err)
	}
	asked := make(map[string]bool, len(orders))
	for _, order := range orders {
		if onlyFirst && order.CallID == searcher.CallID {
			return nil
		}
		asked[order.Place] = true
	}
	place, found := domain.NextUsualPlace(search.Landmarks, searcher.Position, constants.UsualPlaceWithin, asked)
	if !found {
		return nil
	}
	return s.order(ctx, domain.Sighting{SearchID: searchID, Place: place.Name, Point: place.Point}, searcher.CallID, domain.NewsLook)
}

// sendFirst sends somebody to a sighting unless somebody has been sent already.
func (s *RedirectService) sendFirst(ctx context.Context, sighting domain.Sighting) error {
	asked, err := s.store.RedirectsFor(ctx, sighting.ID)
	if err != nil {
		return fmt.Errorf("load redirects: %w", err)
	}
	if len(asked) > 0 {
		return nil
	}
	return s.sendNearest(ctx, sighting)
}

func (s *RedirectService) sendNearest(ctx context.Context, sighting domain.Sighting) error {
	candidates, err := s.candidates(ctx, sighting)
	if err != nil {
		return err
	}
	if len(candidates) == 0 {
		s.log.InfoContext(ctx, "no searcher is free to check a sighting", slog.String("sighting_id", string(sighting.ID)))
		return nil
	}
	return s.order(ctx, sighting, candidates[0].CallID, domain.NewsCheck)
}

func (s *RedirectService) sendEveryone(ctx context.Context, sighting domain.Sighting) error {
	candidates, err := s.candidates(ctx, sighting)
	if err != nil {
		return err
	}
	for _, searcher := range candidates {
		if err := s.order(ctx, sighting, searcher.CallID, domain.NewsConfirmed); err != nil {
			return err
		}
	}
	if err := s.thankWitness(ctx, sighting, candidates); err != nil {
		return err
	}
	return s.coachFinder(ctx, sighting)
}

// thankWitness tells the caller whose report sent the finder there that they were
// right, unless they are being told already because they are searching too.
func (s *RedirectService) thankWitness(ctx context.Context, found domain.Sighting, told []domain.Searcher) error {
	leads, err := s.store.LeadsFollowed(ctx, found.CallID)
	if err != nil {
		return fmt.Errorf("find the witness: %w", err)
	}
	for _, lead := range leads {
		searching := slices.ContainsFunc(told, func(searcher domain.Searcher) bool { return searcher.CallID == lead.CallID })
		if lead.Place != found.Place || searching || lead.CallID == found.CallID {
			continue
		}
		return s.order(ctx, found, lead.CallID, domain.NewsThanks)
	}
	return nil
}

// coachFinder tells whoever has just found the person how to stay with them.
func (s *RedirectService) coachFinder(ctx context.Context, found domain.Sighting) error {
	return s.order(ctx, found, found.CallID, domain.NewsCoach)
}

// sendSomeoneElse replaces a searcher who never heard the request.
func (s *RedirectService) sendSomeoneElse(ctx context.Context, missed domain.Redirect) error {
	sighting, err := s.store.Sighting(ctx, missed.SightingID)
	if err != nil {
		return fmt.Errorf("load sighting: %w", err)
	}
	return s.sendIfStillNews(ctx, sighting)
}

func (s *RedirectService) sendIfStillNews(ctx context.Context, sighting domain.Sighting) error {
	search, err := s.store.Search(ctx, sighting.SearchID)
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

// order tells one caller about a place. The sighting has no ID if nobody has
// reported the person there.
func (s *RedirectService) order(ctx context.Context, sighting domain.Sighting, to domain.CallID, news domain.News) error {
	now := time.Now()
	redirect := domain.Redirect{
		ID:         domain.RedirectID(id.New(constants.IDPrefixRedirect)),
		SearchID:   sighting.SearchID,
		SightingID: sighting.ID,
		CallID:     to,
		Place:      sighting.Place,
		Point:      sighting.Point,
		News:       news,
		OrderedAt:  now,
		ExpiresAt:  now.Add(s.lifetime),
	}
	if err := s.store.SaveRedirect(ctx, redirect); err != nil {
		return fmt.Errorf("save redirect: %w", err)
	}
	return s.events.Publish(ctx, sighting.SearchID, event.RedirectOrdered{Redirect: redirect})
}
