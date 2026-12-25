package config_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
)

func lookupFrom(values map[string]string) config.Lookup {
	return func(name string) (string, bool) {
		value, ok := values[name]
		return value, ok
	}
}

func TestLoadUsesSafeDefaults(t *testing.T) {
	cfg, err := config.Load(lookupFrom(nil))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTP.Port != 8080 || cfg.App.LogLevel != slog.LevelInfo || cfg.App.ShutdownTimeout != 10*time.Second {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
	if cfg.App.IsProduction() {
		t.Error("the default environment must not be production")
	}
}

func TestLoadReadsValues(t *testing.T) {
	cfg, err := config.Load(lookupFrom(map[string]string{
		"APP_ENV": "production", "LOG_LEVEL": "warn", "PORT": " 9000 ", "SHUTDOWN_TIMEOUT": "3s",
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.App.IsProduction() || cfg.App.LogLevel != slog.LevelWarn || cfg.HTTP.Port != 9000 || cfg.App.ShutdownTimeout != 3*time.Second {
		t.Errorf("values not applied: %+v", cfg)
	}
}

func TestLoadReportsEveryProblemWithoutValues(t *testing.T) {
	_, err := config.Load(lookupFrom(map[string]string{
		"APP_ENV": "secret-one", "LOG_LEVEL": "secret-two", "PORT": "secret-three", "SHUTDOWN_TIMEOUT": "-1s",
	}))
	if err == nil {
		t.Fatal("Load() accepted invalid settings")
	}
	for _, name := range []string{"APP_ENV", "LOG_LEVEL", "PORT", "SHUTDOWN_TIMEOUT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not name %s: %v", name, err)
		}
	}
	if strings.Contains(err.Error(), "secret") {
		t.Errorf("error leaks a value: %v", err)
	}
}

func TestLoadRefusesThresholdsThatContradict(t *testing.T) {
	_, err := config.Load(lookupFrom(map[string]string{"SIGHTING_CHECK_SCORE": "90", "SIGHTING_CONFIRM_SCORE": "60"}))
	if err == nil || !strings.Contains(err.Error(), "SIGHTING_CONFIRM_SCORE") {
		t.Errorf("Load() error = %v", err)
	}
	if _, err := config.Load(lookupFrom(map[string]string{"MAX_WALKING_SPEED": "NaN"})); err == nil {
		t.Error("a walking speed of NaN was accepted")
	}
}
