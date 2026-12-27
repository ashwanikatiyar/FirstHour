package twilio_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/telephony/twilio"
)

var errLost = errors.New("connection reset")

// wire is a connection that can break.
type wire struct {
	incoming chan string
	broken   chan struct{}
	sent     []string
}

func newWire(messages ...string) *wire {
	w := &wire{incoming: make(chan string, 20), broken: make(chan struct{})}
	for _, message := range messages {
		w.incoming <- message
	}
	return w
}

func (w *wire) Read(ctx context.Context) ([]byte, error) {
	select { // what has arrived is read before the break is noticed
	case message := <-w.incoming:
		return []byte(message), nil
	default:
	}
	select {
	case message, open := <-w.incoming:
		if !open {
			return nil, io.EOF
		}
		return []byte(message), nil
	case <-w.broken:
		return nil, errLost
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (w *wire) Write(_ context.Context, data []byte) error {
	select {
	case <-w.broken:
		return errLost
	default:
		w.sent = append(w.sent, string(data))
		return nil
	}
}

func (w *wire) Close() error { return nil }

const (
	report = `{"type":"prompt","voicePrompt":"I saw him.","last":true}`
	partly = `{"type":"prompt","voicePrompt":"I saw","last":false}`
	thanks = `{"type":"prompt","voicePrompt":"Thank you.","last":true}`
)

func TestALostConnectionDoesNotLoseTheCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := newWire(report)
		call := twilio.NewResumable(first)
		var got []string
		ended := make(chan error, 1)
		go func() {
			for {
				data, err := call.Read(t.Context())
				if err != nil {
					ended <- err
					return
				}
				got = append(got, string(data))
			}
		}()
		synctest.Wait()
		close(first.broken)
		written := make(chan error, 1)
		go func() { written <- call.Write(t.Context(), []byte("words said meanwhile")) }()
		time.Sleep(2 * time.Second)

		second := newWire(report, partly, thanks) // Twilio repeats the first one
		released := make(chan struct{})
		go func() { call.Resume(t.Context(), second); close(released) }()
		synctest.Wait()
		if err := <-written; err != nil || !slices.Equal(second.sent, []string{"words said meanwhile"}) {
			t.Errorf("sent %q, %v; want the words on the new connection", second.sent, err)
		}
		if want := []string{report, partly, thanks}; !slices.Equal(got, want) {
			t.Errorf("read %s\nwant %s", strings.Join(got, " "), strings.Join(want, " "))
		}

		time.Sleep(time.Minute)
		second.incoming <- report // they really say it again
		synctest.Wait()
		if len(got) != 4 {
			t.Error("a sentence was ignored long after the connection came back")
		}
		close(second.incoming) // now they hang up
		if err := <-ended; !errors.Is(err, io.EOF) {
			t.Errorf("Read() error = %v, want io.EOF", err)
		}
		_ = call.Close()
		<-released
	})
}

func TestACallThatDoesNotComeBackEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := newWire()
		call := twilio.NewResumable(first)
		close(first.broken)
		began := time.Now()
		if _, err := call.Read(t.Context()); !errors.Is(err, io.EOF) {
			t.Errorf("Read() error = %v, want io.EOF", err)
		}
		if waited := time.Since(began); waited < 5*time.Second || waited > 20*time.Second {
			t.Errorf("waited %v", waited)
		}
		_ = call.Close()
		call.Resume(t.Context(), newWire()) // too late, and must return
		if err := call.Write(t.Context(), nil); err == nil {
			t.Error("a call that is over still accepts words")
		}
	})
}
