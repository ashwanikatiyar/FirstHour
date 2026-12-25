// Package queue provides a bounded queue whose writers never wait. It suits a
// reader that also waits for other things, such as timers or cancellation.
package queue

import (
	"errors"
	"sync"
)

// Errors returned by Put.
var (
	ErrFull   = errors.New("queue is full")
	ErrClosed = errors.New("queue is closed")
)

// Queue passes values from many writers to one reader, in order.
type Queue[T any] struct {
	limit int
	ready chan struct{}

	mu     sync.Mutex
	items  []T
	closed bool
}

// New returns an empty queue that holds up to limit values.
func New[T any](limit int) *Queue[T] {
	return &Queue[T]{limit: limit, ready: make(chan struct{}, 1)}
}

// Put adds a value, or reports why it could not.
func (q *Queue[T]) Put(value T) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	switch {
	case q.closed:
		return ErrClosed
	case len(q.items) >= q.limit:
		return ErrFull
	}
	q.items = append(q.items, value)
	select {
	case q.ready <- struct{}{}:
	default: // the reader has already been told
	}
	return nil
}

// Ready receives a value when there may be something to take.
func (q *Queue[T]) Ready() <-chan struct{} { return q.ready }

// TakeAll removes and returns everything waiting.
func (q *Queue[T]) TakeAll() []T {
	q.mu.Lock()
	defer q.mu.Unlock()
	items := q.items
	q.items = nil
	return items
}

// Close refuses further values and returns whatever was still waiting. Every
// value is therefore either refused by Put or seen by the reader, never lost.
func (q *Queue[T]) Close() []T {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	items := q.items
	q.items = nil
	return items
}
