package twilio

import (
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // Twilio signs with HMAC-SHA1, which is still safe for this use
	"crypto/subtle"
	"encoding/base64"
	"maps"
	"net"
	"net/url"
	"slices"
	"strings"
)

// Ports Twilio may include in, or leave out of, the address it signs.
var defaultPorts = map[string]string{"https": "443", "wss": "443", "http": "80", "ws": "80"}

// Verifier checks that a request was signed by Twilio with this account's token.
type Verifier struct{ authToken []byte }

// NewVerifier builds a verifier.
func NewVerifier(authToken string) *Verifier { return &Verifier{authToken: []byte(authToken)} }

// Verify reports whether signature belongs to a request for address with the
// given form fields. Address is the full public address, as Twilio called it.
func (v *Verifier) Verify(address *url.URL, form url.Values, signature string) bool {
	if len(v.authToken) == 0 || signature == "" {
		return false
	}
	valid := 0
	for _, candidate := range withAndWithoutPort(address) {
		valid |= subtle.ConstantTimeCompare([]byte(v.sign(candidate, form)), []byte(signature))
	}
	return valid == 1
}

func (v *Verifier) sign(address string, form url.Values) string {
	var signed strings.Builder
	signed.WriteString(address)
	for _, name := range slices.Sorted(maps.Keys(form)) {
		for _, value := range form[name] {
			signed.WriteString(name + value)
		}
	}
	mac := hmac.New(sha1.New, v.authToken)
	mac.Write([]byte(signed.String()))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func withAndWithoutPort(address *url.URL) []string {
	changed := *address
	if address.Port() != "" {
		changed.Host = address.Hostname()
	} else if port := defaultPorts[address.Scheme]; port != "" {
		changed.Host = net.JoinHostPort(address.Hostname(), port)
	}
	return []string{address.String(), changed.String()}
}
