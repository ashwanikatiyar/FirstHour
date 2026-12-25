package domain

import "time"

// Usage is the minutes set aside for, or used by, one call.
type Usage struct {
	CallID  CallID
	Day     time.Time
	Minutes int
}

// UsageLimits caps the minutes of all calls together.
type UsageLimits struct {
	Daily int
	Total int
}

// Allow reports whether a call fits, given what other calls have used.
func (l UsageLimits) Allow(usedToday, usedEver, minutes int) bool {
	return usedToday+minutes <= l.Daily && usedEver+minutes <= l.Total
}

// BilledMinutes rounds up, the way phone companies bill.
func BilledMinutes(d time.Duration) int {
	return int((max(d, 0) + time.Minute - 1) / time.Minute)
}

// DayOf returns the UTC day of a moment, so the daily limit resets at one fixed
// time wherever the server runs.
func DayOf(t time.Time) time.Time { return t.UTC().Truncate(24 * time.Hour) }
