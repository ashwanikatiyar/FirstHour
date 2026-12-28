package event

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/queue"
)

// ErrBusClosed means the bus has shut down.
var ErrBusClosed = errors.New("event bus is closed")

// MemoryBus delivers events inside one process.
//
// Publishing never waits for a subscriber. Each subscriber has its own queue,
// so a slow map connection cannot delay a phone call, and a service may publish
// while it handles an event without any risk of a deadlock.
type MemoryBus struct {
	log   *slog.Logger
	limit int

	mu            sync.Mutex
	closed        bool
	subscriptions map[*memorySubscription]struct{}
	sequences     map[domain.SearchID]int64
}

var _ Bus = (*MemoryBus)(nil)

// NewMemoryBus returns a running bus. Limit is the most events one subscriber
// may have waiting.
func NewMemoryBus(log *slog.Logger, limit int) *MemoryBus {
	return &MemoryBus{
		log:           log,
		limit:         limit,
		subscriptions: make(map[*memorySubscription]struct{}),
		sequences:     make(map[domain.SearchID]int64),
	}
}

// Publish numbers the event and queues it for every interested subscriber.
func (b *MemoryBus) Publish(ctx context.Context, searchID domain.SearchID, payload Payload) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrBusClosed
	}

	b.sequences[searchID]++
	event := Event{SearchID: searchID, Sequence: b.sequences[searchID], OccurredAt: time.Now(), Payload: payload}
	if payload.EventType() == TypeSearchClosed {
		delete(b.sequences, searchID)
	}

	// Queueing under the lock keeps the same order for every subscriber.
	for subscription := range b.subscriptions {
		if !subscription.wants(payload.EventType()) {
			continue
		}
		if err := subscription.queue.Put(event); errors.Is(err, queue.ErrFull) {
			b.log.ErrorContext(ctx, "event dropped because a subscriber is too far behind",
				slog.String(constants.LogKeyConsumer, subscription.name),
				slog.String(constants.LogKeyEvent, string(payload.EventType())),
				slog.String(constants.LogKeySearchID, string(searchID)),
			)
		}
	}
	return nil
}

// Resume continues the numbering of a search that another server began.
func (b *MemoryBus) Resume(searchID domain.SearchID, last int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sequences[searchID] = max(b.sequences[searchID], last)
}

// Subscribe starts receiving events published from now on.
func (b *MemoryBus) Subscribe(name string, types ...Type) Subscription {
	subscription := &memorySubscription{
		name:  name,
		types: types,
		queue: queue.New[Event](b.limit),
		out:   make(chan Event),
		done:  make(chan struct{}),
		last:  make(chan struct{}),
	}
	subscription.detach = func() {
		b.mu.Lock()
		delete(b.subscriptions, subscription)
		b.mu.Unlock()
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		close(subscription.done)
	} else {
		b.subscriptions[subscription] = struct{}{}
	}
	go subscription.deliver()
	return subscription
}

// Close ends every subscription and refuses new events.
func (b *MemoryBus) Close() {
	b.mu.Lock()
	b.closed = true
	subscriptions := b.subscriptions
	b.subscriptions = nil
	b.mu.Unlock()
	for subscription := range subscriptions {
		subscription.Close()
	}
}

// Drain refuses new events but lets every subscriber finish what is waiting.
// Their channels close after the last event.
func (b *MemoryBus) Drain() {
	b.mu.Lock()
	b.closed = true
	subscriptions := b.subscriptions
	b.subscriptions = nil
	b.mu.Unlock()
	for subscription := range subscriptions {
		close(subscription.last)
	}
}

type memorySubscription struct {
	name   string
	types  []Type
	queue  *queue.Queue[Event]
	detach func()

	out  chan Event
	done chan struct{} // closed when the subscriber is gone
	last chan struct{} // closed when no more events will come
	once sync.Once
}

func (s *memorySubscription) Events() <-chan Event { return s.out }

func (s *memorySubscription) Close() {
	s.once.Do(func() {
		s.detach()
		s.queue.Close()
		close(s.done)
	})
}

func (s *memorySubscription) wants(kind Type) bool {
	return len(s.types) == 0 || slices.Contains(s.types, kind)
}

func (s *memorySubscription) deliver() {
	defer close(s.out)
	for ending := false; !ending; {
		select {
		case <-s.done:
			return
		case <-s.queue.Ready():
		case <-s.last:
			ending = true
		}
		for _, event := range s.queue.TakeAll() {
			select {
			case <-s.done:
				return
			case s.out <- event:
			}
		}
	}
}
