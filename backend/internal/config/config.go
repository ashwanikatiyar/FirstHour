// Package config reads typed settings from the environment and checks them once
// at startup, so the rest of the code never sees a missing or invalid value.
package config

import (
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

// Config is every setting the service needs.
type Config struct {
	App    App
	HTTP   HTTP
	Search Search
	Call   Call
	Twilio Twilio
	AI     AI
	// Database is where the permanent record is kept.
	Database  Database
	Community Community
}

// App holds settings for the process as a whole.
type App struct {
	Env             string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
}

// HTTP holds settings for the web server.
type HTTP struct {
	Port int
	// PublicURL is the address the internet reaches this service at. It is nil
	// when the service only runs locally.
	PublicURL *url.URL
	// WebsiteURL is where the drill page is served. Browsers may use the API only
	// from there.
	WebsiteURL string
	// Proxies is how many servers of the hosting company stand in front.
	Proxies int
	// ClientIPHeader holds the visitor's address, if the hosting company sets it.
	ClientIPHeader string
}

// Search holds the thresholds that decide what happens to a sighting.
type Search struct {
	CheckScore       int
	ConfirmScore     int
	MaxWalkingSpeed  float64 // meters per second
	RedirectLifetime time.Duration
}

// Call holds settings for live calls.
type Call struct {
	UnderstandTimeout time.Duration
	// MaxLength is the longest one call may last.
	MaxLength time.Duration
	// Language is what callers are expected to speak, or "multi" to detect it.
	Language string
	// Enabled is the off switch for every real call.
	Enabled bool
	// DailyMinutes and TotalMinutes cap all calls together.
	DailyMinutes int
	TotalMinutes int
}

// Twilio holds the phone account.
type Twilio struct {
	AccountSID string
	AuthToken  Secret
	From       domain.PhoneNumber
	// Neighbors are the only numbers that may be dialed. Each owner must have
	// agreed to be called.
	Neighbors []domain.PhoneNumber
	// Family is connected with whoever finds the person in a drill. Its owner
	// must have agreed too.
	Family domain.PhoneNumber
}

// Database holds the settings of the permanent record. Without an address,
// everything is forgotten when the server stops.
type Database struct{ Address Secret }

// Community holds the settings for calling real neighbors about a real person.
// Without them, this server only runs drills.
type Community struct {
	// File describes the places and the people the community looks after.
	File string
	// PhoneKey encrypts the neighbors' numbers.
	PhoneKey Secret
}

// AI chooses the model that understands callers.
type AI struct {
	BaseURL         string
	APIKey          Secret
	Model           string
	ReasoningEffort string // empty for models that do not reason
}

// Enabled reports whether real calls are possible.
func (t Twilio) Enabled() bool { return t.AuthToken.IsSet() }

// IsProduction reports whether the service runs in production.
func (a App) IsProduction() bool { return a.Env == constants.AppEnvProduction }

// Lookup finds an environment variable. os.LookupEnv satisfies it.
type Lookup func(name string) (string, bool)

// Load reads and checks every setting. It reports all problems together, naming
// each variable but never printing its value, because a value may be a secret.
func Load(lookup Lookup) (Config, error) {
	r := reader{lookup: lookup}
	cfg := Config{
		App: App{
			Env: r.oneOf(constants.EnvAppEnv, constants.AppEnvDevelopment,
				constants.AppEnvDevelopment, constants.AppEnvTest, constants.AppEnvProduction),
			LogLevel:        r.logLevel(constants.EnvLogLevel, constants.DefaultLogLevel),
			ShutdownTimeout: r.duration(constants.EnvShutdownTimeout, constants.DefaultShutdownTimeout),
		},
		HTTP: HTTP{
			Port:           r.integer(constants.EnvPort, constants.DefaultPort, 1, 65535),
			PublicURL:      r.address(constants.EnvPublicURL),
			WebsiteURL:     strings.TrimSuffix(r.serviceAddress(constants.EnvWebsiteURL, constants.DefaultWebsiteURL), "/"),
			Proxies:        r.integer(constants.EnvProxies, 0, 0, 10),
			ClientIPHeader: r.text(constants.EnvClientIPHeader, ""),
		},
		Search: Search{
			CheckScore:       r.integer(constants.EnvSightingCheckScore, constants.DefaultSightingCheckScore, 1, 100),
			ConfirmScore:     r.integer(constants.EnvSightingConfirmScore, constants.DefaultSightingConfirmScore, 1, 100),
			MaxWalkingSpeed:  r.number(constants.EnvMaxWalkingSpeed, constants.DefaultMaxWalkingSpeed, 0.5, 5),
			RedirectLifetime: r.duration(constants.EnvRedirectLifetime, constants.DefaultRedirectLifetime),
		},
		Call: Call{
			UnderstandTimeout: r.duration(constants.EnvUnderstandTimeout, constants.DefaultUnderstandTimeout),
			MaxLength:         r.duration(constants.EnvCallMaxLength, constants.DefaultCallMaxLength),
			Language: r.oneOf(constants.EnvCallLanguage, constants.RelayAnyLanguage,
				constants.RelayAnyLanguage, constants.RelayEnglish, constants.RelaySpanish, constants.RelayHindi),
			Enabled:      r.boolean(constants.EnvCallsEnabled, true),
			DailyMinutes: r.integer(constants.EnvCallDailyMinutes, constants.DefaultCallDailyMinutes, 0, constants.MostCallMinutes),
			TotalMinutes: r.integer(constants.EnvCallTotalMinutes, constants.DefaultCallTotalMinutes, 0, constants.MostCallMinutes),
		},
		Twilio: Twilio{
			AccountSID: r.text(constants.EnvTwilioAccountSID, ""),
			AuthToken:  NewSecret(r.text(constants.EnvTwilioAuthToken, "")),
			From:       r.phoneNumber(constants.EnvTwilioPhoneNumber),
			Neighbors:  r.phoneNumbers(constants.EnvCallNeighbors),
			Family:     r.phoneNumber(constants.EnvCallFamily),
		},
	}
	cfg.AI = AI{
		BaseURL:         r.serviceAddress(constants.EnvAIBaseURL, constants.DefaultAIBaseURL),
		APIKey:          NewSecret(r.text(constants.EnvAIAPIKey, "")),
		Model:           r.text(constants.EnvAIModel, ""),
		ReasoningEffort: r.text(constants.EnvAIReasoningEffort, ""),
	}
	cfg.Database = Database{Address: NewSecret(r.text(constants.EnvDatabaseURL, ""))}
	if cfg.App.IsProduction() && cfg.Twilio.Enabled() && !cfg.Database.Address.IsSet() {
		// Call minutes counted only in memory would start again at zero on every restart.
		r.fail(constants.EnvDatabaseURL, "is needed for real calls in production")
	}
	r.together("the AI model", constants.EnvAIAPIKey, constants.EnvAIModel)
	if cfg.Twilio.Enabled() && !cfg.AI.APIKey.IsSet() {
		r.fail(constants.EnvAIAPIKey, "is needed for real calls")
	}
	if cfg.Search.ConfirmScore < cfg.Search.CheckScore {
		r.fail(constants.EnvSightingConfirmScore, "must not be lower than "+constants.EnvSightingCheckScore)
	}
	if cfg.Call.MaxLength < constants.ShortestCall {
		r.fail(constants.EnvCallMaxLength, "must be at least "+constants.ShortestCall.String())
	}
	cfg.Community = Community{File: r.text(constants.EnvCommunityFile, ""), PhoneKey: NewSecret(r.text(constants.EnvPhoneKey, ""))}
	r.together("a community", constants.EnvCommunityFile, constants.EnvPhoneKey)
	if cfg.Community.File != "" && !cfg.Twilio.Enabled() {
		r.fail(constants.EnvTwilioAuthToken, "is needed for a community, because neighbors sign up by phone")
	}
	r.together("real calls", constants.EnvPublicURL, constants.EnvTwilioAccountSID, constants.EnvTwilioAuthToken, constants.EnvTwilioPhoneNumber)
	if err := r.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
