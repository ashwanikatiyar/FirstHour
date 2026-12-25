// Package twilio defines what Twilio sends to webhooks and returns from its API.
package twilio

import (
	"net/url"
	"strconv"
	"time"
)

// Voice is a webhook about a call. From serves only to recognize the same phone
// again, and must never be stored or logged.
type Voice struct {
	AccountSID    string
	CallSID       string
	From          string
	CallStatus    string
	CallDuration  time.Duration
	SessionStatus string
	Digits        string
	ErrorCode     string
}

// DecodeVoice reads a webhook form.
func DecodeVoice(form url.Values) Voice {
	seconds, _ := strconv.Atoi(form.Get("CallDuration")) // present only once a call is over
	return Voice{
		AccountSID:    form.Get("AccountSid"),
		CallSID:       form.Get("CallSid"),
		From:          form.Get("From"),
		CallStatus:    form.Get("CallStatus"),
		CallDuration:  time.Duration(max(seconds, 0)) * time.Second,
		SessionStatus: form.Get("SessionStatus"),
		Digits:        form.Get("Digits"),
		ErrorCode:     form.Get("ErrorCode"),
	}
}

type (
	// Call is a call the API has accepted.
	Call struct {
		SID string `json:"sid"`
	}

	// Failure explains why the API refused. Its message is left out because it
	// can contain a phone number.
	Failure struct {
		Code int `json:"code"`
	}
)
