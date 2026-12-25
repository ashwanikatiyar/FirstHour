// Package route maps paths to handlers.
package route

import (
	"log/slog"
	"net/http"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/handler"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/middleware"
)

// Handlers lists every handler the router needs.
type Handlers struct {
	Health *handler.Health
}

// New builds the router with the middleware every route shares.
func New(log *slog.Logger, h Handlers) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(constants.RouteLiveness, h.Health.Live)
	mux.HandleFunc(constants.RouteReadiness, h.Health.Ready)

	return middleware.Chain(mux,
		middleware.RequestID(),
		middleware.SecurityHeaders(),
		middleware.AccessLog(log),
		middleware.Recover(log),
	)
}
