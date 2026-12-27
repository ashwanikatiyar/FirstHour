package service

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
)

// unusedCode picks one of count codes to type on a phone, starting at first.
// Every purpose has its own range, so a code can only ever mean one thing.
func unusedCode(first, count int64, used map[string]bool) (string, error) {
	for {
		offset, err := rand.Int(rand.Reader, big.NewInt(count))
		if err != nil {
			return "", fmt.Errorf("choose a code: %w", err)
		}
		if code := fmt.Sprintf(constants.PhoneCodeFormat, first+offset.Int64()); !used[code] {
			return code, nil
		}
	}
}
