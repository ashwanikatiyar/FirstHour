package constants

import "time"

// Fixed values the AI model answers with.
const (
	AIPlaceUnknown      = "unknown"
	AIUnknown           = "unknown"
	AIAppearanceMatches = "matches"
	AIAppearanceDiffers = "differs"
	AICertaintySure     = "sure"
	AICertaintyUnsure   = "unsure"

	AIRoleSystem    = "system"
	AIRoleUser      = "user"
	AIRoleAssistant = "assistant"
)

// Limits on what is sent to and accepted from the AI model.
const (
	AIMaxTokens        = 700
	AITemperature      = 0.2
	AIMaxResponseBytes = 256 << 10
	AIMaxReplyLength   = 320 // characters, about 20 seconds of speech
	AIMaxDetailLength  = 80
	AIOldestSighting   = 24 * time.Hour

	// SessionHistoryLimit is how many earlier sentences the agent remembers.
	SessionHistoryLimit = 12
)
