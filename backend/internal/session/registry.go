package session

import (
	"context"
	"errors"
	"sync"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

// ErrAlreadyLive means a second line tried to take over a live call.
var ErrAlreadyLive = errors.New("this call is already live")

// Registry knows the live calls on this server and passes redirects to them.
type Registry struct {
	events event.Publisher

	mu       sync.RWMutex
	sessions map[domain.CallID]*Session
}

// NewRegistry returns an empty registry.
func NewRegistry(events event.Publisher) *Registry {
	return &Registry{events: events, sessions: make(map[domain.CallID]*Session)}
}

// Run keeps the session findable for as long as its call lasts.
func (r *Registry) Run(ctx context.Context, session *Session) error {
	if !r.add(session) {
		return ErrAlreadyLive
	}
	defer func() {
		r.mu.Lock()
		delete(r.sessions, session.CallID())
		r.mu.Unlock()
	}()
	return session.Run(ctx)
}

func (r *Registry) add(session *Session) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sessions[session.CallID()] != nil {
		return false
	}
	r.sessions[session.CallID()] = session
	return true
}

// Handle passes on what the calls of a search must hear about.
func (r *Registry) Handle(ctx context.Context, e event.Event) error {
	switch payload := e.Payload.(type) {
	case event.RedirectOrdered:
		return r.deliver(ctx, e.SearchID, payload)
	case event.SearchClosed:
		r.end(e.SearchID)
	}
	return nil
}

// end tells every caller of a search that it is over.
func (r *Registry) end(id domain.SearchID) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, session := range r.sessions {
		if session.SearchID() == id {
			_ = session.End() // fails only if the call is over already
		}
	}
}

// deliver gives a redirect to the call it is meant for. If that call is over, it
// says so, and the search can send someone else.
func (r *Registry) deliver(ctx context.Context, searchID domain.SearchID, ordered event.RedirectOrdered) error {
	r.mu.RLock()
	session := r.sessions[ordered.Redirect.CallID]
	r.mu.RUnlock()

	if session != nil && session.Deliver(ordered.Redirect) == nil {
		return nil
	}
	return r.events.Publish(ctx, searchID, event.RedirectUndelivered{
		Redirect: ordered.Redirect, Reason: event.UndeliveredCallEnded,
	})
}
