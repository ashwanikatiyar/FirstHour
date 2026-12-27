package sealer_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/sealer"
)

const number = "+18165550123"

func newSealer(t *testing.T) *sealer.Sealer {
	t.Helper()
	s, err := sealer.New(sealer.NewSecret())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOnlyTheSecretOpensAValue(t *testing.T) {
	ours, theirs := newSealer(t), newSealer(t)
	sealed := ours.Seal(number)
	if bytes.Contains(sealed, []byte("5550123")) || bytes.Equal(sealed, ours.Seal(number)) {
		t.Error("a sealed value can be read or recognized")
	}
	if got, err := ours.Open(sealed); err != nil || got != number {
		t.Errorf("Open() = %q, %v", got, err)
	}
	if _, err := theirs.Open(sealed); !errors.Is(err, sealer.ErrCorrupt) {
		t.Errorf("another secret opened it: %v", err)
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := ours.Open(sealed); !errors.Is(err, sealer.ErrCorrupt) {
		t.Errorf("a changed value was opened: %v", err)
	}
}

func TestAKeyFindsTheSameValueAgain(t *testing.T) {
	ours, theirs := newSealer(t), newSealer(t)
	if !bytes.Equal(ours.Key(number), ours.Key(number)) {
		t.Error("the same number has two keys")
	}
	if bytes.Equal(ours.Key(number), ours.Key("+18165550124")) || bytes.Equal(ours.Key(number), theirs.Key(number)) {
		t.Error("different numbers or secrets share a key")
	}
}

func TestABadSecretIsRefused(t *testing.T) {
	for _, secret := range []string{"", "short", "not base64 at all, sorry!", "AAAA"} {
		if _, err := sealer.New(secret); !errors.Is(err, sealer.ErrSecret) {
			t.Errorf("New(%q) error = %v", secret, err)
		}
	}
}
