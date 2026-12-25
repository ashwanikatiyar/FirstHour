package relay

import "github.com/ashwanikatiyar/FirstHour/backend/internal/constants"

// Text asks Twilio to say something.
type Text struct {
	Type          string `json:"type"`
	Token         string `json:"token"`
	Last          bool   `json:"last"`
	Interruptible bool   `json:"interruptible"`
	Preemptible   bool   `json:"preemptible"`
}

// NewText returns a complete utterance. Every utterance can be replaced by a
// later one, because Twilio decides that from the earlier message; the service
// itself decides when replacing is right.
func NewText(text string) Text {
	return Text{Type: constants.RelayTypeText, Token: text, Last: true, Interruptible: true, Preemptible: true}
}

// End asks Twilio to end the agent's part of the call.
type End struct {
	Type        string `json:"type"`
	HandoffData string `json:"handoffData,omitempty"`
}

// NewEnd returns the message that ends the agent's part of a call.
func NewEnd() End { return End{Type: constants.RelayTypeEnd} }
