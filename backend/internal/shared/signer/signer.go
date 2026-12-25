// Package signer makes tokens that prove what they say and stop working at a set
// time. They are signed but not secret: anyone can read what is inside.
package signer

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

const (
	keyBytes  = 32
	separator = "."
	// aliasPrefix keeps an alias from ever being valid as a signature.
	aliasPrefix = "alias\x00"
)

// Signer signs and checks tokens with one key.
type Signer struct{ key []byte }

// New returns a signer with a fresh random key. Its tokens stop working when the
// process ends, which suits things that also live only in memory.
func New() *Signer {
	key := make([]byte, keyBytes)
	_, _ = rand.Read(key) // crypto/rand.Read never returns an error
	return &Signer{key: key}
}

// Sign returns a token for subject, which must not contain a dot.
func (s *Signer) Sign(subject string, expires time.Time) string {
	content := subject + separator + strconv.FormatInt(expires.Unix(), 10)
	return content + separator + base64.RawURLEncoding.EncodeToString(s.mac(content))
}

// Verify reports whether token was signed here for subject and still works.
func (s *Signer) Verify(token, subject string, now time.Time) bool {
	content, signature := cutLast(token)
	signed, expiry := cutLast(content)
	given, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || !hmac.Equal(given, s.mac(content)) || signed != subject {
		return false
	}
	seconds, err := strconv.ParseInt(expiry, 10, 64)
	return err == nil && now.Before(time.Unix(seconds, 0))
}

// Alias returns a name for a value that is always the same here and cannot be
// turned back into the value.
func (s *Signer) Alias(value string) string {
	return base64.RawURLEncoding.EncodeToString(s.mac(aliasPrefix + value))
}

func (s *Signer) mac(content string) []byte {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(content))
	return mac.Sum(nil)
}

func cutLast(text string) (before, after string) {
	if i := strings.LastIndex(text, separator); i >= 0 {
		return text[:i], text[i+1:]
	}
	return text, ""
}
