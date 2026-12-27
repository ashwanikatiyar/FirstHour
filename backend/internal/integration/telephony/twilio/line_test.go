package twilio_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/relay"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/ai/scripted"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/telephony/twilio"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

const (
	openingText  = "Hi, I'm FirstHour."
	redirectText = "One moment, I have news. Please go to the park gate."
)

type phrases struct{}

func (phrases) Opening(domain.Subject, bool) string                 { return openingText }
func (phrases) Redirect(domain.Subject, domain.News, string) string { return redirectText }
func (phrases) StillThere() string                                  { return "still there?" }
func (phrases) Family(domain.Subject, string) string                { return "" }
func (phrases) SearchOver(domain.Subject) string                    { return "" }
func (phrases) Removed() string                                     { return "" }
func (phrases) Goodbye() string                                     { return "goodbye" }
func (phrases) DidNotCatch() string                                 { return "Sorry?" }

// fakeSocket plays the part of Twilio.
type fakeSocket struct {
	toServer chan []byte
	once     sync.Once

	mu     sync.Mutex
	said   []string
	voices []string
}

func (f *fakeSocket) Read(ctx context.Context) ([]byte, error) {
	select {
	case data, open := <-f.toServer:
		if !open {
			return nil, io.EOF
		}
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (f *fakeSocket) Write(_ context.Context, data []byte) error {
	var text relay.Text
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.said, f.voices = append(f.said, text.Token), append(f.voices, text.Lang)
	return nil
}

func (f *fakeSocket) Close() error {
	f.once.Do(func() { close(f.toServer) })
	return nil
}

// call is a real session on a real line, with a fake Twilio at the other end.
type call struct {
	t       *testing.T
	socket  *fakeSocket
	session *session.Session
	events  event.Subscription
	bus     *event.MemoryBus
	seen    int
}

func startCall(t *testing.T) *call { return startCallOn(t, nil) }

func startCallOn(t *testing.T, resumed <-chan struct{}) *call {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := event.NewMemoryBus(log, 100)
	c := &call{t: t, socket: &fakeSocket{toServer: make(chan []byte)}, bus: bus, events: bus.Subscribe("test")}
	line := twilio.NewLine(log, c.socket)
	line.ExpectResume(resumed)
	understander := &scripted.Understander{}
	understander.Expect("I'm by the library.", scripted.Answer{Reply: "Thank you."})
	c.session = session.New("call_1", domain.Caller{}, domain.Search{ID: "srch_1"}, line, session.Dependencies{
		Log: log, Events: bus, Phrasebooks: func(domain.Language) session.Phrasebook { return phrases{} },
		Understander: understander,
		Timing:       session.Timing{UnderstandTimeout: time.Second, StuckAfter: 30 * time.Second, RedirectAttempts: 2, HeardRatio: 0.8, MaxLength: time.Hour, AskAfter: time.Hour},
	})
	line.Connect(c.session)
	go func() { _ = line.Run(t.Context()) }()
	go func() { _ = c.session.Run(t.Context()) }()
	synctest.Wait()
	return c
}

func (c *call) end() {
	_ = c.socket.Close()
	synctest.Wait()
	c.bus.Close()
	synctest.Wait()
}

// twilio sends messages the way Twilio would, one after another.
func (c *call) twilio(messages ...string) {
	for _, message := range messages {
		c.socket.toServer <- []byte(message)
		synctest.Wait()
	}
}

func (c *call) deliver() { c.deliverNews(domain.NewsConfirmed) }

func (c *call) deliverNews(news domain.News) {
	c.t.Helper()
	redirect := domain.Redirect{ID: "rdir_1", News: news, ExpiresAt: time.Now().Add(time.Minute)}
	if err := c.session.Deliver(redirect); err != nil {
		c.t.Fatal(err)
	}
	synctest.Wait()
}

// expectSaid checks what the agent said since the last check.
func (c *call) expectSaid(want ...string) {
	c.t.Helper()
	synctest.Wait()
	c.socket.mu.Lock()
	defer c.socket.mu.Unlock()
	got := c.socket.said[c.seen:]
	c.seen = len(c.socket.said)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		c.t.Errorf("said %q, want %q", got, want)
	}
}

// outcome returns the last thing that happened to the redirect.
func (c *call) outcome() event.Type {
	c.t.Helper()
	synctest.Wait()
	var last event.Type
	for {
		select {
		case e := <-c.events.Events():
			if e.Payload.EventType() == event.TypeRedirectSpoken || e.Payload.EventType() == event.TypeRedirectUndelivered {
				last = e.Payload.EventType()
			}
		default:
			return last
		}
	}
}

func info(name, value string) string {
	encoded, _ := json.Marshal(map[string]string{"type": "info", "name": name, "value": value})
	return string(encoded)
}

func prompt(text string, last bool) string {
	encoded, _ := json.Marshal(map[string]any{"type": "prompt", "voicePrompt": text, "lang": "en-US", "last": last})
	return string(encoded)
}

func interrupted(heard string) string {
	encoded, _ := json.Marshal(map[string]any{"type": "interrupt", "utteranceUntilInterrupt": heard, "durationUntilInterruptMs": 900})
	return string(encoded)
}

const setup = `{"type":"setup","sessionId":"VX1","callSid":"CA1","customParameters":{"token":"x"}}`

var (
	agentOn   = info("agentSpeaking", "on")
	agentOff  = info("agentSpeaking", "off")
	callerOn  = info("clientSpeaking", "on")
	callerOff = info("clientSpeaking", "off")
)

func settle() { time.Sleep(200 * time.Millisecond) }

func TestRedirectWaitsForTheCallerThenCountsAsHeard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		defer c.end()
		c.twilio(setup)
		c.expectSaid(openingText)
		c.twilio(agentOn, info("tokensPlayed", openingText), agentOff)
		settle()

		c.twilio(callerOn, prompt("I'm by", false))
		c.deliver()
		c.expectSaid() // the caller is still talking
		c.twilio(callerOff, prompt("I'm by the library.", true))
		c.expectSaid("Thank you.")
		c.twilio(agentOn, info("tokensPlayed", "Thank you."))
		c.expectSaid(redirectText)
		if got := c.outcome(); got != "" {
			t.Errorf("the redirect counted as %q before it was said", got)
		}
		// The agent's voice never reports a pause between the two.
		c.twilio(info("tokensPlayed", "One moment, I have news. "), info("tokensPlayed", "Please go to the park gate."), agentOff)
		if got := c.outcome(); got != event.TypeRedirectSpoken {
			t.Errorf("outcome = %q", got)
		}
	})
}

func TestCutOffRedirectIsSaidAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		defer c.end()
		c.twilio(agentOn, agentOff)
		settle()
		c.deliver()
		c.expectSaid(openingText, redirectText)

		// The order seen on real calls: the agent stops just before the interruption.
		c.twilio(agentOn, info("tokensPlayed", "One moment, "), callerOn, agentOff)
		time.Sleep(3 * time.Millisecond)
		c.twilio(interrupted("One moment,"))
		if got := c.outcome(); got != "" {
			t.Fatalf("a cut-off redirect counted as %q", got)
		}
		c.twilio(callerOff, prompt("I'm by the library.", true))
		c.expectSaid("Thank you.")
		c.twilio(agentOn, agentOff)
		settle()
		c.expectSaid(redirectText)
	})
}

func TestConfirmedRedirectReplacesTheAgentsOwnWords(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		defer c.end()
		c.twilio(agentOn, info("tokensPlayed", "Hi, "))
		c.deliver()
		c.expectSaid(openingText, redirectText)
		// What is left of the opening arrives late and must not end the redirect.
		c.twilio(info("tokensPlayed", "I'm FirstHour."))
		if got := c.outcome(); got != "" {
			t.Errorf("outcome = %q before the redirect was said", got)
		}
		c.twilio(info("tokensPlayed", redirectText))
		if got := c.outcome(); got != event.TypeRedirectSpoken {
			t.Errorf("outcome = %q", got)
		}
	})
}

func TestNoiseEndsByItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		defer c.end()
		c.twilio(agentOn, agentOff)
		settle()
		c.expectSaid(openingText)
		c.twilio(callerOn, callerOff) // a passing car
		c.deliver()
		c.expectSaid()
		time.Sleep(4 * time.Second)
		c.expectSaid(redirectText)
	})
}

func TestBadMessagesDoNotEndTheCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		defer c.end()
		c.twilio(`not json`, `{"type":"surprise"}`, `{"type":"info","name":"tokensPlayed","value":7}`, `{"type":"prompt","voicePrompt":5}`)
		c.twilio(agentOn, agentOff)
		settle()
		c.deliver()
		c.expectSaid(openingText, redirectText)
	})
}

// Twilio reports the language of each sentence, and must be told which voice to
// answer with.
func TestTheVoiceFollowsTheCallersLanguage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := startCall(t)
		c.twilio(agentOn, info("tokensPlayed", openingText), agentOff)
		c.twilio(`{"type":"prompt","voicePrompt":"no lo he visto","lang":"es","last":true}`)
		c.deliver()
		c.socket.mu.Lock()
		voices := c.socket.voices
		c.socket.mu.Unlock()
		if want := []string{"", "es-US"}; !slices.Equal(voices, want) {
			t.Errorf("voices = %q, want %q", voices, want)
		}
		c.end()
	})
}

// The connection breaks while the agent speaks, and nobody reports the end.
func TestTheAgentGoesOnAfterALostReport(t *testing.T) {
	for name, callerMovesOn := range map[string]bool{"the caller answers": true, "silence": false} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				resumed := make(chan struct{}, 1)
				c := startCallOn(t, resumed)
				c.expectSaid(openingText)
				resumed <- struct{}{}
				if callerMovesOn {
					c.twilio(`{"type":"prompt","voicePrompt":"I'm by the library.","last":true}`)
					c.expectSaid("Thank you.")
				} else {
					c.deliverNews(domain.NewsCheck) // it waits for the current words
					c.expectSaid()
					time.Sleep(5 * time.Second)
					c.expectSaid(redirectText)
				}
				c.end()
			})
		})
	}
}
