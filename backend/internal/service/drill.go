package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// DrillStore is what the drill service needs to remember.
type DrillStore interface {
	SaveSearch(ctx context.Context, search domain.Search) error
	LatestDrill(ctx context.Context, after time.Time) (domain.Search, bool, error)
}

// DrillService starts practice searches.
type DrillService struct {
	store    DrillStore
	events   event.Publisher
	template func(now time.Time) domain.Search
	openFor  time.Duration

	starting sync.Mutex // two people calling at once must not start two drills
}

// NewDrillService builds the service. Template describes a new drill, and
// openFor is how long others can join it.
func NewDrillService(store DrillStore, events event.Publisher, template func(time.Time) domain.Search, openFor time.Duration) *DrillService {
	return &DrillService{store: store, events: events, template: template, openFor: openFor}
}

// Join returns the drill that is open now, or starts one. Started is true if it
// is new.
func (s *DrillService) Join(ctx context.Context) (search domain.Search, started bool, err error) {
	s.starting.Lock()
	defer s.starting.Unlock()

	now := time.Now()
	search, open, err := s.store.LatestDrill(ctx, now.Add(-s.openFor))
	if err != nil {
		return domain.Search{}, false, fmt.Errorf("find open drill: %w", err)
	}
	if open {
		return search, false, nil
	}
	search = s.template(now)
	search.ID = domain.SearchID(id.New(constants.IDPrefixSearch))
	if err := s.store.SaveSearch(ctx, search); err != nil {
		return domain.Search{}, false, fmt.Errorf("save drill: %w", err)
	}
	return search, true, s.events.Publish(ctx, search.ID, event.SearchStarted{Search: search})
}
