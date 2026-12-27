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

// Limit refuses visitors who ask too often.
func Limit(limiter Limiter, visitors Visitors) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow(visitors.of(r)) {
				refuse(w, r, apperror.New(apperror.CodeRateLimited, "Too many requests. Please wait a minute and try again."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Visitors tells visitors apart by their address.
type Visitors struct {
	// Header is set by the hosting company's own proxy, which must overwrite what
	// a visitor sends. Without one, Proxies is used.
	Header string
	// Proxies is how many servers of the hosting company stand in front. Each adds
	// one address to a list that a visitor can also write to.
	Proxies int
}

func (v Visitors) of(r *http.Request) string {
	if address := r.Header.Get(v.Header); v.Header != "" && address != "" {
		return address
	}
	proxies := v.Proxies
	if chain := strings.Split(strings.Join(r.Header.Values(constants.HeaderForwardedFor), ","), ","); proxies > 0 && len(chain) >= proxies {
		return strings.TrimSpace(chain[len(chain)-proxies])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
