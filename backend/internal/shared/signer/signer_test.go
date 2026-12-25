package signer_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/signer"
)

func TestTokensProveOneSubjectForALimitedTime(t *testing.T) {
	s, now := signer.New(), time.Now()
	token := s.Sign("srch_1", now.Add(time.Minute))
	if !s.Verify(token, "srch_1", now) {
		t.Fatal("a good token was refused")
	}
	later := strings.Replace(token, ".", ".9", 1) // pretends to last longer
	for name, ok := range map[string]bool{
		"another subject": s.Verify(token, "srch_2", now),
		"expired":         s.Verify(token, "srch_1", now.Add(2*time.Minute)),
		"changed expiry":  s.Verify(later, "srch_1", now),
		"another key":     signer.New().Verify(token, "srch_1", now),
		"empty":           s.Verify("", "", now),
		"no signature":    s.Verify("srch_1.99999999999.", "srch_1", now),
	} {
		if ok {
			t.Errorf("%s: the token was accepted", name)
		}
	}
}
