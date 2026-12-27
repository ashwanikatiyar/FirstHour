// Package twiml defines the instructions sent to Twilio about a call.
package twiml

import (
	"encoding/xml"
	"fmt"
	"time"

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
		Dial     *Dial    `xml:"Dial,omitempty"`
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
		Reconnect            bool        `xml:"applicationReconnect,attr"`
		Events               string      `xml:"events,attr"`
		Parameters           []Parameter `xml:"Parameter"`
	}

	// Parameter is passed to the relay socket.
	Parameter struct {
		Name  string `xml:"name,attr"`
		Value string `xml:"value,attr"`
	}

	// Dial connects the caller with another phone. Action is called when that is
	// over.
	Dial struct {
		Action    string `xml:"action,attr"`
		CallerID  string `xml:"callerId,attr"`
		Timeout   int    `xml:"timeout,attr"`
		TimeLimit int    `xml:"timeLimit,attr"`
		Number    Number `xml:"Number"`
	}

	// Number is whom to dial. What URL answers is played to them before they are
	// connected.
	Number struct {
		URL    string `xml:"url,attr"`
		Digits string `xml:",chardata"`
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
			Reconnect:            true,
			Events:               constants.RelayEvents,
			Parameters:           []Parameter{{Name: constants.RelayParameterCallID, Value: callID}},
		},
	}}
}

// AskForCode says words and waits for a four-digit code. If the caller presses
// nothing, the call moves to the same address without digits.
func AskForCode(words, address string) Response {
	return Response{
		Gather: &Gather{
			Action: address, Input: constants.GatherKeys, NumDigits: constants.PhoneCodeLength,
			Timeout: int(constants.GatherTimeout.Seconds()), Say: words,
		},
		Redirect: address,
	}
}

// Relative is what stays the same whenever the family is called.
type Relative struct {
	CallerID    string
	GreetingURL string
	EndedURL    string
}

// Call connects a finder with this number for at most the given time.
func (r Relative) Call(number string, most time.Duration) Response {
	return Response{Dial: &Dial{
		Action: r.EndedURL, CallerID: r.CallerID, TimeLimit: int(most.Seconds()),
		Timeout: int(constants.TwilioRingFor.Seconds()), Number: Number{URL: r.GreetingURL, Digits: number},
	}}
}

// AskForKey says words and waits for any key. Address is called once it is
// pressed; otherwise the call ends.
func AskForKey(words, address string) Response {
	return Response{
		Gather: &Gather{Action: address, Input: constants.GatherKeys, NumDigits: 1, Timeout: int(constants.GatherTimeout.Seconds()), Say: words},
		Hangup: &Hangup{},
	}
}

// Continue gives no instruction, which connects somebody who has pressed a key.
func Continue() Response { return Response{} }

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
