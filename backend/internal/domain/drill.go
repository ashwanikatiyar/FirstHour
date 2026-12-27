package domain

import "time"

// Cast says which people in a drill are simulated.
type Cast string

// Possible casts.
const (
	// CastEveryone is for watching: every call is simulated.
	CastEveryone Cast = "everyone"
	// CastHelpers is for calling in as a witness: simulated searchers react.
	CastHelpers Cast = "helpers"
	// CastNobody is for real phones only.
	CastNobody Cast = "nobody"
)

// Valid reports whether the cast is one of those above.
func (c Cast) Valid() bool {
	return c == CastEveryone || c == CastHelpers || c == CastNobody
}

// Drill is a practice search that people join with a code.
type Drill struct {
	SearchID SearchID
	Code     string
	Cast     Cast
	// OpenUntil is when callers can no longer join.
	OpenUntil time.Time
}

// Caller is what a map may show about the person on a call.
type Caller struct {
	Name      string // only simulated people have one
	Simulated bool
	Position  *Point // where they are, if known when the call starts
	Searching bool   // they are out looking from the start
	// Language is what they speak, if known when the call starts.
	Language Language
	// Neighbor is never shown. It is empty for people who are not on the list.
	Neighbor NeighborID
	// Witness is never shown. It is empty if nothing is known about the phone.
	Witness WitnessID
}
