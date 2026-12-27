package constants

// Event names. They are part of the live map contract, so they never change
// meaning once released.
const (
	EventSearchStarted       = "search.started"
	EventVoiceChanged        = "voice.changed"
	EventLineSpoken          = "line.spoken"
	EventCallStarted         = "call.started"
	EventCallEnded           = "call.ended"
	EventSearcherAvailable   = "searcher.available"
	EventSightingReported    = "sighting.reported"
	EventPlaceEmpty          = "place.empty"
	EventSightingNotFound    = "sighting.not_found"
	EventSightingScored      = "sighting.scored"
	EventRedirectOrdered     = "redirect.ordered"
	EventRedirectSpoken      = "redirect.spoken"
	EventRedirectUndelivered = "redirect.undelivered"
	EventFamilyJoined        = "family.joined"
	EventNeighborLeft        = "neighbor.left"
	EventSearchClosed        = "search.closed"
)

// EventVersion is the version of the public event format.
const EventVersion = 1

// EventQueueLimit is how many events one subscriber may fall behind before new
// ones are dropped. The limit protects memory; reaching it is logged as an error.
const EventQueueLimit = 1024
