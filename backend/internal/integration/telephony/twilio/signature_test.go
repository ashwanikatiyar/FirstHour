package twilio_test

import (
	"net/url"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/telephony/twilio"
)

// The token, address, fields and signatures come from the tests of Twilio's own
// Go library, so this proves both sides agree.
func TestSignatureMatchesTwiliosOwnExamples(t *testing.T) {
	form := url.Values{
		"Digits": {"1234"}, "CallSid": {"CA1234567890ABCDE"}, "To": {"+18005551212"}, "Caller": {"+14158675309"},
		"From": {"+14158675309"}, "ReasonConferenceEnded": {"test"}, "Reason": {"Participant"},
	}
	changed := url.Values{"Digits": {"9999"}, "CallSid": {"CA1234567890ABCDE"}}
	const good = "vOEb5UThFn24KEfnOFLQY2AE5FY="

	tests := map[string]struct {
		token, address, signature string
		form                      url.Values
		want                      bool
	}{
		"genuine":                {"12345", "https://mycompany.com/myapp.php?foo=1&bar=2", good, form, true},
		"genuine, port included": {"12345", "https://mycompany.com:443/myapp.php?foo=1&bar=2", good, form, true},
		"fields in wrong order":  {"12345", "https://mycompany.com/myapp.php?foo=1&bar=2", "95+Bu0JVPi0r/SsESZCVf0dWAjw=", form, false},
		"another address":        {"12345", "https://mycompany.com/other?foo=1&bar=2", good, form, false},
		"another host":           {"12345", "https://evil.example/myapp.php?foo=1&bar=2", good, form, false},
		"changed fields":         {"12345", "https://mycompany.com/myapp.php?foo=1&bar=2", good, changed, false},
		"another token":          {"54321", "https://mycompany.com/myapp.php?foo=1&bar=2", good, form, false},
		"no signature":           {"12345", "https://mycompany.com/myapp.php?foo=1&bar=2", "", form, false},
		"no token configured":    {"", "https://mycompany.com/myapp.php?foo=1&bar=2", good, form, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			address, err := url.Parse(test.address)
			if err != nil {
				t.Fatal(err)
			}
			if got := twilio.NewVerifier(test.token).Verify(address, test.form, test.signature); got != test.want {
				t.Errorf("Verify() = %v, want %v", got, test.want)
			}
		})
	}
}
