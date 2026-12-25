package response

import "time"

// Drill is a practice search that was just started.
type Drill struct {
	SearchID string `json:"search_id"`
	// Code is what callers enter on their phone.
	Code string `json:"code"`
	Cast string `json:"cast"`
	// ViewToken allows watching this drill, and nothing else.
	ViewToken string    `json:"view_token"`
	OpenUntil time.Time `json:"open_until"`
}

// Phone says whether callers can reach the agent now.
type Phone struct {
	// Number is empty when no phone account is set up.
	Number string `json:"number"`
	// Open is false when calls are switched off or no minutes are left.
	Open bool `json:"open"`
}
