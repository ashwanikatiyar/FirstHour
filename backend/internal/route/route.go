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
	// Twilio is nil when no phone account is set up.
	Twilio *handler.Twilio
	// TwilioOnly guards every Twilio route.
	TwilioOnly middleware.Middleware
}

// New builds the router with the middleware every route shares.
func New(log *slog.Logger, h Handlers) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(constants.RouteLiveness, h.Health.Live)
	mux.HandleFunc(constants.RouteReadiness, h.Health.Ready)
	if h.Twilio != nil {
		for pattern, handle := range map[string]http.HandlerFunc{
			constants.RouteVoiceInbound: h.Twilio.Inbound,
			constants.RouteVoiceEnded:   h.Twilio.Ended,
			constants.RouteVoiceStatus:  h.Twilio.Status,
			constants.RouteRelay:        h.Twilio.Relay,
		} {
			mux.Handle(pattern, h.TwilioOnly(handle))
		}
	}

	return middleware.Chain(mux,
		middleware.RequestID(),
		middleware.SecurityHeaders(),
		middleware.AccessLog(log),
		middleware.Recover(log),
	)
}
