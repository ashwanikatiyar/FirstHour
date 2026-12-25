package domain

import "time"

// Match says how a described appearance compares with the missing person's.
type Match int

// Possible appearance matches. The zero value means the caller did not say.
const (
	MatchUnknown Match = iota
	MatchYes
	MatchNo
)

// Certainty is how sure the caller sounded.
type Certainty int

// Possible levels of certainty. The zero value means the caller did not say.
const (
	CertaintyUnknown Certainty = iota
	CertaintySure
	CertaintyUnsure
)

// Verdict is what the search does with a sighting.
type Verdict string

// Possible verdicts, from least to most trusted.
const (
	VerdictRejected  Verdict = "rejected"  // cannot be true
	VerdictNotFound  Verdict = "not_found" // a searcher looked and nobody was there
	VerdictStored    Verdict = "stored"    // kept, but moves nobody
	VerdictCheck     Verdict = "check"     // one searcher goes to look
	VerdictConfirmed Verdict = "confirmed" // every searcher is told
)

// Sighting is one report from one caller, as structured facts.
type Sighting struct {
	ID         SightingID
	SearchID   SearchID
	CallID     CallID
	Place      string
	Point      Point
	SeenAt     time.Time
	Direction  string
	Appearance Match
	Certainty  Certainty
	ReportedAt time.Time
	Witness    WitnessID
}

// Source says who reported this. Without a known phone, each call counts as a
// different person.
func (s Sighting) Source() WitnessID {
	if s.Witness != "" {
		return s.Witness
	}
	return WitnessID(s.CallID)
}

// Assessment explains how far a sighting is trusted.
type Assessment struct {
	Score   int
	Verdict Verdict
	Reasons []Reason
}

// Reason is one signal that changed a score.
type Reason struct {
	Code   ReasonCode
	Points int
}

// ReasonCode names a signal.
type ReasonCode string

// Signals that explain a score.
const (
	ReasonReported           ReasonCode = "reported"
	ReasonAppearanceMatches  ReasonCode = "appearance_matches"
	ReasonAppearanceDiffers  ReasonCode = "appearance_differs"
	ReasonReachable          ReasonCode = "reachable_on_foot"
	ReasonUnreachable        ReasonCode = "not_reachable_on_foot"
	ReasonRecent             ReasonCode = "seen_recently"
	ReasonStale              ReasonCode = "seen_long_ago"
	ReasonDirectionKnown     ReasonCode = "direction_known"
	ReasonCorroborated       ReasonCode = "second_caller_agrees"
	ReasonCallerSure         ReasonCode = "caller_sure"
	ReasonCallerUnsure       ReasonCode = "caller_unsure"
	ReasonInFuture           ReasonCode = "time_in_future"
	ReasonInvalidPoint       ReasonCode = "invalid_place"
	ReasonNotFoundBefore     ReasonCode = "earlier_report_not_found"
	ReasonOlderThanLastKnown ReasonCode = "older_than_last_known"
)
