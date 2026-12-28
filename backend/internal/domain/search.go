package domain

import "time"

// Identifiers are separate types so one can never be passed as another.
type (
	SearchID   string
	CallID     string
	SightingID string
	RedirectID string
	LandmarkID string
	// WitnessID stands for one person across calls. It is made from their phone
	// number and cannot be turned back into it.
	WitnessID string
)

// Subject is the missing person, described the way a neighbor would see them.
type Subject struct {
	Name       string
	Appearance string
	// Calming tells a stranger, in a sentence or two, what puts the person at
	// ease. The family writes it, and only someone who has found them hears it.
	Calming string
	// Translations describe the same person in other languages.
	Translations map[Language]Subject
}

// Observation is a place the person was known to be at a time.
type Observation struct {
	Point Point
	Place string
	At    time.Time
}

// Search is one search for one person.
type Search struct {
	ID          SearchID
	Subject     Subject
	LastTrusted Observation
	// Landmarks are the places callers can name. A report only counts once it is
	// tied to one of them, so the AI never has to invent a location.
	Landmarks []Landmark
	// Family is who to connect the finder with. It may be missing.
	Family    *Relative
	IsDrill   bool
	StartedAt time.Time
	// Profile is who the search is for. It is empty for a drill.
	Profile ProfileID
	// Wearing is what the family wrote about the clothes. Subject includes it.
	Wearing string
	// Found is true once two people have seen the person at the same place.
	Found bool
	// ClosedAt is zero while the search goes on.
	ClosedAt time.Time
}

// Relative is the family's contact.
type Relative struct {
	Name  string
	Phone PhoneNumber // not set for simulated families
}

// Landmark is a place everyone nearby knows.
type Landmark struct {
	ID    LandmarkID
	Name  string
	Point Point
	// Usual is true if the missing person often goes there.
	Usual bool
	// Translations are its names in other languages.
	Translations map[Language]string
}

// Searcher is a neighbor on a live call who agreed to go and look.
type Searcher struct {
	CallID   CallID
	Position Point
}

// Redirect sends one searcher to one place because of one sighting.
type Redirect struct {
	ID         RedirectID
	SearchID   SearchID
	SightingID SightingID
	CallID     CallID
	Place      string
	Point      Point
	News       News
	OrderedAt  time.Time
	ExpiresAt  time.Time
}

// News is what a redirect tells the caller about its place.
type News string

// Kinds of news.
const (
	NewsLook      News = "look"      // nobody has reported it, but the person often goes there
	NewsCheck     News = "check"     // one report says the person may be there
	NewsConfirmed News = "confirmed" // the person is there
	NewsThanks    News = "thanks"    // the caller was right to report it
	NewsCoach     News = "coach"     // the caller found the person: how to stay with them
	NewsFamily    News = "family"    // the caller will now be connected with the family
)

// weight decides which news goes first when a call can only hear one thing.
func (n News) weight() int {
	switch n {
	case NewsLook:
		return 0
	case NewsCheck:
		return 1
	case NewsConfirmed, NewsThanks, NewsCoach, NewsFamily:
	}
	return 2
}

// Outranks reports whether this news matters more than the other.
func (n News) Outranks(other News) bool { return n.weight() > other.weight() }

// Certain reports whether the news is known to be true.
func (n News) Certain() bool { return n.weight() == NewsConfirmed.weight() }

// Interrupts reports whether the agent should stop its own words to say this. It
// is only worth it if somebody would otherwise search in the wrong place.
func (n News) Interrupts() bool { return n == NewsConfirmed }

// Sends reports whether the caller is asked to go to the place.
func (n News) Sends() bool { return n == NewsLook || n == NewsCheck || n == NewsConfirmed }
