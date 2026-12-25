package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
)

// AllowOrigin lets the website at origin use the API from a browser. Other
// websites are refused by the browser itself.
func AllowOrigin(origin string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add(constants.HeaderVary, constants.HeaderOrigin)
			if origin != "" && r.Header.Get(constants.HeaderOrigin) == origin {
				w.Header().Set(constants.HeaderAllowOrigin, origin)
				if r.Method == http.MethodOptions {
					w.Header().Set(constants.HeaderAllowMethods, constants.AllowedMethods)
					w.Header().Set(constants.HeaderAllowHeaders, constants.HeaderContentType)
					w.Header().Set(constants.HeaderMaxAge, constants.PreflightMaxAge)
				}
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Limiter decides whether a visitor may act.
type Limiter interface{ Allow(key string) bool }

// Limit refuses visitors who ask too often. Proxies is how many servers of the
// hosting company stand in front of this one; each adds one address to
// X-Forwarded-For, and anything before those can be made up by the visitor.
func Limit(limiter Limiter, proxies int) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow(visitor(r, proxies)) {
				refuse(w, r, apperror.New(apperror.CodeRateLimited, "Too many requests. Please wait a minute and try again."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func visitor(r *http.Request, proxies int) string {
	if chain := strings.Split(strings.Join(r.Header.Values(constants.HeaderForwardedFor), ","), ","); proxies > 0 && len(chain) >= proxies {
		return strings.TrimSpace(chain[len(chain)-proxies])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
