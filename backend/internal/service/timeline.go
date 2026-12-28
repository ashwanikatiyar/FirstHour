package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

// Timeline remembers what happened in each open search, so somebody who starts
// watching late, or loses the connection, still sees all of it. Viewers read at
// their own pace: a slow one delays nobody and needs no queue.
type Timeline struct {
	mu      sync.Mutex
	stories map[domain.SearchID]*story
	started chan struct{} // closed and replaced whenever a search begins
}

type story struct {
	events []event.Event
	more   chan struct{} // closed and replaced whenever an event arrives
	over   bool          // no more events will come
	cut    bool          // the server stops, but the search goes on elsewhere
	drill  bool
}

// NewTimeline returns an empty timeline.
func NewTimeline() *Timeline {
	return &Timeline{stories: make(map[domain.SearchID]*story), started: make(chan struct{})}
}

// Handle adds an event. A search is forgotten once it is closed; viewers who are
// reading it keep what they were given.
func (t *Timeline) Handle(_ context.Context, e event.Event) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	current := t.stories[e.SearchID]
	if current == nil {
		started, first := e.Payload.(event.SearchStarted)
		if !first {
			return nil // a late event of a search that is closed
		}
		current = &story{more: make(chan struct{}), drill: started.Search.IsDrill}
		t.stories[e.SearchID] = current
		close(t.started)
		t.started = make(chan struct{})
	}
	current.events = append(current.events, e)
	current.over = e.Payload.EventType() == event.TypeSearchClosed
	close(current.more)
	current.more = make(chan struct{})
	if current.over {
		delete(t.stories, e.SearchID)
	}
	return nil
}

// ErrInterrupted means the server stops while a search goes on, so the viewer
// should connect again.
var ErrInterrupted = errors.New("the server is stopping")

// Close lets go of every viewer. A drill ends with the server.
func (t *Timeline) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, current := range t.stories {
		current.over, current.cut = true, !current.drill
		close(current.more)
		current.more = make(chan struct{})
		delete(t.stories, id)
	}
}

// Follow passes each event after the given sequence number to show, and waits
// for new ones. It returns nil when the search closes, false if there is no such
// search, ErrInterrupted if the server stops, and otherwise the error of show or
// ctx.
func (t *Timeline) Follow(ctx context.Context, id domain.SearchID, after int64, show func(event.Event) error) (found bool, err error) {
	current := t.find(ctx, id)
	if current == nil {
		return false, nil
	}
	for next := 0; ; {
		t.mu.Lock()
		events, more, over, cut := current.events[next:], current.more, current.over, current.cut
		t.mu.Unlock()
		for _, e := range events {
			next++
			if e.Sequence <= after {
				continue
			}
			if err := show(e); err != nil {
				return true, err
			}
		}
		if cut {
			return true, ErrInterrupted
		}
		if over {
			return true, nil
		}
		if len(events) > 0 {
			continue
		}
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case <-more:
		}
	}
}

// find returns the story of a search. Events travel separately from the answer
// that a search was started, so a quick viewer may have to wait a moment.
func (t *Timeline) find(ctx context.Context, id domain.SearchID) *story {
	giveUp := time.NewTimer(constants.WatchFindTimeout)
	defer giveUp.Stop()
	for {
		t.mu.Lock()
		current, started := t.stories[id], t.started
		t.mu.Unlock()
		if current != nil {
			return current
		}
		select {
		case <-ctx.Done():
			return nil
		case <-giveUp.C:
			return nil
		case <-started:
		}
	}
}
