package constants

import "time"

// SessionMailboxLimit is how many messages may wait for one call. A call reads
// its mailbox constantly, so reaching this means something is badly wrong.
const SessionMailboxLimit = 256

// Limits of a live call.
const (
	CallStuckAfter        = 30 * time.Second
	RedirectAttempts      = 2
	RedirectHeardRatio    = 0.8
	EventConsumerRedirect = "redirect service"
	EventConsumerSighting = "sighting service"
	EventConsumerRoster   = "roster service"
	EventConsumerCalls    = "live calls"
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
