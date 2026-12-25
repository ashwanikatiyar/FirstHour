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
	App  App
	HTTP HTTP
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
	}
	if err := r.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
