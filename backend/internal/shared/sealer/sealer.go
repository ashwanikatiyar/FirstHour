// Package sealer encrypts small values, and makes keys to find them again
// without decrypting anything.
package sealer

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

const keyBytes = 32

// The two uses get different keys, so what is learned about one says nothing
// about the other.
const (
	purposeSeal = "firsthour seal v1"
	purposeFind = "firsthour find v1"
)

// Errors never contain the value or the secret.
var (
	ErrSecret  = errors.New("the secret must be 32 random bytes in base64")
	ErrCorrupt = errors.New("the sealed value cannot be opened with this secret")
)

// Sealer works with one secret.
type Sealer struct {
	box  cipher.AEAD
	find []byte
}

// New builds a sealer from 32 random bytes written in base64.
func New(secret string) (*Sealer, error) {
	raw, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(raw) != keyBytes {
		return nil, ErrSecret
	}
	seal, err := hkdf.Key(sha256.New, raw, nil, purposeSeal, keyBytes)
	if err != nil {
		return nil, fmt.Errorf("derive key: %w", err)
	}
	find, err := hkdf.Key(sha256.New, raw, nil, purposeFind, keyBytes)
	if err != nil {
		return nil, fmt.Errorf("derive key: %w", err)
	}
	block, err := aes.NewCipher(seal)
	if err != nil {
		return nil, fmt.Errorf("prepare cipher: %w", err)
	}
	box, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, fmt.Errorf("prepare cipher: %w", err)
	}
	return &Sealer{box: box, find: find}, nil
}

// Seal encrypts a value. The result differs every time, because the box chooses a
// random nonce itself.
func (s *Sealer) Seal(value string) []byte {
	return s.box.Seal(nil, nil, []byte(value), nil) //nolint:gosec // the nonce must be left out here
}

// Open decrypts a sealed value.
func (s *Sealer) Open(sealed []byte) (string, error) {
	value, err := s.box.Open(nil, nil, sealed, nil)
	if err != nil {
		return "", ErrCorrupt
	}
	return string(value), nil
}

// Key returns the same key for the same value, to look it up or to keep it
// unique. It cannot be turned back into the value without the secret.
func (s *Sealer) Key(value string) []byte {
	mac := hmac.New(sha256.New, s.find)
	mac.Write([]byte(value))
	return mac.Sum(nil)
}

// NewSecret makes a secret for New.
func NewSecret() string {
	raw := make([]byte, keyBytes)
	_, _ = rand.Read(raw) // crypto/rand.Read never returns an error
	return base64.StdEncoding.EncodeToString(raw)
}
