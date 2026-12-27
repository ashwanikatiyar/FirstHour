// Package engine connects live calls, the event bus and the services. The server
// and the simulation run the same engine; only the outside parts differ.
package engine

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

// Store is everything the services remember.
type Store interface {
	service.SightingStore
	service.RedirectStore
	service.RosterStore
	service.FamilyStore
}

// Engine runs searches.
type Engine struct {
	cfg       config.Config
	log       *slog.Logger
	store     Store
	bus       *event.MemoryBus
	registry  *session.Registry
	journal   service.Journal    // nil when nothing is kept
	family    service.FamilyLine // nil when every call is simulated
	cleaners  sync.WaitGroup
	consumers sync.WaitGroup
	cancel    context.CancelFunc
	reactions []reaction
}

// reaction is something outside the engine that follows events.
type reaction struct {
	name   string
	handle event.Handle
	types  []event.Type
}

// New builds an engine around a store.
func New(cfg config.Config, log *slog.Logger, store Store) *Engine {
	bus := event.NewMemoryBus(log, constants.EventQueueLimit)
	return &Engine{cfg: cfg, log: log, store: store, bus: bus, registry: session.NewRegistry(bus)}
}

// Events gives access to the bus, for example to watch a search live.
func (e *Engine) Events() event.Bus { return e.bus }

// Start begins reacting to events. Every subscription exists before Start
// returns, so nothing published afterwards is missed.
func (e *Engine) Start(ctx context.Context) {
	ctx, e.cancel = context.WithCancel(ctx)
	sightings := service.NewSightingService(e.log, e.store, e.bus, scoringRules(e.cfg.Search))
	redirects := service.NewRedirectService(e.log, e.store, e.bus, e.cfg.Search.RedirectLifetime)
	roster := service.NewRosterService(e.store)
	family := service.NewFamilyService(e.log, e.store, e.family, e.bus, e.cfg.Search.RedirectLifetime)

	e.consume(ctx, constants.EventConsumerSighting, sightings.Handle, event.TypeSightingReported, event.TypePlaceEmpty)
	e.consume(ctx, constants.EventConsumerRedirect, redirects.Handle, event.TypeSearcherAvailable, event.TypeSightingScored, event.TypePlaceEmpty, event.TypeRedirectUndelivered)
	e.consume(ctx, constants.EventConsumerRoster, roster.Handle, event.TypeCallEnded)
	e.consume(ctx, constants.EventConsumerFamily, family.Handle, event.TypeRedirectSpoken, event.TypeRedirectUndelivered)
	if e.journal != nil {
		journal := service.NewJournalService(e.log, e.journal, constants.JournalKeepDrills, constants.JournalKeepSearches)
		e.consume(ctx, constants.EventConsumerJournal, journal.Handle)
		e.cleaners.Go(func() { journal.Clean(ctx) })
	}
	for _, r := range e.reactions {
		e.consume(ctx, r.name, r.handle, r.types...)
	}
	e.consume(ctx, constants.EventConsumerCalls, e.registry.Handle, event.TypeRedirectOrdered, event.TypeSearchClosed)
}

func (e *Engine) consume(ctx context.Context, name string, handle event.Handle, types ...event.Type) {
	subscription := e.bus.Subscribe(name, types...)
	e.consumers.Go(func() { event.Consume(ctx, e.log, subscription, handle) })
}

// ConnectFamily uses line to connect finders with families. Call it before Start.
func (e *Engine) ConnectFamily(line service.FamilyLine) { e.family = line }

// Keep records everything that happens in a journal. Call it before Start.
func (e *Engine) Keep(journal service.Journal) { e.journal = journal }

// React passes events to handle, all of them if no type is given. Call it before
// Start.
func (e *Engine) React(name string, handle event.Handle, types ...event.Type) {
	e.reactions = append(e.reactions, reaction{name: name, handle: handle, types: types})
}

// Stop lets the consumers finish the events that are waiting, but only for as
// long as the server may take to stop.
func (e *Engine) Stop() {
	e.bus.Drain()
	giveUp := time.AfterFunc(e.cfg.App.ShutdownTimeout, e.cancel)
	defer giveUp.Stop()
	e.consumers.Wait()
	e.cancel()
	e.cleaners.Wait()
}

// NewSession prepares a call that is wired to this engine.
func (e *Engine) NewSession(id domain.CallID, caller domain.Caller, search domain.Search, speaker session.Speaker, understander session.Understander) *session.Session {
	return session.New(id, caller, search, speaker, session.Dependencies{
		Log:          e.log,
		Events:       e.bus,
		Understander: understander,
		Phrasebooks:  func(language domain.Language) session.Phrasebook { return prompt.In(language) },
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
