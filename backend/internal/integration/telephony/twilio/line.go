// Package twilio connects live calls to Twilio.
package twilio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/relay"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/queue"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/socket"
)

// Line is one real call. It turns Conversation Relay messages into the signals
// a session expects, and says the session's words.
//
// A session needs to know exactly when each utterance begins and ends. Twilio
// does not report that directly, and two habits seen on real calls matter:
//
//   - When a caller talks over the agent, "agent stopped speaking" arrives a few
//     milliseconds before "interrupted". Taken at its word, it would make a
//     cut-off sentence look finished.
//   - "Agent is speaking" stays on while one utterance follows another, so it
//     cannot show where the second one starts.
//
// The line therefore follows the words Twilio reports as played, and lets a stop
// settle for a moment before believing it.
//
// If the connection breaks, the report about the current words may be lost. The
// line then assumes that they were said, once they had the time for it or the
// caller has moved on.
type Line struct {
	log     *slog.Logger
	socket  socket.Socket
	notify  func(session.Signal) error
	orders  *queue.Queue[session.Utterance]
	resumed <-chan struct{} // nil if the socket cannot come back

	// Everything below belongs to the goroutine in Run.
	current *utterance          // what the agent is saying, or is about to
	waiting []session.Utterance // what the agent will say after that
	settle  *time.Timer         // runs while a stop may still be an interruption
	quiet   *time.Timer         // runs after the caller's voice stops
}

// utterance follows one text while Twilio plays it.
type utterance struct {
	letters  string // the text without spaces, which Twilio may change
	played   string // the letters heard so far
	started  bool
	doubtful bool // the connection broke while it was being said
}

var _ session.Speaker = (*Line)(nil)

// NewLine returns a line for an open socket.
func NewLine(log *slog.Logger, connection socket.Socket) *Line {
	return &Line{
		log:    log,
		socket: connection,
		orders: queue.New[session.Utterance](constants.SessionMailboxLimit),
		settle: stoppedTimer(),
		quiet:  stoppedTimer(),
	}
}

// Connect joins the line to a session. Call it before Run.
func (l *Line) Connect(s *session.Session) { l.notify = s.Notify }

// ExpectResume tells the line how it learns that a lost connection has come back.
// Call it before Run.
func (l *Line) ExpectResume(resumed <-chan struct{}) { l.resumed = resumed }

// Say hands over words to be spoken.
func (l *Line) Say(_ context.Context, words session.Utterance) error { return l.orders.Put(words) }

// Run carries messages until the call ends. It tells the session when it does.
func (l *Line) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer l.orders.Close()
	defer l.signal(session.HungUp{})

	incoming, readErr := l.read(ctx)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case message, open := <-incoming:
			if !open {
				return <-readErr
			}
			if err := l.receive(ctx, message); err != nil {
				return err
			}
		case <-l.orders.Ready():
			for _, words := range l.orders.TakeAll() {
				if err := l.order(ctx, words); err != nil {
					return err
				}
			}
		case <-l.settle.C: // nobody interrupted, so the words ended by themselves
			if err := l.finish(ctx); err != nil {
				return err
			}
		case <-l.resumed:
			l.onResumed()
		case <-l.quiet.C:
			l.signal(session.CallerWentQuiet{})
		}
	}
}

// read decodes messages until the socket closes. The error channel then holds
// the reason, or nil if the call simply ended.
func (l *Line) read(ctx context.Context) (<-chan any, <-chan error) {
	incoming, failed := make(chan any), make(chan error, 1)
	go func() {
		defer close(incoming)
		for {
			data, err := l.socket.Read(ctx)
			if errors.Is(err, io.EOF) {
				failed <- nil
				return
			}
			if err != nil {
				failed <- fmt.Errorf("read from call: %w", err)
				return
			}
			message, err := relay.Decode(data)
			if err != nil { // the content may hold a caller's words, so it is not logged
				l.log.WarnContext(ctx, "ignored a relay message", slog.Any(constants.LogKeyError, err))
				continue
			}
			select {
			case incoming <- message:
			case <-ctx.Done():
				failed <- ctx.Err()
				return
			}
		}
	}()
	return incoming, failed
}

func (l *Line) receive(ctx context.Context, message any) error {
	select { // what arrives on a new connection must be read as such
	case <-l.resumed:
		l.onResumed()
	default:
	}
	switch m := message.(type) {
	case relay.Prompt:
		if m.Last && l.current != nil && l.current.doubtful {
			if err := l.finish(ctx); err != nil {
				return err
			}
		}
		l.onPrompt(m)
	case relay.Interrupt:
		l.onInterrupt(m)
	case relay.Info:
		return l.onInfo(ctx, m)
	case relay.Error:
		l.log.ErrorContext(ctx, "relay reported an error", slog.String("description", m.Description))
	}
	return nil
}

