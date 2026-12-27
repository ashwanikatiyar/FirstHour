// Package session runs live phone calls. Each call is owned by one goroutine
// that receives messages in a mailbox and is the only one to change its state.
package session

import (
	"context"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

// Speaker says words on one call. It returns once the words are handed over,
// not once they have been heard; the call reports that separately.
type Speaker interface {
	Say(ctx context.Context, utterance Utterance) error
}

// Utterance is something for the agent to say.
type Utterance struct {
	Text     string
	Language domain.Language
	// ReplaceCurrent stops whatever the agent is saying now.
	ReplaceCurrent bool
}

// Understander turns what a caller said into structured facts and a reply. It
// never decides what happens next: that is left to tested code.
type Understander interface {
	Understand(ctx context.Context, turn Turn) (Understanding, error)
}

// Turn is one thing a caller said.
type Turn struct {
	Search domain.Search
	CallID domain.CallID
	Text   string
	// Language is what to answer in.
	Language domain.Language
	// History is what was said before, oldest first. It lives only as long as
	// the call and is never stored or logged.
	History []Line
	// Redirect is the last instruction the caller heard, if any, so that "yes,
	// he's here" can be understood.
	Redirect *domain.Redirect
	HeardAt  time.Time
}

// Line is one thing said on a call.
type Line struct {
	ByAgent bool
	Text    string
}

// Understanding is what a turn meant.
type Understanding struct {
	Reply string
	// Translation is the reply in English, if it is in another language and a
	// translation exists. It is only shown, never said.
	Translation string
	Sighting    *Facts
	Offer       *Offer
	// NobodyThere is true if a searcher says the person is not where they were
	// sent.
	NobodyThere bool
	// StopCalling is true if the caller asks never to be called again.
	StopCalling bool
}

// Offer means the caller will go and look, and says where they are.
type Offer struct {
	Place string
	Point domain.Point
}

// Facts are the details of a sighting as the caller gave them.
type Facts struct {
	Place      string
	Point      domain.Point
	SeenAt     time.Time
	Direction  string
	Appearance domain.Match
	Certainty  domain.Certainty
}

// Phrasebook holds the agent's fixed wording in one language.
type Phrasebook interface {
	Opening(subject domain.Subject, drill bool) string
	// StillThere asks a silent caller if they are on the line.
	StillThere() string
	// Goodbye is said before the agent ends a call.
	Goodbye() string
	Redirect(subject domain.Subject, news domain.News, place string) string
	// SearchOver and Removed are goodbyes: because the family ended the search,
	// or because the caller asked not to be called again.
	SearchOver(subject domain.Subject) string
	Removed() string
	// Family announces that the caller will be connected with a relative.
	Family(subject domain.Subject, relative string) string
	DidNotCatch() string
}

// Phrasebooks finds the phrasebook of a language.
type Phrasebooks func(domain.Language) Phrasebook

// Timing holds the limits of a call.
type Timing struct {
	// UnderstandTimeout is how long the agent waits to understand a turn.
	UnderstandTimeout time.Duration
	// StuckAfter ends a wait for a signal that never came.
	StuckAfter time.Duration
	// MaxLength is when the agent says goodbye, however well it is going.
	MaxLength time.Duration
	// GoodbyeTime is how long the agent waits at the end for the caller to stop
	// talking, and then the most a goodbye may take. A call can therefore last
	// MaxLength plus twice this.
	GoodbyeTime time.Duration
	// AskAfter is how long a line may be silent before the agent asks if anyone
	// is there, and LeaveAfter is how long it then waits for an answer.
	AskAfter   time.Duration
	LeaveAfter time.Duration
	// RedirectAttempts is how often a redirect is said if the caller talks over it.
	RedirectAttempts int
	// HeardRatio is how much of a redirect must be said to count as heard when
	// the caller answers before it ends.
	HeardRatio float64
}
