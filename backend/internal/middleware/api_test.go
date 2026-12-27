package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/middleware"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/ratelimit"
)

// Judges share a hosting company's proxy, so they must be told apart, and nobody
// may escape the limit by inventing addresses.
func TestVisitorsAreToldApart(t *testing.T) {
	type request struct {
		header, forwarded string
		want              int
	}
	const ok, refused = http.StatusOK, http.StatusTooManyRequests
	for name, test := range map[string]struct {
		visitors middleware.Visitors
		requests []request
	}{
		"by the company's header": {middleware.Visitors{Header: "CF-Connecting-IP"}, []request{
			{"1.1.1.1", "", ok}, {"2.2.2.2", "", ok}, {"1.1.1.1", "9.9.9.9", refused},
		}},
		"by the last trusted address": {middleware.Visitors{Proxies: 1}, []request{
			{"", "1.1.1.1", ok}, {"", "2.2.2.2", ok}, {"", "made up, 1.1.1.1", refused},
		}},
		"by the connection": {middleware.Visitors{}, []request{
			{"", "1.1.1.1", ok}, {"3.3.3.3", "2.2.2.2", refused}, // nothing a visitor sends is believed
		}},
	} {
		t.Run(name, func(t *testing.T) {
			limited := middleware.Limit(ratelimit.New(1, time.Minute), test.visitors)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			for i, sent := range test.requests {
				r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
				if sent.header != "" {
					r.Header.Set("CF-Connecting-IP", sent.header)
				}
				if sent.forwarded != "" {
					r.Header.Set("X-Forwarded-For", sent.forwarded)
				}
				w := httptest.NewRecorder()
				limited.ServeHTTP(w, r)
				if w.Code != sent.want {
					t.Errorf("request %d: status %d, want %d", i+1, w.Code, sent.want)
				}
			}
		})
	}
}
