package response

import "time"

type (
	// Community is what somebody sees before they join.
	Community struct {
		Name      string   `json:"name"`
		Places    []Place  `json:"places"`
		Languages []string `json:"languages"`
		Consent   Consent  `json:"consent"`
	}

	// Place is somewhere to choose from.
	Place struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	// Consent is what a neighbor agrees to.
	Consent struct {
		Version string `json:"version"`
		Text    string `json:"text"`
	}

	// SignUp is finished by calling Number from the phone that may be called, and
	// entering Code.
	SignUp struct {
		Code      string    `json:"code"`
		Number    string    `json:"number"`
		OpenUntil time.Time `json:"open_until"`
	}
)
