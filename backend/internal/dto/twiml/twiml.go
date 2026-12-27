// Package twiml defines the instructions sent to Twilio about a call.
package twiml

import (
	"encoding/xml"
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
)

type (
	// Response is a list of instructions.
	Response struct {
		XMLName  xml.Name `xml:"Response"`
		Say      string   `xml:"Say,omitempty"`
		Gather   *Gather  `xml:"Gather,omitempty"`
		Redirect string   `xml:"Redirect,omitempty"`
		Connect  *Connect `xml:"Connect,omitempty"`
		Hangup   *Hangup  `xml:"Hangup,omitempty"`
	}

	// Gather asks for keys. Action is called with them as Digits.
	Gather struct {
		Action    string `xml:"action,attr"`
		Input     string `xml:"input,attr"`
		NumDigits int    `xml:"numDigits,attr"`
		Timeout   int    `xml:"timeout,attr"`
		Say       string `xml:"Say"`
	}

	// Connect joins the call to the agent. Action is called when the agent leaves.
	Connect struct {
		Action string `xml:"action,attr"`
		Relay  Relay  `xml:"ConversationRelay"`
	}

	// Relay describes how the agent listens and speaks.
	Relay struct {
		URL                  string      `xml:"url,attr"`
		SpeakLanguage        string      `xml:"ttsLanguage,attr"`
		ListenLanguage       string      `xml:"transcriptionLanguage,attr"`
		ListenProvider       string      `xml:"transcriptionProvider,attr"`
		Interruptible        string      `xml:"interruptible,attr"`
		InterruptSensitivity string      `xml:"interruptSensitivity,attr"`
		IgnoreBackchannel    bool        `xml:"ignoreBackchannel,attr"`
		ReportInput          string      `xml:"reportInputDuringAgentSpeech,attr"`
		TurnDetection        bool        `xml:"turnDetection,attr"`
		PartialPrompts       bool        `xml:"partialPrompts,attr"`
		Preemptible          bool        `xml:"preemptible,attr"`
		Events               string      `xml:"events,attr"`
		Parameters           []Parameter `xml:"Parameter"`
	}

	// Parameter is passed to the relay socket.
	Parameter struct {
		Name  string `xml:"name,attr"`
		Value string `xml:"value,attr"`
	}

	// Hangup ends the call.
	Hangup struct{}
)

// Agent is what stays the same whenever a call is connected to the agent.
type Agent struct {
	RelayURL string
	EndedURL string
	// Listen is the language to expect, or "multi" to detect it.
	Listen string
}

// Connect connects a call to the agent. CallID comes back on the socket.
func (a Agent) Connect(callID string) Response {
	return Response{Connect: &Connect{
		Action: a.EndedURL,
		Relay: Relay{
			URL:            a.RelayURL,
			SpeakLanguage:  constants.RelayEnglish,
			ListenLanguage: a.Listen,
			ListenProvider: constants.RelayListener,
			// Callers may interrupt, but "uh-huh" or a cough should not.
			Interruptible:        constants.RelayInputAny,
			InterruptSensitivity: constants.RelaySensitivityMedium,
			IgnoreBackchannel:    true,
			ReportInput:          constants.RelayInputAny,
			TurnDetection:        true,
			PartialPrompts:       true,
			Preemptible:          true,
			Events:               constants.RelayEvents,
			Parameters:           []Parameter{{Name: constants.RelayParameterCallID, Value: callID}},
		},
	}}
}

// AskForCode says words and waits for a drill code. If the caller presses
// nothing, the call moves to the same address without digits.
func AskForCode(words, address string) Response {
	return Response{
		Gather: &Gather{
			Action: address, Input: constants.GatherKeys, NumDigits: constants.DrillCodeLength,
			Timeout: int(constants.GatherTimeout.Seconds()), Say: words,
		},
		Redirect: address,
	}
}

// Goodbye says something, if there is anything to say, and hangs up.
func Goodbye(words string) Response { return Response{Say: words, Hangup: &Hangup{}} }

// Encode writes the instructions as XML.
func (r Response) Encode() ([]byte, error) {
	body, err := xml.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("encode TwiML: %w", err)
	}
	return append([]byte(xml.Header), body...), nil
}
