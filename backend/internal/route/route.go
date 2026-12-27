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
	Health    *handler.Health
	Drill     *handler.Drill
	Watch     *handler.Watch
	Community *handler.Community
	Search    *handler.Search
	// AllowWebsite lets the drill page use the API from a browser.
	AllowWebsite middleware.Middleware
	// LimitDrills keeps one visitor from starting too many.
	LimitDrills middleware.Middleware
	// LimitSearches keeps anybody from guessing a family's passphrase.
	LimitSearches middleware.Middleware
	// LimitReads does the same for everything else a page asks for.
	LimitReads middleware.Middleware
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
	mux.Handle(constants.RouteAPIOptions, h.AllowWebsite(http.NotFoundHandler()))
	mux.Handle(constants.RoutePhone, h.AllowWebsite(h.LimitReads(http.HandlerFunc(h.Drill.Phone))))
	mux.Handle(constants.RouteDrillCreate, h.AllowWebsite(h.LimitDrills(http.HandlerFunc(h.Drill.Create))))
	mux.Handle(constants.RouteCommunity, h.AllowWebsite(h.LimitReads(http.HandlerFunc(h.Community.Show))))
	mux.Handle(constants.RouteNeighborJoin, h.AllowWebsite(h.LimitDrills(http.HandlerFunc(h.Community.Join))))
	mux.Handle(constants.RouteSearchStart, h.AllowWebsite(h.LimitSearches(http.HandlerFunc(h.Search.Start))))
	mux.Handle(constants.RouteSearchClose, h.AllowWebsite(h.LimitReads(http.HandlerFunc(h.Search.Close))))
	mux.Handle(constants.RouteWatch, h.LimitReads(http.HandlerFunc(h.Watch.Serve)))
	if h.Twilio != nil {
		for pattern, handle := range map[string]http.HandlerFunc{
			constants.RouteVoiceInbound: h.Twilio.Inbound,
			constants.RouteVoiceCode:    h.Twilio.Code,
			constants.RouteVoiceEnded:   h.Twilio.Ended,
			constants.RouteVoiceStatus:  h.Twilio.Status,
			constants.RouteVoiceFamily:  h.Twilio.FamilyGreeting,
			constants.RouteFamilyJoined: h.Twilio.FamilyJoined,
			constants.RouteFamilyEnded:  h.Twilio.FamilyEnded,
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
