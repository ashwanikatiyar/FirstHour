package simulation

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/engine"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

// Stage brings simulated people into drills that ask for them. It only listens
// to events, so nothing that starts a drill needs to know about it.
type Stage struct {
	log    *slog.Logger
	engine *engine.Engine

	mu     sync.Mutex
	shows  map[domain.SearchID]*show
	closed bool
	live   sync.WaitGroup
}

// show is a drill that simulated people are part of.
type show struct {
	search  domain.Search
	started bool
	real    int                // real people on the line
	stop    context.CancelFunc // sends the simulated people home
	leaving *time.Timer        // runs while no real person is left
}

// NewStage builds a stage on an engine that has not started yet.
func NewStage(log *slog.Logger, running *engine.Engine) *Stage {
	s := &Stage{log: log, engine: running, shows: make(map[domain.SearchID]*show)}
	running.React(constants.EventConsumerStage, s.handle,
		event.TypeSearchStarted, event.TypeSearchClosed, event.TypeCallStarted, event.TypeCallEnded)
	return s
}

func (s *Stage) handle(ctx context.Context, e event.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.shows[e.SearchID]
	switch p := e.Payload.(type) {
	case event.SearchStarted:
		if p.Cast == domain.CastEveryone || p.Cast == domain.CastHelpers {
			s.shows[e.SearchID] = &show{search: p.Search, stop: func() {}}
		}
		if p.Cast == domain.CastEveryone {
			s.start(ctx, s.shows[e.SearchID], Everyone())
		}
	case event.SearchClosed:
		if current != nil {
			current.stop()
			delete(s.shows, e.SearchID)
		}
	case event.CallStarted:
		if current != nil && !p.Caller.Simulated {
			current.real++
			if current.leaving != nil {
				current.leaving.Stop()
			}
			s.start(ctx, current, Helpers()) // helpers come once there is somebody to help
		}
	case event.CallEnded:
		if current != nil && !p.Caller.Simulated {
			current.real--
			if current.real == 0 {
				// They stay a little, so whoever is watching sees how it ends.
				current.leaving = time.AfterFunc(constants.DrillHelpersStay, current.stop)
			}
		}
	}
	return nil
}

// start plays a script once per drill.
func (s *Stage) start(ctx context.Context, current *show, script Script) {
	if current.started || s.closed {
		return
	}
	current.started = true
	ctx, stop := context.WithCancel(context.WithoutCancel(ctx)) // a show outlives the event that began it
	current.stop = stop
	s.live.Go(func() {
		defer stop()
		newPerformance(s.log, s.engine, current.search, script).run(ctx)
	})
}

// Close sends everybody home and waits until they have hung up.
func (s *Stage) Close() {
	s.mu.Lock()
	s.closed = true
	for _, current := range s.shows {
		current.stop()
	}
	s.mu.Unlock()
	s.live.Wait()
}
