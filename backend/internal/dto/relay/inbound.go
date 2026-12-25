// Package relay defines the messages exchanged with Twilio Conversation Relay.
package relay

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
)

// ErrUnknownType means Twilio sent a kind of message this service does not use.
var ErrUnknownType = errors.New("unknown relay message type")

type (
	// Setup is the first message of every connection.
	Setup struct {
		SessionID        string            `json:"sessionId"`
		AccountSID       string            `json:"accountSid"`
		CallSID          string            `json:"callSid"`
		Direction        string            `json:"direction"`
		ConnectionType   string            `json:"connectionType"`
		CustomParameters map[string]string `json:"customParameters"`
	}

	// Prompt is what the caller said. Last is false while they are still talking.
	Prompt struct {
		VoicePrompt string `json:"voicePrompt"`
		Lang        string `json:"lang"`
		Last        bool   `json:"last"`
	}

	// Interrupt means the caller talked over the agent.
	Interrupt struct {
		UtteranceUntilInterrupt string `json:"utteranceUntilInterrupt"`
	}

	// Info reports who is speaking and which words have been played.
	Info struct {
		Name  string          `json:"name"`
		Value json.RawMessage `json:"value"`
	}

	// DTMF is a key the caller pressed.
	DTMF struct {
		Digit string `json:"digit"`
	}

	// Error describes a message Twilio could not use.
	Error struct {
		Description string `json:"description"`
	}
)

// Text returns the value of an info message that carries plain text, or an
// empty string if it carries anything else.
func (i Info) Text() string {
	var text string
	if json.Unmarshal(i.Value, &text) != nil {
		return ""
	}
	return text
}

// Decode reads one message. It returns a value of one of the types above.
func Decode(data []byte) (any, error) {
	var header struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return nil, fmt.Errorf("decode relay message: %w", err)
	}
	switch header.Type {
	case constants.RelayTypeSetup:
		return decode[Setup](data)
	case constants.RelayTypePrompt:
		return decode[Prompt](data)
	case constants.RelayTypeInterrupt:
		return decode[Interrupt](data)
	case constants.RelayTypeInfo:
		return decode[Info](data)
	case constants.RelayTypeDTMF:
		return decode[DTMF](data)
	case constants.RelayTypeError:
		return decode[Error](data)
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownType, header.Type)
	}
}

func decode[T any](data []byte) (any, error) {
	var message T
	if err := json.Unmarshal(data, &message); err != nil {
		return nil, fmt.Errorf("decode relay message: %w", err)
	}
	return message, nil
}
