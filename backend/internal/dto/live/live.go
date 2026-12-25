// Package live defines what a map sends when it starts watching. What it
// receives is defined in package event.
package live

// Watch is the first and only message from a viewer. The token travels here and
// not in the address, because addresses end up in logs.
type Watch struct {
	Token string `json:"token"`
	// After is the last sequence number the viewer already has.
	After int64 `json:"after"`
}
