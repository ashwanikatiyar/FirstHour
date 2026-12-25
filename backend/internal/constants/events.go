package constants

// Event names. They are part of the live map contract, so they never change
// meaning once released.
const (
	EventSearchStarted       = "search.started"
	EventCallStarted         = "call.started"
	EventCallEnded           = "call.ended"
	EventSearcherAvailable   = "searcher.available"
	EventSightingReported    = "sighting.reported"
	EventSightingScored      = "sighting.scored"
	EventRedirectOrdered     = "redirect.ordered"
	EventRedirectSpoken      = "redirect.spoken"
	EventRedirectUndelivered = "redirect.undelivered"
	EventSearchClosed        = "search.closed"
)

// EventQueueLimit is how many events one subscriber may fall behind before new
// ones are dropped. The limit protects memory; reaching it is logged as an error.
const EventQueueLimit = 1024
