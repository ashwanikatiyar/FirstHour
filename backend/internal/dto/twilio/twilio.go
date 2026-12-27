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
	// HandoffData is what the agent said when it left a call.
	HandoffData string
	// ParentCallSID is the finder's call, on a webhook about their family's.
	ParentCallSID    string
	DialCallDuration time.Duration
}

// DecodeVoice reads a webhook form.
func DecodeVoice(form url.Values) Voice {
	return Voice{
		AccountSID:    form.Get("AccountSid"),
		CallSID:       form.Get("CallSid"),
		From:          form.Get("From"),
		CallStatus:    form.Get("CallStatus"),
		CallDuration:  seconds(form, "CallDuration"),
		SessionStatus: form.Get("SessionStatus"),
		Digits:        form.Get("Digits"),
		ErrorCode:     form.Get("ErrorCode"),
		HandoffData:   form.Get("HandoffData"),

		ParentCallSID:    form.Get("ParentCallSid"),
		DialCallDuration: seconds(form, "DialCallDuration"),
	}
}

// seconds reads a duration, which is present only once a call is over.
func seconds(form url.Values, name string) time.Duration {
	value, _ := strconv.Atoi(form.Get(name))
	return time.Duration(max(value, 0)) * time.Second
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
