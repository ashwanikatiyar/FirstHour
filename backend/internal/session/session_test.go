package session_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

const thinkTime = 500 * time.Millisecond

type phrases struct{ language domain.Language }

func (p phrases) in(text string) string {
	if p.language == domain.English {
		return text
	}
	return string(p.language) + ": " + text
}

func (p phrases) Opening(domain.Subject, bool) string  { return p.in("opening") }
func (p phrases) DidNotCatch() string                  { return p.in("did not catch") }
func (p phrases) StillThere() string                   { return p.in("still there?") }
func (p phrases) Family(domain.Subject, string) string { return p.in("meet the family") }
func (p phrases) SearchOver(domain.Subject) string     { return p.in("search over") }
func (p phrases) Removed() string                      { return p.in("removed") }
func (p phrases) Goodbye() string                      { return p.in("goodbye") }
func (p phrases) Redirect(_ domain.Subject, _ domain.News, place string) string {
	return p.in("go to " + place)
}

// understander replies after thinkTime. It reports a sighting for "saw him".
type understander struct{}

func (understander) Understand(ctx context.Context, turn session.Turn) (session.Understanding, error) {
	delay := thinkTime
	if turn.Text == "slow" {
		delay = time.Hour
	}
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return session.Understanding{}, ctx.Err()
	}
	if strings.HasPrefix(turn.Text, "saw him") {
		return session.Understanding{Reply: "thanks", Sighting: &session.Facts{Place: "bench"}}, nil
	}
	if turn.Text == "never call again" {
		return session.Understanding{Reply: "okay", StopCalling: true}, nil
	}
	if turn.Text == "nobody here" {
		return session.Understanding{Reply: "okay", NobodyThere: true}, nil
	}
	if turn.Text == "silent" {
		return session.Understanding{}, nil
	}
	return session.Understanding{Reply: "okay"}, nil
}

// call drives one session the way a phone line would.
type call struct {
	t       *testing.T
	session *session.Session
	events  <-chan event.Event
	done    chan error

	mu     sync.Mutex
	said   []session.Utterance
	sayErr error
}

func (c *call) Say(_ context.Context, u session.Utterance) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.said = append(c.said, u)
	return c.sayErr
}

func startCall(t *testing.T) *call { return startCallWith(t, domain.Caller{}) }

func startCallWith(t *testing.T, caller domain.Caller) *call {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := event.NewMemoryBus(log, 100)
	t.Cleanup(bus.Close)
	c := &call{t: t, done: make(chan error, 1), events: bus.Subscribe("test").Events()}
	c.session = session.New("call_1", caller, domain.Search{ID: "srch_1", Family: &domain.Relative{Name: "Grace"}}, c, session.Dependencies{
		Log: log, Events: bus, Understander: understander{}, Phrasebooks: func(language domain.Language) session.Phrasebook { return phrases{language} },
		Timing: session.Timing{
			UnderstandTimeout: 3 * time.Second, StuckAfter: 20 * time.Second, RedirectAttempts: 2, HeardRatio: 0.8,
			MaxLength: 5 * time.Minute, GoodbyeTime: 15 * time.Second, AskAfter: time.Minute, LeaveAfter: 20 * time.Second,
		},
	})
	go func() { c.done <- c.session.Run(t.Context()) }()
	synctest.Wait()
	return c
}

// afterOpening starts a call and lets the opening line finish.
func afterOpening(t *testing.T) *call {
	c := startCall(t)
	c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
	c.expectSaid("opening")
	c.mu.Lock()
	c.said = nil
	c.mu.Unlock()
	c.payloads()
	return c
}

func (c *call) notify(signals ...session.Signal) {
	c.t.Helper()
	for _, signal := range signals {
		if err := c.session.Notify(signal); err != nil {
			c.t.Fatalf("Notify(%T) error = %v", signal, err)
		}
	}
	synctest.Wait()
}

func (c *call) redirect(place string, confirmed bool) {
	c.t.Helper()
	news := domain.NewsCheck
	if confirmed {
		news = domain.NewsConfirmed
	}
	err := c.session.Deliver(domain.Redirect{Place: place, News: news, ExpiresAt: time.Now().Add(10 * time.Second)})
	if err != nil {
		c.t.Fatalf("Deliver() error = %v", err)
	}
	synctest.Wait()
}

func (c *call) hangUp() {
	c.t.Helper()
	c.notify(session.HungUp{})
	if err := <-c.done; err != nil {
		c.t.Errorf("Run() error = %v", err)
	}
}

func (c *call) expectSaid(want ...string) {
	c.t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	got := make([]string, 0, len(c.said))
	for _, s := range c.said {
		got = append(got, s.Text)
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		c.t.Fatalf("agent said %q, want %q", got, want)
	}
}

