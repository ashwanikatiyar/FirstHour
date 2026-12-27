package route_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/handler"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/route"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
)

type fakeChecker struct {
	err      error
	panicMsg string
}

func (fakeChecker) Name() string { return "database" }

func (c fakeChecker) Check(context.Context) error {
	if c.panicMsg != "" {
		panic(c.panicMsg)
	}
	return c.err
}

func get(t *testing.T, path, requestID string, checker handler.Checker) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var logs bytes.Buffer
	log := logger.New(&logs, slog.LevelInfo, true)
	open := func(next http.Handler) http.Handler { return next }
	router := route.New(log, route.Handlers{
		Health: handler.NewHealth(log, checker), Drill: &handler.Drill{}, Watch: &handler.Watch{},
		Community: &handler.Community{}, Search: &handler.Search{},
		AllowWebsite: open, LimitDrills: open, LimitReads: open, LimitSearches: open,
	})

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	request.Header.Set("X-Request-ID", requestID)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder, logs.String()
}

func TestLivenessIgnoresDependencies(t *testing.T) {
	got, _ := get(t, "/healthz", "", fakeChecker{err: errors.New("down")})
	if got.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", got.Code)
	}
}

func TestReadinessReportsFailureWithoutTheReason(t *testing.T) {
	got, logs := get(t, "/readyz", "", fakeChecker{err: errors.New("dial db.internal")})
	if got.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", got.Code)
	}
	if strings.Contains(got.Body.String(), "db.internal") {
		t.Error("the reason leaked to the client")
	}
	if !strings.Contains(logs, "db.internal") {
		t.Error("the reason is missing from the logs")
	}
}

func TestPanicBecomesGenericError(t *testing.T) {
	got, logs := get(t, "/readyz", "req_mine", fakeChecker{panicMsg: "boom"})
	var body response.Error
	if err := json.Unmarshal(got.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if got.Code != http.StatusInternalServerError || body.Error.RequestID != "req_mine" {
		t.Errorf("got %d %+v", got.Code, body.Error)
	}
	if strings.Contains(got.Body.String(), "boom") || !strings.Contains(logs, "boom") {
		t.Error("a panic must be logged and never shown")
	}
}

func TestRequestIDRejectsUnsafeValues(t *testing.T) {
	for _, unsafe := range []string{"", "a b", "x\"y", strings.Repeat("a", 65)} {
		got, _ := get(t, "/healthz", unsafe, fakeChecker{})
		if value := got.Header().Get("X-Request-ID"); value == unsafe || !strings.HasPrefix(value, "req_") {
			t.Errorf("request ID %q was answered with %q", unsafe, value)
		}
	}
}

func TestAccessLogOmitsTheQuery(t *testing.T) {
	_, logs := get(t, "/healthz?token=secret", "", fakeChecker{})
	if strings.Contains(logs, "secret") || !strings.Contains(logs, `"path":"/healthz"`) {
		t.Errorf("unexpected access log: %s", logs)
	}
}
