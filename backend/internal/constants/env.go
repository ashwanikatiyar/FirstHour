package constants

// Environment variable names read by package config.
const (
	EnvAppEnv          = "APP_ENV"
	EnvLogLevel        = "LOG_LEVEL"
	EnvPort            = "PORT"
	EnvShutdownTimeout = "SHUTDOWN_TIMEOUT"

	EnvSightingCheckScore   = "SIGHTING_CHECK_SCORE"
	EnvSightingConfirmScore = "SIGHTING_CONFIRM_SCORE"
	EnvMaxWalkingSpeed      = "MAX_WALKING_SPEED"
	EnvRedirectLifetime     = "REDIRECT_LIFETIME"
	EnvUnderstandTimeout    = "UNDERSTAND_TIMEOUT"
	EnvCallMaxLength        = "CALL_MAX_LENGTH"
	EnvCommunityFile        = "COMMUNITY_FILE"
	EnvPhoneKey             = "PHONE_KEY"
	EnvCallFamily           = "CALL_FAMILY"
	EnvCallLanguage         = "CALL_LANGUAGE"
	EnvCallsEnabled         = "CALLS_ENABLED"
	EnvCallDailyMinutes     = "CALL_DAILY_MINUTES"
	EnvCallTotalMinutes     = "CALL_TOTAL_MINUTES"

	EnvWebsiteURL        = "WEBSITE_URL"
	EnvProxies           = "PROXIES"
	EnvClientIPHeader    = "CLIENT_IP_HEADER"
	EnvPublicURL         = "PUBLIC_URL"
	EnvTwilioAccountSID  = "TWILIO_ACCOUNT_SID"
	EnvTwilioAuthToken   = "TWILIO_AUTH_TOKEN" //nolint:gosec // the name of a setting, not a secret
	EnvTwilioPhoneNumber = "TWILIO_PHONE_NUMBER"
	EnvCallNeighbors     = "CALL_NEIGHBORS"

	EnvDatabaseURL = "DATABASE_URL"

	EnvAIBaseURL         = "AI_BASE_URL"
	EnvAIAPIKey          = "AI_API_KEY" //nolint:gosec // the name of a setting, not a secret
	EnvAIModel           = "AI_MODEL"
	EnvAIReasoningEffort = "AI_REASONING_EFFORT"
)

// Names of the environments the service runs in.
const (
	AppEnvDevelopment = "development"
	AppEnvTest        = "test"
	AppEnvProduction  = "production"
)

// Defaults for settings that have a safe value.
const (
	DefaultPort            = 8080
	DefaultLogLevel        = "info"
	DefaultShutdownTimeout = "10s"

	DefaultSightingCheckScore   = 50
	DefaultSightingConfirmScore = 85
	DefaultMaxWalkingSpeed      = 1.8 // meters per second, a brisk walk
	DefaultRedirectLifetime     = "45s"
	DefaultUnderstandTimeout    = "4s"
	DefaultWebsiteURL           = "http://localhost:3000"
	DefaultAIBaseURL            = "https://api.tokenfactory.nebius.com/v1"
	DefaultCallMaxLength        = "5m"
	DefaultCallDailyMinutes     = 15
	DefaultCallTotalMinutes     = 30 // what Twilio gives a new account for free
)