func (c *call) payloads() []event.Payload {
	synctest.Wait()
	var payloads []event.Payload
	for {
		select {
		case e := <-c.events:
			payloads = append(payloads, e.Payload)
			synctest.Wait()
		default:
			return payloads
		}
	}
}

func undelivered(payloads []event.Payload) map[string]event.UndeliveredReason {
	found := make(map[string]event.UndeliveredReason)
	for _, p := range payloads {
		if u, ok := p.(event.RedirectUndelivered); ok {
			found[u.Redirect.Place] = u.Reason
		}
	}
	return found
}

func heard(payloads []event.Payload) []string {
	var places []string
	for _, p := range payloads {
		if s, ok := p.(event.RedirectSpoken); ok {
			places = append(places, s.Redirect.Place)
		}
	}
	return places
}

func TestRedirectIsSaidAtOnceWhenNobodyIsTalking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.redirect("park", false)
		c.expectSaid("go to park")
		if got := heard(c.payloads()); got != nil {
			t.Error("a redirect was reported as heard before it was said to the end")
		}
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		if got := heard(c.payloads()); len(got) != 1 {
			t.Errorf("heard = %v, want the park", got)
		}
		c.hangUp()
	})
}

func TestCallerIsNeverCutOff(t *testing.T) {
	for _, confirmed := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			c := afterOpening(t)
			c.notify(session.CallerStartedSpeaking{})
			c.redirect("park", confirmed)
			time.Sleep(4 * time.Second)
			c.expectSaid() // still talking, so not a word

			c.notify(session.CallerFinishedTurn{Text: "I'm by the library"})
			c.expectSaid() // working out the reply
			time.Sleep(thinkTime)
			synctest.Wait()
			c.expectSaid("okay") // the answer comes first
			c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
			c.expectSaid("okay", "go to park")
			c.hangUp()
		})
	}
}

func TestOnlyConfirmedNewsInterruptsTheAgent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		c.notify(session.AgentStartedSpeaking{})
		c.redirect("maybe", false)
		c.expectSaid("opening")

		c.redirect("certain", true)
		c.expectSaid("opening", "go to certain")
		if !c.said[1].ReplaceCurrent {
			t.Error("confirmed news should replace the current words")
		}
		if got := undelivered(c.payloads()); got["maybe"] != event.UndeliveredReplaced {
			t.Errorf("undelivered = %v", got)
		}
		c.hangUp()
	})
}

func TestUncertainNewsNeverReplacesConfirmedNews(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.notify(session.CallerStartedSpeaking{})
		c.redirect("certain", true)
		c.redirect("maybe", false)
		c.notify(session.CallerFinishedTurn{Text: "silent"})
		time.Sleep(thinkTime)
		synctest.Wait()
		c.expectSaid("go to certain")
		c.hangUp()
	})
}

func TestEndOfReplacedWordsIsNotMistakenForTheRedirect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		c.notify(session.AgentStartedSpeaking{})
		c.redirect("park", true)
		c.notify(session.AgentFinishedSpeaking{}) // the opening, cut short
		if got := heard(c.payloads()); got != nil {
			t.Fatalf("heard = %v before the redirect played", got)
		}
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		if got := heard(c.payloads()); len(got) != 1 {
			t.Errorf("heard = %v, want the park", got)
		}
		c.hangUp()
	})
}

func TestInterruptedRedirectIsRepeatedThenGivenUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.redirect("park", false)
		for range 2 {
			c.notify(session.AgentStartedSpeaking{}, session.CallerInterrupted{Heard: "go"}, session.CallerFinishedTurn{Text: "silent"})
			time.Sleep(thinkTime)
			synctest.Wait()
		}
		c.expectSaid("go to park", "go to park")
		if got := undelivered(c.payloads()); got["park"] != event.UndeliveredInterrupted {
			t.Errorf("undelivered = %v", got)
		}
		c.hangUp()
	})
}

func TestAnsweringNearTheEndCountsAsHeard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.redirect("park", false)
		c.notify(session.AgentStartedSpeaking{}, session.CallerInterrupted{Heard: "go to par"})
		if got := heard(c.payloads()); len(got) != 1 {
			t.Errorf("heard = %v, want the park", got)
		}
		c.hangUp()
	})
}

func TestWaitingRedirectExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.notify(session.CallerStartedSpeaking{})
		c.redirect("park", false)
		time.Sleep(10*time.Second + time.Millisecond)
		if got := undelivered(c.payloads()); got["park"] != event.UndeliveredExpired {
			t.Errorf("undelivered = %v", got)
		}
		c.expectSaid()
		c.hangUp()
	})
}

func TestNothingIsLostWhenTheCallEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.redirect("saying", false)
		c.redirect("waiting", false)
		// These two race, as they would on a real call. The last redirect must be
		// refused or reported, whichever way it goes.
		lost := []string{"saying", "waiting"}
		_ = c.session.Notify(session.HungUp{})
		if c.session.Deliver(domain.Redirect{Place: "too late"}) == nil {
			lost = append(lost, "too late")
		}
		synctest.Wait()

		payloads := c.payloads()
		got := undelivered(payloads)
		for _, place := range lost {
			if got[place] != event.UndeliveredCallEnded {
				t.Errorf("%q = %q, want call_ended", place, got[place])
			}
		}
		if _, ended := payloads[len(payloads)-1].(event.CallEnded); !ended {
			t.Error("the last event should be the end of the call")
		}
		if err := c.session.Deliver(domain.Redirect{}); err == nil {
			t.Error("a finished call accepted a redirect")
		}
	})
}

func TestSightingCountsEvenIfTheCallerTalksOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.notify(session.CallerFinishedTurn{Text: "saw him"}, session.CallerStartedSpeaking{})
		time.Sleep(thinkTime)
		reported := false
		for _, p := range c.payloads() {
			if sighting, ok := p.(event.SightingReported); ok {
				reported = sighting.Sighting.CallID == "call_1" && sighting.Sighting.ID != ""
			}
		}
		if !reported {
			t.Error("the sighting was lost")
		}
		c.expectSaid() // the reply came too late to say
		c.hangUp()
	})
}

func TestNoiseDoesNotSwallowTheReply(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.notify(session.CallerFinishedTurn{Text: "hello"}, session.CallerStartedSpeaking{}) // a cough
		time.Sleep(thinkTime)
		synctest.Wait()
		c.expectSaid() // it might be a new sentence, so the agent waits
		c.notify(session.CallerWentQuiet{})
		c.expectSaid("okay")
		c.hangUp()
	})
}

func TestReplyIsDroppedWhenTheCallerSaysMore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.notify(session.CallerFinishedTurn{Text: "hello"}, session.CallerStartedSpeaking{})
		time.Sleep(thinkTime)
		c.notify(session.CallerFinishedTurn{Text: "saw him by the bench"})
		time.Sleep(thinkTime)
		synctest.Wait()
		c.expectSaid("thanks") // one answer, to the latest sentence
		c.hangUp()
	})
}

func TestSlowUnderstandingGetsAFixedReply(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.notify(session.CallerFinishedTurn{Text: "slow"})
		time.Sleep(3 * time.Second)
		synctest.Wait()
		c.expectSaid("did not catch")
		c.hangUp()
	})
}

func TestMissingSignalDoesNotFreezeTheCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.redirect("park", false) // and the line never reports that it was said
		time.Sleep(20 * time.Second)
		if got := undelivered(c.payloads()); got["park"] != event.UndeliveredFailed {
			t.Errorf("undelivered = %v", got)
		}
		c.redirect("gate", false)
		c.expectSaid("go to park", "go to gate")
		c.hangUp()
	})
}

func TestBrokenLineEndsTheCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		broken := errors.New("socket closed")
		c.mu.Lock()
		c.sayErr = broken
		c.mu.Unlock()
		c.redirect("park", false)
		if err := <-c.done; !errors.Is(err, broken) {
			t.Errorf("Run() error = %v", err)
		}
		if got := undelivered(c.payloads()); got["park"] != event.UndeliveredCallEnded {
			t.Errorf("undelivered = %v", got)
		}
	})
}

func TestRegistryReportsCallsThatAreOver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bus := event.NewMemoryBus(slog.New(slog.NewTextHandler(io.Discard, nil)), 10)
		defer bus.Close()
		events := bus.Subscribe("test").Events()
		order := event.Event{SearchID: "srch_1", Payload: event.RedirectOrdered{Redirect: domain.Redirect{CallID: "gone"}}}
		if err := session.NewRegistry(bus).Handle(t.Context(), order); err != nil {
			t.Fatal(err)
		}
		got, ok := (<-events).Payload.(event.RedirectUndelivered)
		if !ok || got.Reason != event.UndeliveredCallEnded {
			t.Errorf("got %+v", got)
		}
	})
}

// ended waits for the agent to end the call itself.
func (c *call) ended(within time.Duration) {
	c.t.Helper()
	select {
	case err := <-c.done:
		if err != nil {
			c.t.Errorf("Run() error = %v", err)
		}
	case <-time.After(within):
		c.t.Fatalf("the call did not end within %v", within)
	}
}

func TestSilentCallerIsAskedOnceThenTheCallEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		time.Sleep(59 * time.Second)
		c.expectSaid()
		time.Sleep(2 * time.Second)
		c.expectSaid("still there?")
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		time.Sleep(21 * time.Second)
		c.expectSaid("still there?", "goodbye")
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		c.ended(time.Second)
	})
}

