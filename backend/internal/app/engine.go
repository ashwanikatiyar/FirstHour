package app

import (
	"context"
	"log/slog"
	"sync"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

// Store is everything the services remember.
type Store interface {
	service.SightingStore
	service.RedirectStore
	service.RosterStore
}

// Engine connects live calls, the event bus and the services. The server and
// the simulation run the same engine; only the outside parts differ.
type Engine struct {
	cfg       config.Config
	log       *slog.Logger
	store     Store
	bus       *event.MemoryBus
	registry  *session.Registry
	consumers sync.WaitGroup
}

// NewEngine builds an engine around a store.
func NewEngine(cfg config.Config, log *slog.Logger, store Store) *Engine {
	bus := event.NewMemoryBus(log, constants.EventQueueLimit)
	return &Engine{cfg: cfg, log: log, store: store, bus: bus, registry: session.NewRegistry(bus)}
}

// Events gives access to the bus, for example to watch a search live.
func (e *Engine) Events() event.Bus { return e.bus }

// Start begins reacting to events. Every subscription exists before Start
// returns, so nothing published afterwards is missed.
func (e *Engine) Start(ctx context.Context) {
	sightings := service.NewSightingService(e.log, e.store, e.bus, scoringRules(e.cfg.Search))
	redirects := service.NewRedirectService(e.log, e.store, e.bus, e.cfg.Search.RedirectLifetime)
	roster := service.NewRosterService(e.store)

	e.consume(ctx, constants.EventConsumerSighting, sightings.Handle, event.TypeSightingReported)
	e.consume(ctx, constants.EventConsumerRedirect, redirects.Handle, event.TypeSearcherAvailable, event.TypeSightingScored, event.TypeRedirectUndelivered)
	e.consume(ctx, constants.EventConsumerRoster, roster.Handle, event.TypeCallEnded)
	e.consume(ctx, constants.EventConsumerCalls, e.registry.Handle, event.TypeRedirectOrdered)
}

func (e *Engine) consume(ctx context.Context, name string, handle event.Handle, types ...event.Type) {
	subscription := e.bus.Subscribe(name, types...)
	e.consumers.Go(func() { event.Consume(ctx, e.log, subscription, handle) })
}

// Stop ends every subscription and waits for work in progress.
func (e *Engine) Stop() {
	e.bus.Close()
	e.consumers.Wait()
}

// NewSession prepares a call that is wired to this engine.
func (e *Engine) NewSession(id domain.CallID, search domain.Search, speaker session.Speaker, understander session.Understander, phrases session.Phrasebook) *session.Session {
	return session.New(id, search, speaker, session.Dependencies{
		Log:          e.log,
		Events:       e.bus,
		Understander: understander,
		Phrasebook:   phrases,
		Timing: session.Timing{
			UnderstandTimeout: e.cfg.Call.UnderstandTimeout,
			StuckAfter:        constants.CallStuckAfter,
			MaxLength:         e.cfg.Call.MaxLength - 2*constants.CallGoodbyeTime,
			GoodbyeTime:       constants.CallGoodbyeTime,
			AskAfter:          constants.CallAskAfter,
			LeaveAfter:        constants.CallLeaveAfter,
			RedirectAttempts:  constants.RedirectAttempts,
			HeardRatio:        constants.RedirectHeardRatio,
		},
	})
}

// RunCall keeps a call going until it ends.
func (e *Engine) RunCall(ctx context.Context, s *session.Session) error {
	return e.registry.Run(ctx, s)
}

func scoringRules(cfg config.Search) domain.ScoringRules {
	return domain.ScoringRules{
		CheckAt:               cfg.CheckScore,
		ConfirmAt:             cfg.ConfirmScore,
		MaxWalkingSpeed:       cfg.MaxWalkingSpeed,
		RecentWithin:          constants.SightingRecentWithin,
		StaleAfter:            constants.SightingStaleAfter,
		PlaceTolerance:        constants.SightingPlaceTolerance,
		CorroborationDistance: constants.SightingCorroborationDistance,
		CorroborationWindow:   constants.SightingCorroborationWindow,
		ClockTolerance:        constants.SightingClockTolerance,
	}
}