// onResumed gives the current words the time they need at most.
func (l *Line) onResumed() {
	if l.current != nil {
		l.current.doubtful = true
		l.settle.Reset(time.Duration(len([]rune(l.current.letters))) * constants.RelayLetterTime)
	}
}

func (l *Line) onPrompt(m relay.Prompt) {
	if !m.Last {
		l.signal(session.CallerStartedSpeaking{}) // still talking
		return
	}
	l.quiet.Stop()
	text := strings.TrimSpace(m.VoicePrompt)
	if text == "" {
		l.signal(session.CallerWentQuiet{})
		return
	}
	l.signal(session.CallerFinishedTurn{Text: text, Language: m.Lang})
}

func (l *Line) onInterrupt(m relay.Interrupt) {
	l.settle.Stop()
	l.current, l.waiting = nil, nil
	l.signal(session.CallerInterrupted{Heard: m.UtteranceUntilInterrupt})
}

func (l *Line) onInfo(ctx context.Context, m relay.Info) error {
	switch m.Name {
	case constants.RelayInfoClientSpeaking:
		if m.Text() == constants.RelayInfoOn {
			l.quiet.Stop()
			l.signal(session.CallerStartedSpeaking{})
		} else {
			l.quiet.Reset(constants.RelayQuietAfter)
		}
	case constants.RelayInfoAgentSpeaking:
		if m.Text() == constants.RelayInfoOn {
			l.settle.Stop() // only a short pause between two sentences
			l.start()
		} else if l.current != nil && l.current.started {
			l.settle.Reset(constants.RelaySettleAfter)
		}
	case constants.RelayInfoTokensPlayed:
		return l.onPlayed(ctx, m.Text())
	}
	return nil
}

// onPlayed follows the words of the current utterance. Words that do not
// continue it belong to an earlier one that was replaced.
func (l *Line) onPlayed(ctx context.Context, text string) error {
	if l.current == nil {
		return nil
	}
	played := l.current.played + lettersOf(text)
	if !strings.HasPrefix(l.current.letters, played) {
		return nil
	}
	l.start()
	l.current.played = played
	if len(played) < len(l.current.letters) {
		return nil
	}
	return l.finish(ctx)
}

// order says words now, or after the current ones.
func (l *Line) order(ctx context.Context, words session.Utterance) error {
	if words.ReplaceCurrent {
		l.settle.Stop()
		l.current, l.waiting = nil, nil
	}
	if l.current != nil {
		l.waiting = append(l.waiting, words)
		return nil
	}
	return l.speak(ctx, words)
}

func (l *Line) speak(ctx context.Context, words session.Utterance) error {
	l.current = &utterance{letters: lettersOf(words.Text)}
	ctx, cancel := context.WithTimeout(ctx, constants.RelayWriteTimeout)
	defer cancel()
	if err := socket.WriteJSON(ctx, l.socket, relay.NewText(words.Text, voiceOf(words.Language))); err != nil {
		return fmt.Errorf("write to call: %w", err)
	}
	return nil
}

// voiceOf names the voice for a language. English needs none, because every call
// begins with it.
func voiceOf(language domain.Language) string {
	switch language {
	case domain.Spanish:
		return constants.RelaySpanish
	case domain.Hindi:
		return constants.RelayHindi
	case domain.English:
	}
	return ""
}

func (l *Line) start() {
	if l.current != nil && !l.current.started {
		l.current.started = true
		l.signal(session.AgentStartedSpeaking{})
	}
}

func (l *Line) finish(ctx context.Context) error {
	l.settle.Stop()
	if l.current == nil {
		return nil
	}
	l.start() // if even the beginning was never reported
	l.current = nil
	l.signal(session.AgentFinishedSpeaking{})
	if len(l.waiting) == 0 {
		return nil
	}
	next := l.waiting[0]
	l.waiting = l.waiting[1:]
	return l.speak(ctx, next)
}

// signal fails only once the session is over, and then nobody needs to know.
func (l *Line) signal(signal session.Signal) { _ = l.notify(signal) }

// lettersOf removes spaces, because Twilio may split and join text around them.
func lettersOf(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, text)
}

func stoppedTimer() *time.Timer {
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	return timer
}
