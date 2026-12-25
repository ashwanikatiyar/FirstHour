package ratelimit_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/ratelimit"
)

func TestEachKeyHasItsOwnAllowanceThatReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limiter := ratelimit.New(2, time.Minute)
		for try, want := range []bool{true, true, false} {
			if limiter.Allow("a") != want {
				t.Errorf("action %d: allowed = %v", try+1, !want)
			}
		}
		if !limiter.Allow("b") {
			t.Error("one visitor used up another's allowance")
		}
		time.Sleep(30 * time.Second)
		for try, want := range []bool{true, false} {
			if limiter.Allow("a") != want {
				t.Errorf("action %d after half the period: allowed = %v", try+1, !want)
			}
		}
	})
}
