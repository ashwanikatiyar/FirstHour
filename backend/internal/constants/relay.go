package constants

import "time"

// Message types on the Conversation Relay socket.
const (
	RelayTypeSetup     = "setup"
	RelayTypePrompt    = "prompt"
	RelayTypeInterrupt = "interrupt"
	RelayTypeInfo      = "info"
	RelayTypeDTMF      = "dtmf"
	RelayTypeError     = "error"
	RelayTypeText      = "text"
	RelayTypeEnd       = "end"

	RelayInfoAgentSpeaking  = "agentSpeaking"
	RelayInfoClientSpeaking = "clientSpeaking"
	RelayInfoTokensPlayed   = "tokensPlayed"
	RelayInfoOn             = "on"
	RelayInfoOff            = "off"
)

// How the agent listens and speaks.
const (
	RelayInputAny          = "any"
	RelaySensitivityMedium = "medium"
	RelayEvents            = "speaker-events tokens-played"
	RelayParameterCallID   = "callId"
	RelaySessionFailed     = "failed"
	RelayHandoffFamily     = "family"
	RelayHandoffBroken     = "broken"
	RelayReconnected       = "reconnect"
)

// Languages of a call, as Twilio names them.
const (
	RelayEnglish = "en-US"
	RelaySpanish = "es-US"
	RelayHindi   = "hi-IN"
	// RelayAnyLanguage makes Twilio detect the language of every sentence. Only
	// RelayListener can do that.
	RelayAnyLanguage = "multi"
	RelayListener    = "Deepgram"
)

// Twilio's REST API.
const (
	TwilioAPIURL           = "https://api.twilio.com"
	TwilioTimeout          = 10 * time.Second
	TwilioRingFor          = 25 * time.Second // short enough to miss most voicemail
	TwilioMaxResponseBytes = 64 << 10
)

// Asking for a drill code.
const (
	GatherKeys    = "dtmf"
	GatherTimeout = 5 * time.Second
	QueryAttempt  = "attempt"
)

// TwilioFinalStatuses are the statuses after which a call cannot change.
var TwilioFinalStatuses = []string{"completed", "busy", "no-answer", "failed", "canceled"}

// Limits of the Conversation Relay socket.
const (
	RelaySetupTimeout    = 10 * time.Second
	RelayWriteTimeout    = 5 * time.Second
	RelayMaxMessageBytes = 64 << 10

	// RelayReconnectFor is how long a call waits for a lost connection. Twilio
	// makes three attempts, which take at most about ten seconds.
	RelayReconnectFor = 11 * time.Second
	// RelayReplayFor is how long after that Twilio may still be sending what was
	// missed, and RelayRemember is how far back it may go.
	RelayReplayFor = 5 * time.Second
	RelayRemember  = 20 * time.Second

	// RelayLetterTime is how long a slow voice needs for one letter.
	RelayLetterTime = 90 * time.Millisecond

	// RelaySettleAfter is how long to wait, after the agent's voice stops, for
	// Twilio to say that it was cut off. On real calls that takes 1 to 3 ms.
	RelaySettleAfter = 100 * time.Millisecond

	// RelayQuietAfter is how long a caller may be silent before a sound that
	// produced no words is treated as noise. It must be longer than Twilio takes
	// to report the end of a turn.
	RelayQuietAfter = 3 * time.Second
)
