package constants

import "time"

// SessionMailboxLimit is how many messages may wait for one call. A call reads
// its mailbox constantly, so reaching this means something is badly wrong.
const SessionMailboxLimit = 256

// Limits of a live call.
const (
	ShortestCall          = time.Minute
	MostCallMinutes       = 100_000
	CallGoodbyeTime       = 15 * time.Second // see session.Timing
	CallAskAfter          = 60 * time.Second // of silence, before asking if anyone is there
	CallLeaveAfter        = 20 * time.Second // of silence after asking
	CallStuckAfter        = 30 * time.Second
	RedirectAttempts      = 2
	RedirectHeardRatio    = 0.8
	EventConsumerRedirect = "redirect service"
	EventConsumerSighting = "sighting service"
	EventConsumerRoster   = "roster service"
	EventConsumerCalls    = "live calls"
	EventConsumerJournal  = "journal"
)

// Limits used to score a sighting. See domain.ScoringRules.
const (
	SightingRecentWithin          = 10 * time.Minute
	SightingStaleAfter            = 45 * time.Minute
	SightingPlaceTolerance        = 150.0 // meters
	SightingCorroborationDistance = 250.0 // meters
	SightingCorroborationWindow   = 15 * time.Minute
	SightingClockTolerance        = time.Minute
)

// Limits on placing calls.
const (
	// OutreachPause keeps to the one call per second that Twilio allows a new
	// account.
	OutreachPause = 1100 * time.Millisecond

	// DrillOpenFor is how long people who call in join the same drill.
	DrillOpenFor = 15 * time.Minute
)
