// Package constants holds fixed values shared across layers. Settings that can
// differ between environments belong in package config instead.
package constants

import "time"

// Route patterns, in the method-and-path form used by net/http.
const (
	RouteLiveness  = "GET /healthz"
	RouteReadiness = "GET /readyz"
)

// HTTP header names and values.
const (
	HeaderRequestID           = "X-Request-ID"
	HeaderContentType         = "Content-Type"
	HeaderContentTypeOptions  = "X-Content-Type-Options"
	HeaderReferrerPolicy      = "Referrer-Policy"
	HeaderCacheControl        = "Cache-Control"
	HeaderUpgrade             = "Upgrade"
	HeaderTwilioSignature     = "X-Twilio-Signature"
	ContentTypeJSON           = "application/json; charset=utf-8"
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
	WebhookMaxBytes        = 64 << 10
	HealthStatusOK         = "ok"
	HealthStatusNotReady   = "not_ready"
	ReadinessResultOK      = "ok"
	ReadinessResultFailing = "failing"
)

// SchemeSecureSocket is the scheme of an encrypted WebSocket address.
const SchemeSecureSocket = "wss"
