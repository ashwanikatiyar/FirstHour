// Package middleware holds behavior shared by every HTTP route.
package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
)

// Middleware wraps a handler.
type Middleware func(http.Handler) http.Handler

type requestIDKey struct{}

var safeRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Chain applies middleware so that the first one listed runs first.
func Chain(handler http.Handler, middleware ...Middleware) http.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		handler = middleware[i](handler)
	}
	return handler
}

// RequestIDFrom returns the ID of the current request, or an empty string.
func RequestIDFrom(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey{}).(string)
	return value
}

// RequestID gives every request an ID. A caller's own ID is kept only if it is
// short and plain, so it cannot inject text into the logs.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(constants.HeaderRequestID)
			if len(requestID) > constants.RequestIDMaxLength || !safeRequestID.MatchString(requestID) {
				requestID = id.New(constants.IDPrefixRequest)
			}
			w.Header().Set(constants.HeaderRequestID, requestID)
			ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)
			ctx = logger.With(ctx, slog.String(constants.LogKeyRequestID, requestID))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// SecurityHeaders sets headers that are safe for every response.
func SecurityHeaders() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(constants.HeaderContentTypeOptions, constants.ContentTypeOptionsNoSniff)
			w.Header().Set(constants.HeaderReferrerPolicy, constants.ReferrerPolicyNone)
			next.ServeHTTP(w, r)
		})
	}
}

// AccessLog writes one line per request. It logs the path without the query,
// because a query can carry a token.
func AccessLog(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(recorder, r)
			log.InfoContext(r.Context(), "request handled",
				slog.String(constants.LogKeyMethod, r.Method),
				slog.String(constants.LogKeyPath, r.URL.Path),
				slog.Int(constants.LogKeyStatus, recorder.status),
				slog.Int64(constants.LogKeyDuration, time.Since(started).Milliseconds()),
			)
		})
	}
}

// Recover turns a panic into a logged error and a generic response.
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if cause := recover(); cause != nil {
					respondToPanic(log, w, r, cause)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

func respondToPanic(log *slog.Logger, w http.ResponseWriter, r *http.Request, cause any) {
	if err, ok := cause.(error); ok && errors.Is(err, http.ErrAbortHandler) {
		panic(cause)
	}
	log.ErrorContext(r.Context(), "handler panicked",
		slog.Any(constants.LogKeyPanic, cause),
		slog.String(constants.LogKeyStack, string(debug.Stack())),
	)
	status, body := mapper.ErrorToResponse(nil, RequestIDFrom(r.Context()))
	_ = httpx.WriteJSON(w, status, body)
}

// statusRecorder remembers the status code for the access log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the original writer, which
// WebSocket upgrades need.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
