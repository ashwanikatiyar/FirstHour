package domain

import "time"

// Points added or removed by each signal. They are chosen so that one caller,
// however convincing, can never confirm a sighting alone: see Assess.
const (
	pointsReported          = 20
	pointsAppearanceMatches = 25
	pointsAppearanceDiffers = -30
	pointsReachable         = 15
	pointsRecent            = 15
	pointsStale             = -10
	pointsDirectionKnown    = 5
	pointsCorroborated      = 25
	pointsCallerSure        = 10
	pointsCallerUnsure      = -15
	// Enough that a caller who was wrong before cannot send anyone alone.
	pointsNotFoundBefore = -45

	minScore = 0
	maxScore = 100
)

// ScoringRules are the thresholds that decide how far a sighting is trusted.
type ScoringRules struct {
	CheckAt               int           // lowest score that sends one searcher
	ConfirmAt             int           // lowest score that can confirm
	RecentWithin          time.Duration // a sighting this fresh gains trust
	StaleAfter            time.Duration // a sighting this old loses trust
	MaxWalkingSpeed       float64       // meters per second
	PlaceTolerance        float64       // meters of error allowed in a described place
	CorroborationDistance float64       // meters within which two reports agree
	CorroborationWindow   time.Duration // time within which two reports agree
	ClockTolerance        time.Duration // how far in the future a time may seem
}

// Assess scores a sighting with plain arithmetic, so anyone can see why it was
// trusted. Earlier holds the other sightings of the same search that may still
// be true, and notFound counts this caller's reports where a searcher looked and
// found nobody.
//
// Two rules sit above the arithmetic. A sighting that cannot be true is always
// rejected, and a sighting is confirmed only if a second caller agrees.
func (r ScoringRules) Assess(s Sighting, last Observation, earlier []Sighting, notFound int, now time.Time) Assessment {
	if s.Point.Validate() != nil {
		return rejected(ReasonInvalidPoint)
	}
	if s.SeenAt.After(now.Add(r.ClockTolerance)) {
		return rejected(ReasonInFuture)
	}
	if s.SeenAt.Before(last.At) {
		return Assessment{Verdict: VerdictStored, Reasons: []Reason{{Code: ReasonOlderThanLastKnown}}}
	}
	if !r.reachable(last, s) {
		return rejected(ReasonUnreachable)
	}

	tally := &tally{}
	tally.add(ReasonReported, pointsReported)
	tally.add(ReasonReachable, pointsReachable)
	switch s.Appearance {
	case MatchYes:
		tally.add(ReasonAppearanceMatches, pointsAppearanceMatches)
	case MatchNo:
		tally.add(ReasonAppearanceDiffers, pointsAppearanceDiffers)
	case MatchUnknown:
	}
	switch age := now.Sub(s.SeenAt); {
	case age <= r.RecentWithin:
		tally.add(ReasonRecent, pointsRecent)
	case age >= r.StaleAfter:
		tally.add(ReasonStale, pointsStale)
	}
	if s.Direction != "" {
		tally.add(ReasonDirectionKnown, pointsDirectionKnown)
	}
	switch s.Certainty {
	case CertaintySure:
		tally.add(ReasonCallerSure, pointsCallerSure)
	case CertaintyUnsure:
		tally.add(ReasonCallerUnsure, pointsCallerUnsure)
	case CertaintyUnknown:
	}
	if notFound > 0 {
		tally.add(ReasonNotFoundBefore, pointsNotFoundBefore)
	}
	corroborated := r.corroborated(s, earlier)
	if corroborated {
		tally.add(ReasonCorroborated, pointsCorroborated)
	}

	score := min(max(tally.score, minScore), maxScore)
	return Assessment{Score: score, Verdict: r.verdict(score, corroborated), Reasons: tally.reasons}
}

func (r ScoringRules) verdict(score int, corroborated bool) Verdict {
	switch {
	case corroborated && score >= r.ConfirmAt:
		return VerdictConfirmed
	case score >= r.CheckAt:
		return VerdictCheck
	default:
		return VerdictStored
	}
}

// reachable reports whether the person could have walked there in time.
func (r ScoringRules) reachable(last Observation, s Sighting) bool {
	walked := s.SeenAt.Sub(last.At).Seconds() * r.MaxWalkingSpeed
	return last.Point.DistanceTo(s.Point) <= walked+r.PlaceTolerance
}

// corroborated reports whether a different person described the same place at
// about the same time. Somebody who repeats their own report does not count, not
// even if they hang up and call again.
func (r ScoringRules) corroborated(s Sighting, earlier []Sighting) bool {
	for _, other := range earlier {
		if other.Source() != s.Source() && r.agree(s, other) && other.Appearance != MatchNo {
			return true
		}
	}
	return false
}

// Repeats returns the earlier report that this person is only adding to, as
// people do when they answer a question about it.
func (r ScoringRules) Repeats(s Sighting, earlier []Sighting) (Sighting, bool) {
	for _, other := range earlier {
		if other.Source() == s.Source() && r.agree(s, other) {
			return other, true
		}
	}
	return Sighting{}, false
}

// agree reports whether two sightings are about the same place and time.
func (r ScoringRules) agree(a, b Sighting) bool {
	return a.SeenAt.Sub(b.SeenAt).Abs() <= r.CorroborationWindow && a.Point.DistanceTo(b.Point) <= r.CorroborationDistance
}

func rejected(code ReasonCode) Assessment {
	return Assessment{Verdict: VerdictRejected, Reasons: []Reason{{Code: code}}}
}

type tally struct {
	score   int
	reasons []Reason
}

func (t *tally) add(code ReasonCode, points int) {
	t.score += points
	t.reasons = append(t.reasons, Reason{Code: code, Points: points})
}
