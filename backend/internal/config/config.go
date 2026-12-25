// Package config reads typed settings from the environment and checks them once
// at startup, so the rest of the code never sees a missing or invalid value.
package config

import (
	"log/slog"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
)

// Config is every setting the service needs.
type Config struct {
	App    App
	HTTP   HTTP
	Search Search
	Call   Call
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
}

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
			Port: r.integer(constants.EnvPort, constants.DefaultPort, 1, 65535),
		},
		Search: Search{
			CheckScore:       r.integer(constants.EnvSightingCheckScore, constants.DefaultSightingCheckScore, 1, 100),
			ConfirmScore:     r.integer(constants.EnvSightingConfirmScore, constants.DefaultSightingConfirmScore, 1, 100),
			MaxWalkingSpeed:  r.number(constants.EnvMaxWalkingSpeed, constants.DefaultMaxWalkingSpeed, 0.5, 5),
			RedirectLifetime: r.duration(constants.EnvRedirectLifetime, constants.DefaultRedirectLifetime),
		},
		Call: Call{
			UnderstandTimeout: r.duration(constants.EnvUnderstandTimeout, constants.DefaultUnderstandTimeout),
		},
	}
	if cfg.Search.ConfirmScore < cfg.Search.CheckScore {
		r.fail(constants.EnvSightingConfirmScore, "must not be lower than "+constants.EnvSightingCheckScore)
	}
	if err := r.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
