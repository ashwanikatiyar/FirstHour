// Package passphrase stores passphrases so that they can be checked but not read.
package passphrase

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Shortest is how many characters a passphrase needs. Three ordinary words pass.
const Shortest = 12

const (
	scheme     = "pbkdf2-sha256"
	rounds     = 600_000 // what OWASP recommends for this scheme
	mostRounds = 10_000_000
	saltBytes  = 16
	keyBytes   = 32
	separator  = "$"
)

// ErrTooShort means a passphrase would be easy to guess.
var ErrTooShort = errors.New("a passphrase needs at least " + strconv.Itoa(Shortest) + " characters")

// Hash prepares a passphrase for storage.
func Hash(phrase string) (string, error) {
	phrase = tidy(phrase)
	if len([]rune(phrase)) < Shortest {
		return "", ErrTooShort
	}
	salt := make([]byte, saltBytes)
	_, _ = rand.Read(salt) // crypto/rand.Read never returns an error
	key, err := pbkdf2.Key(sha256.New, phrase, salt, rounds, keyBytes)
	if err != nil {
		return "", fmt.Errorf("hash passphrase: %w", err)
	}
	encode := base64.RawStdEncoding.EncodeToString
	return strings.Join([]string{scheme, strconv.Itoa(rounds), encode(salt), encode(key)}, separator), nil
}

// Matches reports whether phrase is the one that was hashed.
func Matches(hash, phrase string) bool {
	count, salt, want, valid := parse(hash)
	if !valid {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, tidy(phrase), salt, count, keyBytes)
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// Valid reports whether a hash can be used at all.
func Valid(hash string) bool {
	_, _, _, valid := parse(hash)
	return valid
}

func parse(hash string) (count int, salt, key []byte, valid bool) {
	parts := strings.Split(hash, separator)
	if len(parts) != 4 || parts[0] != scheme {
		return 0, nil, nil, false
	}
	count, countErr := strconv.Atoi(parts[1])
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[2])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[3])
	if errors.Join(countErr, saltErr, keyErr) != nil || count < 1 || count > mostRounds || len(key) != keyBytes {
		return 0, nil, nil, false
	}
	return count, salt, key, true
}

// tidy forgives what people under stress get wrong: capitals and extra spaces.
func tidy(phrase string) string { return strings.ToLower(strings.Join(strings.Fields(phrase), " ")) }
