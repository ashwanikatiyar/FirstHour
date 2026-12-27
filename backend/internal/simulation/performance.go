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
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/ai/scripted"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/telephony/simulator"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

const (
	thinkTime  = 900 * time.Millisecond
	voiceDelay = 300 * time.Millisecond
	wordTime   = 330 * time.Millisecond
	answerGap  = 400 * time.Millisecond

	// familyAnswers is how long a simulated relative takes to pick up.
	familyAnswers = 3 * time.Second
)

// performance is a group of simulated people taking part in one search.
type performance struct {
	log     *slog.Logger
	engine  *engine.Engine
	search  domain.Search
	script  Script
	started time.Time
	cast    map[domain.CallID]*player
	order   []*player // as in the script
}

// player is one simulated person while the performance runs.
type player struct {
	Participant
	callID domain.CallID
	// sent receives each redirect the person has heard.
	sent chan domain.Redirect
}

func (p *player) words(text, translation string) session.CallerFinishedTurn {
	return session.CallerFinishedTurn{Text: text, Language: string(p.Language), Translation: translation}
}

func newPerformance(log *slog.Logger, engine *engine.Engine, search domain.Search, script Script) *performance {
	p := &performance{log: log, engine: engine, search: search, script: script, cast: make(map[domain.CallID]*player)}
	for _, participant := range script.Participants {
		callID := domain.CallID(id.New(constants.IDPrefixCall))
		person := &player{Participant: participant, callID: callID, sent: make(chan domain.Redirect, constants.SessionMailboxLimit)}
		p.cast[callID], p.order = person, append(p.order, person)
	}
	return p
}

// run plays every part until the script is over or ctx ends. Either way
// everybody hangs up properly.
func (p *performance) run(ctx context.Context) {
	p.started = time.Now()
	news := p.engine.Events().Subscribe("simulated people", event.TypeRedirectSpoken)
	var messenger, people sync.WaitGroup
	messenger.Go(func() { p.passOn(news) })
	for i, person := range p.order {
		people.Go(func() {
			if pause(ctx, time.Duration(i)*answerGap) { // people do not all pick up at once
				p.call(ctx, person)
			}
		})
	}
	people.Wait()
	news.Close()
	messenger.Wait()
}

// passOn tells people which redirects they have heard.
func (p *performance) passOn(news event.Subscription) {
	for e := range news.Events() {
		spoken, ok := e.Payload.(event.RedirectSpoken)
		if !ok || e.SearchID != p.search.ID || spoken.Redirect.News != domain.NewsCheck {
			continue
		}
		if person := p.cast[spoken.Redirect.CallID]; person != nil {
			select {
			case person.sent <- spoken.Redirect:
			default: // they have stopped listening
			}
		}
	}
}

// call plays one person's side of the conversation.
func (p *performance) call(ctx context.Context, person *player) {
	ears := &scripted.Understander{ThinkTime: thinkTime}
	line := simulator.NewLine(simulator.Pace{Word: wordTime, VoiceDelay: voiceDelay})
	caller := domain.Caller{Name: person.Name, Simulated: true, Position: person.At, Searching: person.Searches, Language: person.Language}
	live := p.engine.NewSession(person.callID, caller, p.search, line, ears)
	line.Connect(live)

	// The line outlives ctx, so that the hang-up below can still be heard.
	lineCtx, closeLine := context.WithCancel(context.WithoutCancel(ctx))
	defer closeLine()
	var background sync.WaitGroup
	background.Go(func() { line.Run(lineCtx) })
	ended := make(chan struct{})
	background.Go(func() {
		defer close(ended)
		if err := p.engine.RunCall(lineCtx, live); err != nil {
			p.log.WarnContext(ctx, "a simulated call failed", slog.Any(constants.LogKeyError, err))
		}
	})
	p.speak(ctx, person, line, ears, ended)
	line.HangUp()
	<-ended
	closeLine()
	background.Wait()
	if live.HandedOver() && pause(ctx, familyAnswers) {
		joined := event.FamilyJoined{CallID: person.callID, Name: p.search.Family.Name}
		if err := p.engine.Events().Publish(ctx, p.search.ID, joined); err != nil {
			p.log.WarnContext(ctx, "could not bring in the family", slog.Any(constants.LogKeyError, err))
		}
	}
}

// speak says each line when its time comes, then waits for the end.
func (p *performance) speak(ctx context.Context, person *player, line *simulator.Line, ears *scripted.Understander, ended <-chan struct{}) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		select {
		case <-ended: // the agent said goodbye first
			stop()
		case <-ctx.Done():
		}
	}()
	for _, next := range person.Lines {
		if !p.speakOne(ctx, person, line, ears, next) {
			return
		}
	}
	pause(ctx, p.script.Length-time.Since(p.started))
}

func (p *performance) speakOne(ctx context.Context, person *player, line *simulator.Line, ears *scripted.Understander, next Line) bool {
	answer := next.Answer
	if !next.AfterRedirect {
		if !pause(ctx, next.At-time.Since(p.started)) {
			return false
		}
	} else {
		redirect, sent := p.waitToBeSent(ctx, person, line, ears)
		if !sent || !pause(ctx, next.At) {
			return false
		}
		if answer.Sighting != nil { // they report from wherever they were sent
			report := *answer.Sighting
			report.Place, report.Point = redirect.Place, redirect.Point
			answer.Sighting = &report
		}
	}
	ears.Expect(next.Text, answer)
	line.WaitForQuiet(ctx)
	line.CallerSays(ctx, person.words(next.Text, next.Translation))
	return ctx.Err() == nil
}

// waitToBeSent waits for a redirect. A person who has something to say while
// they wait repeats it now and then, as somebody walking around would.
func (p *performance) waitToBeSent(ctx context.Context, person *player, line *simulator.Line, ears *scripted.Understander) (domain.Redirect, bool) {
	over := time.NewTimer(max(p.script.Length-time.Since(p.started), 0))
	defer over.Stop()
	for {
		idle := time.NewTimer(idleEvery)
		select {
		case <-ctx.Done():
			idle.Stop()
			return domain.Redirect{}, false
		case <-over.C:
			idle.Stop()
			return domain.Redirect{}, false
		case redirect := <-person.sent:
			idle.Stop()
			return redirect, true
		case <-idle.C:
			if person.Idle != "" {
				ears.Expect(person.Idle, scripted.Answer{Reply: person.IdleReply})
				line.WaitForQuiet(ctx)
				line.CallerSays(ctx, person.words(person.Idle, ""))
			}
		}
	}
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
