package id_test

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

func TestNewIsUniqueAndPrefixed(t *testing.T) {
	seen := make(map[string]struct{})
	for range 10_000 {
		got := id.New("call")
		if !strings.HasPrefix(got, "call_") {
			t.Fatalf("missing prefix: %q", got)
		}
		if _, dup := seen[got]; dup {
			t.Fatalf("duplicate identifier: %q", got)
		}
		seen[got] = struct{}{}
	}
}

func TestNewSortsByTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := id.New("call")
		time.Sleep(time.Millisecond)
		if second := id.New("call"); second <= first {
			t.Errorf("%q should sort after %q", second, first)
		}
	})
}