func TestAnsweringKeepsTheCallGoing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		time.Sleep(61 * time.Second)
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{},
			session.CallerStartedSpeaking{}, session.CallerFinishedTurn{Text: "yes"})
		time.Sleep(thinkTime)
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		time.Sleep(50 * time.Second)
		c.expectSaid("still there?", "okay")
		c.hangUp()
	})
}

func TestLongCallEndsWithoutCuttingTheCallerOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		for range 29 { // a caller who never pauses
			time.Sleep(10 * time.Second)
			c.notify(session.CallerStartedSpeaking{})
		}
		time.Sleep(12 * time.Second) // two seconds past the limit
		c.expectSaid()
		c.redirect("gate", true)
		c.notify(session.CallerStartedSpeaking{})
		time.Sleep(14 * time.Second)
		c.expectSaid("goodbye")
		c.ended(15 * time.Second) // even if the goodbye is never reported as said
		last := c.payloads()
		if undelivered, ok := last[0].(event.RedirectUndelivered); !ok || undelivered.Redirect.Place != "gate" {
			t.Errorf("the waiting redirect was lost: %+v", last)
		}
	})
}

func TestOnlySomebodyWhoWasSentCanFindAPlaceEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		tell := func(text string) int {
			c.notify(session.CallerFinishedTurn{Text: text})
			time.Sleep(thinkTime)
			synctest.Wait() // until the reply has been worked out
			c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
			empty := 0
			for _, p := range c.payloads() {
				if _, ok := p.(event.PlaceEmpty); ok {
					empty++
				}
			}
			return empty
		}
		if tell("nobody here") != 0 {
			t.Error("a caller who was never sent anywhere found a place empty")
		}
		c.redirect("gate", false)
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		c.payloads()
		if first, second := tell("nobody here"), tell("nobody here"); first != 1 || second != 0 {
			t.Errorf("reported %d and then %d times, want once", first, second)
		}
		c.hangUp()
	})
}

// The agent answers in the language it hears, but one or two words are not enough
// to tell which one that is.
func TestTheAgentFollowsTheCallersLanguage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		speak := func(text, language string) {
			c.notify(session.CallerStartedSpeaking{}, session.CallerFinishedTurn{Text: text, Language: language})
			time.Sleep(thinkTime)
			synctest.Wait()
			c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		}
		redirect := func(want string) {
			t.Helper()
			c.said = nil
			c.redirect("park", false)
			c.expectSaid(want)
			c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		}
		speak("no", "es")
		redirect("go to park")
		speak("no lo he visto", "es-MX")
		redirect("es: go to park")
		if got := c.said[0].Language; got != domain.Spanish {
			t.Errorf("the words were sent in %q, want Spanish", got)
		}
		speak("ich habe ihn nicht gesehen", "de") // not a language it speaks
		redirect("es: go to park")
		speak("sorry I meant English", "en")
		redirect("go to park")
		c.hangUp()
	})
}

func TestTheCallIsHandedOverOnceTheFamilyWasAnnounced(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		f := domain.Redirect{Place: "park", News: domain.NewsFamily, ExpiresAt: time.Now().Add(time.Minute)}
		if err := c.session.Deliver(f); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		c.expectSaid("meet the family")
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		if err := <-c.done; err != nil || !c.session.HandedOver() {
			t.Errorf("Run() = %v, handed over: %v; want the agent to leave", err, c.session.HandedOver())
		}
	})
}

func TestEverybodyIsToldThatTheSearchIsOver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := afterOpening(t)
		c.notify(session.CallerStartedSpeaking{})
		if err := c.session.End(); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		c.expectSaid() // they are still talking
		c.notify(session.CallerFinishedTurn{Text: "silent"})
		c.expectSaid("search over")
		c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{})
		if err := <-c.done; err != nil {
			t.Errorf("Run() error = %v", err)
		}
	})
}

// Only people on the list can leave it. Anybody else gets an ordinary answer.
func TestACallerCanLeaveTheList(t *testing.T) {
	for neighbor, want := range map[domain.NeighborID]string{"nbor_1": "removed", "": "okay"} {
		synctest.Test(t, func(t *testing.T) {
			c := startCallWith(t, domain.Caller{Neighbor: neighbor})
			c.notify(session.AgentStartedSpeaking{}, session.AgentFinishedSpeaking{}, session.CallerFinishedTurn{Text: "never call again"})
			time.Sleep(thinkTime)
			synctest.Wait()
			c.expectSaid("opening", want)
			left := 0
			for _, payload := range c.payloads() {
				if p, ok := payload.(event.NeighborLeft); ok && p.Neighbor == neighbor {
					left++
				}
			}
			if (left == 1) != (neighbor != "") {
				t.Errorf("neighbor %q: %d requests to leave", neighbor, left)
			}
			c.notify(session.HungUp{})
			<-c.done
		})
	}
}
