package relay

import "github.com/ashwanikatiyar/FirstHour/backend/internal/constants"

// Text asks Twilio to say something.
type Text struct {
	Type          string `json:"type"`
	Token         string `json:"token"`
	Last          bool   `json:"last"`
	Interruptible bool   `json:"interruptible"`
	Preemptible   bool   `json:"preemptible"`
	// Lang is left out if the text is in the language the call began in.
	Lang string `json:"lang,omitempty"`
}

// NewText returns a complete utterance. Every utterance can be replaced by a
// later one, because Twilio decides that from the earlier message; the service
// itself decides when replacing is right.
func NewText(text, lang string) Text {
	return Text{Type: constants.RelayTypeText, Token: text, Last: true, Interruptible: true, Preemptible: true, Lang: lang}
}

// End asks Twilio to end the agent's part of the call.
type End struct {
	Type        string `json:"type"`
	HandoffData string `json:"handoffData,omitempty"`
}

// NewEnd returns the message that ends the agent's part of a call. Handoff says
// what should happen next, or is empty.
func NewEnd(handoff string) End { return End{Type: constants.RelayTypeEnd, HandoffData: handoff} }
