package twilio

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/relay"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/socket"
)

// Resumable is one socket that survives a lost connection. Twilio keeps the
// caller on the line, connects again within seconds, and sends what was missed.
// Whoever reads or writes in the meantime simply waits.
type Resumable struct {
	mu       sync.Mutex
	current  socket.Socket
	replaced chan struct{} // closed and replaced whenever a new connection arrives
	closed   bool
	resumed  time.Time
	news     chan struct{} // holds a value after a new connection arrived
	heard    []sentence    // what the caller said lately
}

// sentence is a finished sentence, as Twilio sent it.
type sentence struct {
	data []byte
	at   time.Time
}

var _ socket.Socket = (*Resumable)(nil)

// NewResumable starts with an open connection.
func NewResumable(connection socket.Socket) *Resumable {
	return &Resumable{current: connection, replaced: make(chan struct{}), news: make(chan struct{}, 1)}
}

// Resumed receives a value whenever a lost connection has come back.
func (r *Resumable) Resumed() <-chan struct{} { return r.news }

// Resume continues with a new connection. It returns when that one is lost or
// the call is over, because the connection closes with the request it came from.
func (r *Resumable) Resume(ctx context.Context, connection socket.Socket) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	old := r.current
	r.current, r.resumed = connection, time.Now()
	close(r.replaced)
	r.replaced = make(chan struct{})
	next := r.replaced
	select {
	case r.news <- struct{}{}:
	default:
	}
	r.mu.Unlock()
	_ = old.Close() // it is broken, but a reader may not have noticed yet

	select {
	case <-next:
	case <-ctx.Done():
	}
}

// Read returns the next message. It returns io.EOF once the caller has hung up,
// or if a lost connection does not come back.
func (r *Resumable) Read(ctx context.Context) ([]byte, error) {
	for {
		connection, replaced, closed := r.now()
		if closed {
			return nil, io.EOF
		}
		data, err := connection.Read(ctx)
		if err == nil {
			if r.isRepeat(data) {
				continue
			}
			return data, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if again := r.changed(replaced); again {
			continue
		}
		if errors.Is(err, io.EOF) || !r.wait(ctx, replaced) {
			return nil, io.EOF
		}
	}
}

// Write sends a message, if necessary on the next connection.
func (r *Resumable) Write(ctx context.Context, data []byte) error {
	for {
		connection, replaced, closed := r.now()
		if closed {
			return io.ErrClosedPipe
		}
		err := connection.Write(ctx, data)
		if err == nil || ctx.Err() != nil {
			return err
		}
		if !r.wait(ctx, replaced) {
			return err
		}
	}
}

// Close ends the call for good.
func (r *Resumable) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	close(r.replaced)
	return r.current.Close()
}

func (r *Resumable) now() (current socket.Socket, replaced chan struct{}, closed bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.current, r.replaced, r.closed
}

func (r *Resumable) changed(replaced chan struct{}) bool {
	select {
	case <-replaced:
		return true
	default:
		return false
	}
}

// wait returns true once there is another connection to try.
func (r *Resumable) wait(ctx context.Context, replaced chan struct{}) bool {
	giveUp := time.NewTimer(constants.RelayReconnectFor)
	defer giveUp.Stop()
	select {
	case <-replaced:
		return true
	case <-giveUp.C:
	case <-ctx.Done():
	}
	return false
}

// isRepeat remembers what the caller said, and reports whether Twilio sends it a
// second time after a lost connection. Its documentation leaves open whether that
// happens, and acting twice on one report would be wrong.
func (r *Resumable) isRepeat(data []byte) bool {
	message, err := relay.Decode(data)
	if prompt, ok := message.(relay.Prompt); err != nil || !ok || !prompt.Last {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	r.heard = slices.DeleteFunc(r.heard, func(old sentence) bool { return now.Sub(old.at) > constants.RelayRemember })
	if now.Sub(r.resumed) < constants.RelayReplayFor {
		for _, old := range r.heard {
			if old.at.Before(r.resumed) && bytes.Equal(old.data, data) {
				return true
			}
		}
	}
	r.heard = append(r.heard, sentence{data: data, at: now})
	return false
}
