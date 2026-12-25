// Package handler turns HTTP requests into service calls and results into DTOs.
package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
)

// Checker tests one dependency, such as the database.
type Checker interface {
	Name() string
	Check(ctx context.Context) error
}

// Health answers liveness and readiness checks.
type Health struct {
	log      *slog.Logger
	checkers []Checker
}

// NewHealth builds the health handler.
func NewHealth(log *slog.Logger, checkers ...Checker) *Health {
	return &Health{log: log, checkers: checkers}
}

// Live reports that the process is running. It touches no dependency, so an
// uptime check never wakes the database.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	writeJSON(h.log, w, r, http.StatusOK, response.Health{Status: constants.HealthStatusOK})
}

// Ready reports whether every dependency answers. The reason for a failure goes
// to the logs only.
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), constants.ReadinessCheckTimeout)
	defer cancel()

	status, body := http.StatusOK, response.Health{Status: constants.HealthStatusOK, Checks: map[string]string{}}
	for _, checker := range h.checkers {
		body.Checks[checker.Name()] = constants.ReadinessResultOK
		if err := checker.Check(ctx); err != nil {
			h.log.WarnContext(ctx, "dependency not ready", slog.String("dependency", checker.Name()), slog.Any(constants.LogKeyError, err))
			body.Checks[checker.Name()] = constants.ReadinessResultFailing
			body.Status, status = constants.HealthStatusNotReady, http.StatusServiceUnavailable
		}
	}
	writeJSON(h.log, w, r, status, body)
}
