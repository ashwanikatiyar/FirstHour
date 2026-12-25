package simulation

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/app"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/ai/scripted"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/telephony/simulator"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/memory"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

const (
	thinkTime  = 900 * time.Millisecond
	voiceDelay = 300 * time.Millisecond
	wordTime   = 330 * time.Millisecond
)

// Moment is one thing that happened, for a reader to follow.
type Moment struct {
	At   time.Duration
	Who  string
	What string
	// Spoken is true for words said on a call, and false for a decision.
	Spoken bool
	Event  event.Payload
}

// Run plays a scenario from start to end and passes each moment to watch, one
// at a time.
func Run(ctx context.Context, cfg config.Config, log *slog.Logger, scenario Scenario, watch func(Moment)) error {
	ctx, stop := context.WithTimeout(ctx, scenario.Length+cfg.App.ShutdownTimeout)
	defer stop()

	store := memory.NewStore()
	engine := app.NewEngine(cfg, log, store)
	run := &running{
		scenario: scenario, engine: engine, started: time.Now(), watch: watch,
		names: make(map[domain.CallID]string), heard: make(map[domain.CallID]chan struct{}),
	}
	search := domain.Search{
		ID:      domain.SearchID(id.New(constants.IDPrefixSearch)),
		Subject: scenario.Subject,
		LastTrusted: domain.Observation{
			Point: scenario.LastSeen, Place: scenario.LastSeenPlace, At: run.started.Add(-scenario.LastSeenAgo),
		},
		IsDrill: true,
	}
	if err := store.SaveSearch(ctx, search); err != nil {
		return fmt.Errorf("save search: %w", err)
	}

	calls := make([]domain.CallID, len(scenario.Participants))
	for i, participant := range scenario.Participants {
		calls[i] = domain.CallID(id.New(constants.IDPrefixCall))
		run.names[calls[i]] = participant.Name
		run.heard[calls[i]] = make(chan struct{}, 1)
		if participant.Position != nil {
			searcher := domain.Searcher{CallID: calls[i], Position: *participant.Position}
			if err := store.AddSearcher(ctx, search.ID, searcher); err != nil {
				return fmt.Errorf("add searcher: %w", err)
			}
		}
	}

	engine.Start(ctx)
	var narrator, people sync.WaitGroup
	events := engine.Events().Subscribe("narrator")
	narrator.Go(func() { run.narrate(events) })
	for i, participant := range scenario.Participants {
		people.Go(func() { run.call(ctx, search, calls[i], participant) })
	}
	people.Wait()
	engine.Stop()
	narrator.Wait()
	return ctx.Err()
}

type running struct {
	scenario Scenario
	engine   *app.Engine
	started  time.Time
	names    map[domain.CallID]string
	heard    map[domain.CallID]chan struct{}

	mu    sync.Mutex
	watch func(Moment)
}

func (r *running) tell(m Moment) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m.At = time.Since(r.started)
	r.watch(m)
}

// call plays one participant's side of the conversation.
func (r *running) call(ctx context.Context, search domain.Search, callID domain.CallID, person Participant) {
	ctx, hangUp := context.WithCancel(ctx)
	defer hangUp()

	answers := make(map[string]scripted.Answer, len(person.Lines))
	for _, line := range person.Lines {
		answers[line.Text] = line.Answer
	}
	line := simulator.NewLine(simulator.Pace{Word: wordTime, VoiceDelay: voiceDelay}, listener{r, person.Name})
	live := r.engine.NewSession(callID, search, line, scripted.Understander{Answers: answers, ThinkTime: thinkTime}, prompt.English{})
	line.Connect(live)

	var background sync.WaitGroup
	background.Go(func() { line.Run(ctx) })
	background.Go(func() {
		if err := r.engine.RunCall(ctx, live); err != nil {
			r.tell(Moment{Who: person.Name, What: "call failed: " + err.Error()})
		}
	})
	for _, next := range person.Lines {
		if !r.waitFor(ctx, callID, next) {
			break
		}
		line.CallerSays(ctx, next.Text)
	}
	pause(ctx, r.scenario.Length-time.Since(r.started))
	line.HangUp()
	hangUp()
	background.Wait()
}

func (r *running) waitFor(ctx context.Context, callID domain.CallID, line Line) bool {
	if !line.AfterRedirect {
		return pause(ctx, line.At-time.Since(r.started))
	}
	giveUp := time.NewTimer(r.scenario.Length - time.Since(r.started))
	defer giveUp.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-giveUp.C:
		return false
	case <-r.heard[callID]:
		return pause(ctx, line.At)
	}
}

// narrate reports decisions and tells people when they have heard a redirect.
func (r *running) narrate(events event.Subscription) {
	for e := range events.Events() {
		switch p := e.Payload.(type) {
		case event.SightingScored:
			r.tell(Moment{Who: "search", Event: p, What: fmt.Sprintf("sighting at %s from %s: %s, score %d",
				p.Sighting.Place, r.names[p.Sighting.CallID], p.Assessment.Verdict, p.Assessment.Score)})
		case event.RedirectOrdered:
			r.tell(Moment{Who: "search", Event: p, What: fmt.Sprintf("send %s to %s", r.names[p.Redirect.CallID], p.Redirect.Place)})
		case event.RedirectSpoken:
			r.tell(Moment{Who: "search", Event: p, What: fmt.Sprintf("%s heard the redirect", r.names[p.Redirect.CallID])})
			select {
			case r.heard[p.Redirect.CallID] <- struct{}{}:
			default: // already told
			}
		case event.RedirectUndelivered:
			r.tell(Moment{Who: "search", Event: p, What: fmt.Sprintf("%s did not hear the redirect: %s", r.names[p.Redirect.CallID], p.Reason)})
		}
	}
}

// listener turns the sound of one line into moments.
type listener struct {
	run  *running
	name string
}

func (l listener) Spoke(voice simulator.Voice, text string) {
	who := l.name
	if voice == simulator.VoiceAgent {
		who = "agent to " + l.name
	}
	l.run.tell(Moment{Who: who, What: text, Spoken: true})
}

func (l listener) CutShort(string) {
	l.run.tell(Moment{Who: "agent to " + l.name, What: "(stops mid-sentence)", Spoken: true})
}

func pause(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(max(d, 0))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
