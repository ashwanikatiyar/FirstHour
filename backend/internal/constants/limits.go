package constants

import "time"

// SessionMailboxLimit is how many messages may wait for one call. A call reads
// its mailbox constantly, so reaching this means something is badly wrong.
const SessionMailboxLimit = 256

// Limits of a live call.
const (
	ShortestCall           = time.Minute
	MostCallMinutes        = 100_000
	CallGoodbyeTime        = 15 * time.Second // see session.Timing
	CallAskAfter           = 60 * time.Second // of silence, before asking if anyone is there
	CallLeaveAfter         = 20 * time.Second // of silence after asking
	CallStuckAfter         = 30 * time.Second
	RedirectAttempts       = 2
	LanguageSwitchWords    = 3 // needed before the agent changes its language
	RedirectHeardRatio     = 0.8
	EventConsumerRedirect  = "redirect service"
	EventConsumerSighting  = "sighting service"
	EventConsumerRoster    = "roster service"
	EventConsumerCalls     = "live calls"
	EventConsumerFamily    = "family service"
	EventConsumerNeighbors = "list of neighbors"
	EventConsumerJournal   = "journal"
	EventConsumerStage     = "simulated people"
	EventConsumerTimeline  = "timeline"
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

// FamilyShortestTalk is how much of a call must be left to connect the family.
const FamilyShortestTalk = time.Minute

// UsualPlaceWithin is how far, in meters, a searcher is asked to walk to a place
// where nobody has reported the person.
const UsualPlaceWithin = 1000.0

// Limits on watching a search.
const (
	ViewTokenLifetime = DrillKeepFor
	WatchStartTimeout = 10 * time.Second // for the first message
	WatchFindTimeout  = 2 * time.Second  // for a search that has only just begun
	WatchWriteTimeout = 10 * time.Second
	WatchPingEvery    = 25 * time.Second // keeps proxies from closing a quiet socket
	WatchMaxBytes     = 4 << 10

	// Codes a live socket closes with. After WatchInterrupted a viewer should
	// connect again.
	WatchEnded       = 4000
	WatchRefused     = 4001
	WatchInterrupted = 4002
)

// Limits on placing calls.
const (
	// OutreachPause keeps to the one call per second that Twilio allows a new
	// account.
	OutreachPause = 1100 * time.Millisecond

	// BudgetCheckEvery is how old the answer to "is the line open" may be.
	BudgetCheckEvery = 30 * time.Second

	DrillOpenFor     = 15 * time.Minute // for callers to join
	DrillKeepFor     = 30 * time.Minute // longer than the last call to join can take
	DrillCleanEvery  = time.Minute
	DrillHelpersStay = 20 * time.Second // after the last real caller has left
	DrillMost        = 100
	DrillFirstCode   = 1000
	DrillCodes       = 8000
)

// Limits of a search for a real person.
const (
	SearchOldest     = 24 * time.Hour   // since the person was last seen
	SearchLongest    = 12 * time.Hour   // before it closes by itself
	SearchKeepClosed = 10 * time.Minute // longer than its last calls can take
	SearchCleanEvery = time.Minute
	// SearchRecallAfter is longer than a hosting company keeps the last server
	// running next to the new one.
	SearchRecallAfter    = 2 * time.Minute
	SearchRestoreTimeout = 15 * time.Second
	// SearchSequenceGap leaves numbers free for what the last server still writes.
	SearchSequenceGap = 1000
	WearingLongest    = 80 // characters, because every neighbor hears them
)

// Codes that callers enter on their phone. Drills and sign-ups use different
// ranges, so a code can only ever mean one thing.
const (
	PhoneCodeFormat = "%04d"
	PhoneCodeLength = 4
	PhoneCodeTries  = 3 // times a caller may enter one
	// LeaveCode takes a neighbor off the list. It is part of the consent text.
	LeaveCode = "0000"

	SignUpFirstCode = 9000
	SignUpCodes     = 1000
	SignUpMost      = 300 // waiting at the same time
	SignUpOpenFor   = 15 * time.Minute
)
