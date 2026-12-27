// Package constants holds fixed values shared across layers. Settings that can
// differ between environments belong in package config instead.
package constants

import "time"

// Route patterns, in the method-and-path form used by net/http.
const (
	RouteLiveness  = "GET /healthz"
	RouteReadiness = "GET /readyz"

	RouteAPIOptions   = "OPTIONS /api/v1/"
	RouteDrillCreate  = "POST /api/v1/drills"
	RoutePhone        = "GET /api/v1/phone"
	RouteCommunity    = "GET /api/v1/community"
	RouteNeighborJoin = "POST /api/v1/neighbors"
	RouteSearchStart  = "POST /api/v1/searches"
	RouteSearchClose  = "POST /api/v1/searches/{id}/close"
	RouteWatch        = "GET /ws/v1/searches/{id}"
	PathValueID       = "id"

	RouteVoiceInbound = "POST " + PathVoiceInbound
	RouteVoiceCode    = "POST " + PathVoiceCode
	RouteVoiceEnded   = "POST " + PathVoiceEnded
	RouteVoiceStatus  = "POST " + PathVoiceStatus
	RouteVoiceFamily  = "POST " + PathVoiceFamily
	RouteFamilyJoined = "POST " + PathFamilyJoined
	RouteFamilyEnded  = "POST " + PathFamilyEnded
	RouteRelay        = "GET " + PathRelay
)

// Paths Twilio is told to use.
const (
	PathVoiceInbound = "/twilio/voice/inbound"
	PathVoiceCode    = "/twilio/voice/code"
	PathVoiceEnded   = "/twilio/voice/relay-ended"
	PathVoiceStatus  = "/twilio/voice/status"
	PathVoiceFamily  = "/twilio/voice/family"
	PathFamilyJoined = "/twilio/voice/family-joined"
	PathFamilyEnded  = "/twilio/voice/family-ended"
	PathRelay        = "/twilio/relay"
)

// HTTP header names and values.
const (
	HeaderRequestID           = "X-Request-ID"
	HeaderContentType         = "Content-Type"
	HeaderContentTypeOptions  = "X-Content-Type-Options"
	HeaderReferrerPolicy      = "Referrer-Policy"
	HeaderCacheControl        = "Cache-Control"
	HeaderAuthorization       = "Authorization"
	AuthorizationBearer       = "Bearer "
	HeaderOrigin              = "Origin"
	HeaderVary                = "Vary"
	HeaderAllowOrigin         = "Access-Control-Allow-Origin"
	HeaderAllowMethods        = "Access-Control-Allow-Methods"
	HeaderAllowHeaders        = "Access-Control-Allow-Headers"
	HeaderMaxAge              = "Access-Control-Max-Age"
	AllowedMethods            = "GET, POST"
	PreflightMaxAge           = "600" // seconds
	HeaderForwardedFor        = "X-Forwarded-For"
	MediaTypeJSON             = "application/json"
	HeaderUpgrade             = "Upgrade"
	HeaderTwilioSignature     = "X-Twilio-Signature"
	ContentTypeJSON           = "application/json; charset=utf-8"
	ContentTypeXML            = "text/xml; charset=utf-8"
	ContentTypeForm           = "application/x-www-form-urlencoded"
	ContentTypeOptionsNoSniff = "nosniff"
	ReferrerPolicyNone        = "no-referrer"
	CacheControlNoStore       = "no-store"
)

// HTTP server limits.
const (
	HTTPReadHeaderTimeout  = 5 * time.Second
	HTTPReadTimeout        = 15 * time.Second
	HTTPIdleTimeout        = 60 * time.Second
	HTTPMaxHeaderBytes     = 16 << 10
	ReadinessCheckTimeout  = 2 * time.Second
	RequestIDMaxLength     = 64
	RequestMaxBytes        = 16 << 10
	DrillsPerVisitor       = 10 // in each VisitorPeriod
	SearchesPerVisitor     = 5  // in each VisitorPeriod, so nobody can guess a passphrase
	VisitorPeriod          = 10 * time.Minute
	ReadsPerVisitor        = 120 // in each VisitorPeriod, for everything else
	WebhookMaxBytes        = 64 << 10
	HealthStatusOK         = "ok"
	HealthStatusNotReady   = "not_ready"
	ReadinessResultOK      = "ok"
	ReadinessResultFailing = "failing"
)

// SchemeSecureSocket is the scheme of an encrypted WebSocket address.
const SchemeSecureSocket = "wss"
