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

	EnvPublicURL         = "PUBLIC_URL"
	EnvTwilioAccountSID  = "TWILIO_ACCOUNT_SID"
	EnvTwilioAuthToken   = "TWILIO_AUTH_TOKEN" //nolint:gosec // the name of a setting, not a secret
	EnvTwilioPhoneNumber = "TWILIO_PHONE_NUMBER"
	EnvCallNeighbors     = "CALL_NEIGHBORS"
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
	DefaultCallMaxLength        = "5m"
)
