// Package simulator imitates a phone line. It takes as long to say something as
// a person would, and it reports the same signals a real line does.
package simulator

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

// Pace sets how fast people and the agent talk.
type Pace struct {
	Word       time.Duration // time to say one word
	VoiceDelay time.Duration // time before the agent's voice starts
}

func (p Pace) duration(text string) time.Duration {
	return time.Duration(len(strings.Fields(text))) * p.Word
}

// Voice says who is talking.
type Voice int

// The two voices on a line.
const (
	VoiceAgent Voice = iota
	VoiceCaller
)

// Listener hears each sentence when it starts, and is told when the agent stops
// in the middle of one.
type Listener interface {
	Spoke(voice Voice, text string)
	CutShort(text string)
}

// Line is one simulated call. It works as the session's speaker.
type Line struct {
	pace     Pace
	listener Listener
	notify   func(session.Signal) error

	mu      sync.Mutex
	waiting []string
	playing context.CancelFunc // stops the words being said now, if any
	wake    chan struct{}
}

var _ session.Speaker = (*Line)(nil)

// NewLine returns a silent line.
func NewLine(pace Pace, listener Listener) *Line {
	return &Line{pace: pace, listener: listener, wake: make(chan struct{}, 1)}
}

// Connect joins the line to a session. Call it before Run.
func (l *Line) Connect(s *session.Session) { l.notify = s.Notify }

// Say queues the agent's words, or stops the current ones to say these instead.
func (l *Line) Say(_ context.Context, utterance session.Utterance) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if utterance.ReplaceCurrent {
		l.waiting = nil
		if l.playing != nil {
			l.playing()
		}
	}
	l.waiting = append(l.waiting, utterance.Text)
	select {
	case l.wake <- struct{}{}:
	default:
	}
	return nil
}

// Run plays the agent's words until ctx ends.
func (l *Line) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-l.wake:
		}
		for {
			text, sentence, more := l.next(ctx)
			if !more {
				break
			}
			l.play(sentence, text)
		}
	}
}

func (l *Line) next(ctx context.Context) (string, context.Context, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.playing != nil {
		l.playing()
		l.playing = nil
	}
	if len(l.waiting) == 0 || ctx.Err() != nil {
		return "", nil, false
	}
	text := l.waiting[0]
	l.waiting = l.waiting[1:]
	sentence, stop := context.WithCancel(ctx)
	l.playing = stop
	return text, sentence, true
}

func (l *Line) play(ctx context.Context, text string) {
	if !sleep(ctx, l.pace.VoiceDelay) {
		return
	}
	l.signal(session.AgentStartedSpeaking{})
	l.listener.Spoke(VoiceAgent, text)
	if !sleep(ctx, l.pace.duration(text)) {
		l.listener.CutShort(text)
		return
	}
	l.signal(session.AgentFinishedSpeaking{})
}

// CallerSays plays one sentence from the caller and returns when it ends.
func (l *Line) CallerSays(ctx context.Context, text string) {
	l.signal(session.CallerStartedSpeaking{})
	l.listener.Spoke(VoiceCaller, text)
	if sleep(ctx, l.pace.duration(text)) {
		l.signal(session.CallerFinishedTurn{Text: text})
	}
}

// HangUp ends the call.
func (l *Line) HangUp() { l.signal(session.HungUp{}) }

// signal tells the session what happened. It fails only once the call is over,
// and then nobody needs to know.
func (l *Line) signal(signal session.Signal) { _ = l.notify(signal) }

func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
