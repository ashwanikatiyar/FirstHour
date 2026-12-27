package passphrase_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/passphrase"
)

func TestAPassphraseIsCheckedButNeverStored(t *testing.T) {
	hash, err := passphrase.Hash("yellow bicycle summer")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hash, "bicycle") || !passphrase.Valid(hash) {
		t.Errorf("hash = %q", hash)
	}
	for phrase, want := range map[string]bool{
		"yellow bicycle summer":     true,
		"  Yellow  bicycle SUMMER ": true,
		"yellow bicycle winter":     false,
		"":                          false,
	} {
		if got := passphrase.Matches(hash, phrase); got != want {
			t.Errorf("Matches(%q) = %v, want %v", phrase, got, want)
		}
	}
	if _, err := passphrase.Hash("too short"); !errors.Is(err, passphrase.ErrTooShort) {
		t.Errorf("a short passphrase gave %v", err)
	}
	for _, broken := range []string{"", "plain text", "pbkdf2-sha256$0$AAAA$AAAA", "pbkdf2-sha256$99999999999$AAAA$AAAA"} {
		if passphrase.Matches(broken, "") || passphrase.Valid(broken) {
			t.Errorf("%q was accepted as a hash", broken)
		}
	}
}
