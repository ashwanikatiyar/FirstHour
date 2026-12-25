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
	IsDrill   bool
	StartedAt time.Time
}

// Landmark is a place everyone nearby knows.
type Landmark struct {
	ID    LandmarkID
	Name  string
	Point Point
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
	// Confirmed is true when the person is known to be there, and false when
	// the searcher is being asked to check.
	Confirmed bool
	// Thanks is true when this only tells a witness that they were right.
	Thanks    bool
	OrderedAt time.Time
	ExpiresAt time.Time
}
