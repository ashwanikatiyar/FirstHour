package middleware_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/middleware"
)

// fakeVerifier accepts one address and records what it was asked.
type fakeVerifier struct {
	accept string
	asked  []string
	form   url.Values
}

func (f *fakeVerifier) Verify(address *url.URL, form url.Values, _ string) bool {
	f.asked = append(f.asked, address.String())
	f.form = form
	return address.String() == f.accept
}

func send(t *testing.T, verifier *fakeVerifier, request *http.Request) int {
	t.Helper()
	public, err := url.Parse("https://firsthour.example")
	if err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	recorder := httptest.NewRecorder()
	middleware.TwilioOnly(slog.New(slog.NewTextHandler(io.Discard, nil)), public, verifier)(next).ServeHTTP(recorder, request)
	return recorder.Code
}

func webhook(t *testing.T, body string) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://attacker.example/twilio/voice?a=1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

func TestTwilioOnlyChecksThePublicAddressAndBody(t *testing.T) {
	verifier := &fakeVerifier{accept: "https://firsthour.example/twilio/voice?a=1"}
	if status := send(t, verifier, webhook(t, "CallSid=CA1")); status != http.StatusTeapot {
		t.Errorf("status = %d, want the handler to run", status)
	}
	if len(verifier.form) != 1 || verifier.form.Get("CallSid") != "CA1" {
		t.Errorf("checked fields %v, want only the body", verifier.form)
	}
}

func TestTwilioOnlyRefusesEverythingElse(t *testing.T) {
	if status := send(t, &fakeVerifier{}, webhook(t, "CallSid=CA1")); status != http.StatusForbidden {
		t.Errorf("unsigned request: status = %d, want 403", status)
	}
	if status := send(t, &fakeVerifier{}, webhook(t, "a="+strings.Repeat("x", 1<<20))); status != http.StatusBadRequest {
		t.Errorf("huge request: status = %d, want 400", status)
	}
}

func TestTwilioOnlyAcceptsASocketSignedEitherWay(t *testing.T) {
	for _, scheme := range []string{"https", "wss"} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/twilio/relay", nil)
		request.Header.Set("Upgrade", "websocket")
		if status := send(t, &fakeVerifier{accept: scheme + "://firsthour.example/twilio/relay"}, request); status != http.StatusTeapot {
			t.Errorf("%s: status = %d", scheme, status)
		}
	}
}
