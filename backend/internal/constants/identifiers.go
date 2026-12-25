package constants

// Prefixes that make an identifier readable on its own in a log line.
const (
	IDPrefixRequest = "req"
)

// Log field names.
const (
	LogKeyRequestID = "request_id"
	LogKeyError     = "error"
	LogKeyMethod    = "method"
	LogKeyPath      = "path"
	LogKeyStatus    = "status"
	LogKeyDuration  = "duration_ms"
	LogKeyPanic     = "panic"
	LogKeyStack     = "stack"
)
