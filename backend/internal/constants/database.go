package constants

import "time"

// Limits on using the database.
const (
	DatabaseMaxConnections = 5 // the free plan allows few, and one server needs few
	DatabaseIdleTime       = time.Minute
	JournalTimeout         = 10 * time.Second
	JournalCleanEvery      = 6 * time.Hour
	JournalKeepDrills      = 24 * time.Hour
	JournalKeepSearches    = 30 * 24 * time.Hour
)
