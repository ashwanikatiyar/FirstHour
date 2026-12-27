package constants

// Prefixes that make an identifier readable on its own in a log line.
const (
	IDPrefixRequest  = "req"
	IDPrefixSearch   = "srch"
	IDPrefixCall     = "call"
	IDPrefixSighting = "sight"
	IDPrefixRedirect = "rdir"
	IDPrefixNeighbor = "nbor"
)

// Log field names.
const (
	LogKeyRequestID  = "request_id"
	LogKeySearchID   = "search_id"
	LogKeyCallID     = "call_id"
	LogKeyProviderID = "provider_id"
	LogKeyEvent      = "event"
	LogKeyConsumer   = "consumer"
	LogKeyError      = "error"
	LogKeyMethod     = "method"
	LogKeyPath       = "path"
	LogKeyStatus     = "status"
	LogKeyDuration   = "duration_ms"
	LogKeyPanic      = "panic"
	LogKeyStack      = "stack"
)
