package request

type (
	// StartSearch begins a real search. Nothing in it may be logged.
	StartSearch struct {
		// Person is the ID the family registered.
		Person     string `json:"person"`
		Passphrase string `json:"passphrase"`
		// LastSeen is the ID of a place.
		LastSeen   string `json:"last_seen"`
		MinutesAgo int    `json:"minutes_ago"`
		// Wearing describes today's clothes, such as "a blue cardigan".
		Wearing string `json:"wearing"`
	}

	// CloseSearch ends one. Token is the one its page was opened with.
	CloseSearch struct {
		Token string `json:"token"`
	}
)
