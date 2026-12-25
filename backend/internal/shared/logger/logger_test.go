package logger_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
)

func TestContextFieldsReachEveryLine(t *testing.T) {
	var out bytes.Buffer
	log := logger.New(&out, slog.LevelInfo, true).With("service", "firsthour")

	ctx := logger.With(context.Background(), slog.String("search_id", "srch_1"))
	ctx = logger.With(ctx, slog.String("call_id", "call_1"))
	log.InfoContext(ctx, "heard")
	log.DebugContext(ctx, "hidden")

	var line map[string]any
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatalf("expected exactly one JSON line, got %q: %v", out.String(), err)
	}
	for key, want := range map[string]string{"service": "firsthour", "search_id": "srch_1", "call_id": "call_1"} {
		if line[key] != want {
			t.Errorf("%s = %v, want %q", key, line[key], want)
		}
	}
}
