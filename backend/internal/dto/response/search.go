package response

// Search is a real search that was just started, or was already running.
type Search struct {
	SearchID  string `json:"search_id"`
	ViewToken string `json:"view_token"`
}
