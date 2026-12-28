// Package event defines search events as they are stored and as the live map
// receives them. No field may hold a phone number. What a caller said appears
// only in Line, which is sent live during a drill and never stored.
package event

import "time"

// Envelope surrounds every event. Sent live, the sequence of one search has no
// gaps, so a viewer can tell when it missed something.
type Envelope struct {
	Version    int       `json:"version"`
	Sequence   int64     `json:"sequence"`
	Type       string    `json:"type"`
	SearchID   string    `json:"search_id"`
	OccurredAt time.Time `json:"occurred_at"`
	Payload    any       `json:"payload"`
}

type (
	// Point is a place on the map.
	Point struct {
		Latitude  float64 `json:"lat"`
		Longitude float64 `json:"lng"`
	}

	// SearchStarted describes a new search.
	SearchStarted struct {
		Name       string     `json:"name"`
		Appearance string     `json:"appearance"`
		IsDrill    bool       `json:"is_drill"`
		LastSeen   Place      `json:"last_seen"`
		LastSeenAt time.Time  `json:"last_seen_at"`
		Landmarks  []Landmark `json:"landmarks"`
		// Found and Resumed are set only if a server goes on after a restart.
		Found   bool `json:"found,omitempty"`
		Resumed bool `json:"resumed,omitempty"`
	}

	// Place is a named point.
	Place struct {
		Name  string `json:"name"`
		Point Point  `json:"point"`
	}

	// Landmark is a place callers can name.
	Landmark struct {
		ID string `json:"id"`
		Place
	}

	// CallStarted introduces a call. Only simulated people have a name.
	CallStarted struct {
		CallID    string `json:"call_id"`
		Name      string `json:"name,omitempty"`
		Simulated bool   `json:"simulated"`
		Position  *Point `json:"position,omitempty"`
	}

	// Voice says who is talking on a call: caller, agent or nobody.
	Voice struct {
		CallID  string `json:"call_id"`
		Speaker string `json:"speaker"`
	}

	// Line is something said on a call. It is shown live and never stored.
	Line struct {
		CallID  string `json:"call_id"`
		ByAgent bool   `json:"by_agent"`
		Text    string `json:"text"`
		// Language is left out for English.
		Language    string `json:"language,omitempty"`
		Translation string `json:"translation,omitempty"`
	}

	// Call is about one call.
	Call struct {
		CallID string `json:"call_id"`
	}

	// Searcher is somebody who is out looking.
	Searcher struct {
		CallID   string `json:"call_id"`
		Position Point  `json:"position"`
	}

	// Sighting is one report. Score and the rest are set once it was judged.
	Sighting struct {
		ID         string    `json:"id"`
		CallID     string    `json:"call_id"`
		Place      Place     `json:"place"`
		SeenAt     time.Time `json:"seen_at"`
		Direction  string    `json:"direction,omitempty"`
		Assessment *Score    `json:"assessment,omitempty"`
	}

	// Family says that a relative has joined a call.
	Family struct {
		CallID string `json:"call_id"`
		Name   string `json:"name"`
	}

	// PlaceEmpty says that a searcher found nobody.
	PlaceEmpty struct {
		CallID string `json:"call_id"`
		Place  Place  `json:"place"`
		// News is why they were there: look, or check if somebody had reported it.
		News string `json:"news"`
	}

	// NotFound withdraws a sighting. By is the call of the searcher who looked.
	NotFound struct {
		ID     string `json:"id"`
		CallID string `json:"call_id"`
		By     string `json:"by"`
		Place  Place  `json:"place"`
	}

	// Score explains how far a sighting is trusted.
	Score struct {
		Score   int      `json:"score"`
		Verdict string   `json:"verdict"`
		Reasons []Reason `json:"reasons"`
	}

	// Reason is one signal behind a score.
	Reason struct {
		Code   string `json:"code"`
		Points int    `json:"points"`
	}

	// Redirect is an order to a searcher.
	Redirect struct {
		ID         string `json:"id"`
		SightingID string `json:"sighting_id"`
		CallID     string `json:"call_id"`
		Place      Place  `json:"place"`
		// News is look, check, confirmed, thanks, coach or family.
		News string `json:"news"`
		// WaitedMS is how long the redirect waited before it was spoken.
		WaitedMS int64 `json:"waited_ms,omitempty"`
		// Reason says why the searcher did not hear it.
		Reason string `json:"reason,omitempty"`
	}

	// Empty is for events that need no detail.
	Empty struct{}
)
