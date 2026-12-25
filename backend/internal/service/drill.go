package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// DrillStore is what the drill service needs to remember.
type DrillStore interface {
	SaveSearch(ctx context.Context, search domain.Search) error
	SaveDrill(ctx context.Context, drill domain.Drill) error
	Drills(ctx context.Context) ([]domain.Drill, error)
	// DeleteSearch forgets a search and everything in it.
	DeleteSearch(ctx context.Context, id domain.SearchID) error
}

// DrillLimits keep practice searches from filling the server.
type DrillLimits struct {
	OpenFor time.Duration // how long callers can join
	KeepFor time.Duration // how long a drill can be looked at
	Most    int           // drills at the same time
}

// DrillService runs practice searches. Each has its own code, so nobody ends up
// in somebody else's.
type DrillService struct {
	log      *slog.Logger
	store    DrillStore
	events   event.Publisher
	template func(now time.Time) domain.Search
	limits   DrillLimits

	creating sync.Mutex // two drills must never get the same code
}

// NewDrillService builds the service. Template describes a new drill.
func NewDrillService(log *slog.Logger, store DrillStore, events event.Publisher, template func(time.Time) domain.Search, limits DrillLimits) *DrillService {
	return &DrillService{log: log, store: store, events: events, template: template, limits: limits}
}

// Create starts a drill.
func (s *DrillService) Create(ctx context.Context, cast domain.Cast) (domain.Drill, error) {
	s.creating.Lock()
	defer s.creating.Unlock()

	others, err := s.store.Drills(ctx)
	if err != nil {
		return domain.Drill{}, fmt.Errorf("list drills: %w", err)
	}
	if len(others) >= s.limits.Most {
		return domain.Drill{}, apperror.New(apperror.CodeUnavailable, "Too many drills are running. Please try again in a few minutes.")
	}
	code, err := unusedCode(others)
	if err != nil {
		return domain.Drill{}, err
	}

	now := time.Now()
	search := s.template(now)
	search.ID = domain.SearchID(id.New(constants.IDPrefixSearch))
	drill := domain.Drill{SearchID: search.ID, Code: code, Cast: cast, OpenUntil: now.Add(s.limits.OpenFor)}
	if err := s.store.SaveSearch(ctx, search); err != nil {
		return domain.Drill{}, fmt.Errorf("save search: %w", err)
	}
	if err := s.store.SaveDrill(ctx, drill); err != nil {
		return domain.Drill{}, fmt.Errorf("save drill: %w", err)
	}
	return drill, s.events.Publish(ctx, search.ID, event.SearchStarted{Search: search, Cast: cast})
}

// Find returns the drill that a code belongs to, if callers can still join it.
func (s *DrillService) Find(ctx context.Context, code string) (domain.Drill, error) {
	drills, err := s.store.Drills(ctx)
	if err != nil {
		return domain.Drill{}, fmt.Errorf("list drills: %w", err)
	}
	for _, drill := range drills {
		if drill.Code == code && time.Now().Before(drill.OpenUntil) {
			return drill, nil
		}
	}
	return domain.Drill{}, apperror.New(apperror.CodeNotFound, "No open drill has this code.")
}

// Clean closes old drills now and then, until ctx ends.
func (s *DrillService) Clean(ctx context.Context) {
	ticker := time.NewTicker(constants.DrillCleanEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.closeOld(ctx); err != nil {
				s.log.ErrorContext(ctx, "could not close old drills", slog.Any(constants.LogKeyError, err))
			}
		}
	}
}

func (s *DrillService) closeOld(ctx context.Context) error {
	drills, err := s.store.Drills(ctx)
	if err != nil {
		return fmt.Errorf("list drills: %w", err)
	}
	for _, drill := range drills {
		if started := drill.OpenUntil.Add(-s.limits.OpenFor); time.Since(started) < s.limits.KeepFor {
			continue
		}
		if err := s.events.Publish(ctx, drill.SearchID, event.SearchClosed{}); err != nil {
			return fmt.Errorf("announce the end: %w", err)
		}
		if err := s.store.DeleteSearch(ctx, drill.SearchID); err != nil {
			return fmt.Errorf("delete drill: %w", err)
		}
	}
	return nil
}

func unusedCode(drills []domain.Drill) (string, error) {
	used := make(map[string]bool, len(drills))
	for _, drill := range drills {
		used[drill.Code] = true
	}
	for {
		number, err := rand.Int(rand.Reader, big.NewInt(constants.DrillCodes))
		if err != nil {
			return "", fmt.Errorf("choose a code: %w", err)
		}
		if code := fmt.Sprintf(constants.DrillCodeFormat, number); !used[code] {
			return code, nil
		}
	}
}
