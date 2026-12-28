// Package event carries facts between the parts of a search. A live call never
// refers to another live call: it publishes what it heard and receives orders,
// so calls stay independent and the bus can later run across servers.
package event

import (
	"context"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

// Type names a kind of event.
type Type string

// Event types.
const (
	TypeSearchStarted       Type = constants.EventSearchStarted
	TypeVoiceChanged        Type = constants.EventVoiceChanged
	TypeLineSpoken          Type = constants.EventLineSpoken
	TypeCallStarted         Type = constants.EventCallStarted
	TypeCallEnded           Type = constants.EventCallEnded
	TypeSearcherAvailable   Type = constants.EventSearcherAvailable
	TypeSightingReported    Type = constants.EventSightingReported
	TypePlaceEmpty          Type = constants.EventPlaceEmpty
	TypeSightingNotFound    Type = constants.EventSightingNotFound
	TypeSightingScored      Type = constants.EventSightingScored
	TypeRedirectOrdered     Type = constants.EventRedirectOrdered
	TypeRedirectSpoken      Type = constants.EventRedirectSpoken
	TypeRedirectUndelivered Type = constants.EventRedirectUndelivered
	TypeFamilyJoined        Type = constants.EventFamilyJoined
	TypeNeighborLeft        Type = constants.EventNeighborLeft
	TypeSearchClosed        Type = constants.EventSearchClosed
)

// Payload is the content of an event. Each payload knows its own type, so an
// event can never be published under the wrong name.
type Payload interface{ EventType() Type }

// Event is one fact about one search. Sequence starts at 1 for each search and
// has no gaps, so a reader can tell when it missed something.
type Event struct {
	SearchID   domain.SearchID
	Sequence   int64
	OccurredAt time.Time
	Payload    Payload
}

// Publisher sends events.
type Publisher interface {
	Publish(ctx context.Context, searchID domain.SearchID, payload Payload) error
}

// Subscription delivers events in the order they were published.
type Subscription interface {
	// Events is closed when the subscription ends.
	Events() <-chan Event
	Close()
}

// Bus sends and delivers events.
type Bus interface {
	Publisher
	// Subscribe starts receiving the given types, or every type if none is
	// given. The name identifies the subscriber in logs.
	Subscribe(name string, types ...Type) Subscription
	// Resume continues the numbering of a search that another server began.
	Resume(searchID domain.SearchID, last int64)
}

// Speaker is who is talking on a call.
type Speaker string

// Possible speakers.
const (
	SpeakerNobody Speaker = "nobody"
	SpeakerCaller Speaker = "caller"
	SpeakerAgent  Speaker = "agent"
)

// IsPassing reports whether an event is only for people watching live. Such an
// event may hold what a caller said, so nothing may store or log it.
func IsPassing(t Type) bool { return t == TypeVoiceChanged || t == TypeLineSpoken }

// UndeliveredReason says why a searcher did not hear a redirect.
type UndeliveredReason string

// Reasons a redirect was not heard.
const (
	UndeliveredCallEnded   UndeliveredReason = "call_ended"
	UndeliveredExpired     UndeliveredReason = "expired"
	UndeliveredReplaced    UndeliveredReason = "replaced"
	UndeliveredInterrupted UndeliveredReason = "interrupted"
	UndeliveredFailed      UndeliveredReason = "failed"
)

// Payloads.
type (
	// SearchStarted means a search or drill began.
	SearchStarted struct {
		Search domain.Search
		Cast   domain.Cast // set for drills
		// Resumed is true if a server goes on with it after a restart.
		Resumed bool
	}

	// VoiceChanged says who is talking on a call. Drills only.
	VoiceChanged struct {
		CallID  domain.CallID
		Speaker Speaker
	}

	// LineSpoken is something said on a call. It exists only in drills, is shown
	// live to whoever started the drill, and is never stored: see IsPassing.
	LineSpoken struct {
		CallID  domain.CallID
		ByAgent bool
		Text    string
		// Language is what it was said in, and Translation is the same in English
		// if there is one.
		Language    domain.Language
		Translation string
	}

	// CallStarted means a call was answered.
	CallStarted struct {
		CallID domain.CallID
		Caller domain.Caller
	}

	// CallEnded means a call is over.
	CallEnded struct {
		CallID domain.CallID
		Caller domain.Caller
	}

	// SearcherAvailable means a caller will go and look.
	SearcherAvailable struct{ Searcher domain.Searcher }

	// SightingReported means a caller described seeing the person.
	SightingReported struct{ Sighting domain.Sighting }

	// SightingScored means the search decided how far to trust a sighting.
	SightingScored struct {
		Sighting   domain.Sighting
		Assessment domain.Assessment
	}

	// PlaceEmpty means a searcher went where they were sent and found nobody.
	PlaceEmpty struct {
		CallID   domain.CallID
		Redirect domain.Redirect
	}

	// SightingNotFound means a report no longer counts, because of that.
	SightingNotFound struct {
		Sighting domain.Sighting
		By       domain.CallID
	}

	// RedirectOrdered means a searcher should be told to go somewhere.
	RedirectOrdered struct{ Redirect domain.Redirect }

	// RedirectSpoken means a searcher heard a redirect to the end.
	RedirectSpoken struct {
		Redirect   domain.Redirect
		StartedAt  time.Time
		FinishedAt time.Time
	}

	// RedirectUndelivered means a searcher did not hear a redirect.
	RedirectUndelivered struct {
		Redirect domain.Redirect
		Reason   UndeliveredReason
	}

	// FamilyJoined means a relative is talking to the finder. The agent has left
	// that call, so nobody else hears it.
	FamilyJoined struct {
		CallID domain.CallID
		Name   string
	}

	// NeighborLeft means somebody asked not to be called any more.
	NeighborLeft struct{ Neighbor domain.NeighborID }

	// SearchClosed means the search is over.
	SearchClosed struct{}
)

// EventType names each payload.
func (SearchStarted) EventType() Type       { return TypeSearchStarted }
func (VoiceChanged) EventType() Type        { return TypeVoiceChanged }
func (LineSpoken) EventType() Type          { return TypeLineSpoken }
func (CallStarted) EventType() Type         { return TypeCallStarted }
func (CallEnded) EventType() Type           { return TypeCallEnded }
func (SearcherAvailable) EventType() Type   { return TypeSearcherAvailable }
func (SightingReported) EventType() Type    { return TypeSightingReported }
func (SightingScored) EventType() Type      { return TypeSightingScored }
func (PlaceEmpty) EventType() Type          { return TypePlaceEmpty }
func (SightingNotFound) EventType() Type    { return TypeSightingNotFound }
func (RedirectOrdered) EventType() Type     { return TypeRedirectOrdered }
func (RedirectSpoken) EventType() Type      { return TypeRedirectSpoken }
func (RedirectUndelivered) EventType() Type { return TypeRedirectUndelivered }
func (FamilyJoined) EventType() Type        { return TypeFamilyJoined }
func (NeighborLeft) EventType() Type        { return TypeNeighborLeft }
func (SearchClosed) EventType() Type        { return TypeSearchClosed }
