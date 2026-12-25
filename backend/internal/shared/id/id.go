// Package id creates unique identifiers that sort by creation time.
package id

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/binary"
	"time"
)

const (
	timeBytes   = 6
	randomBytes = 9
)

// Letters and digits that are hard to confuse when read aloud or copied.
var encoding = base32.NewEncoding("0123456789abcdefghjkmnpqrstvwxyz").WithPadding(base32.NoPadding)

// New returns an identifier such as "req_06dk3v...". Identifiers with the same
// prefix sort in the order they were created, to the millisecond.
func New(prefix string) string {
	var stamp [8]byte
	binary.BigEndian.PutUint64(stamp[:], uint64(time.Now().UnixMilli())) //nolint:gosec // time after 1970 is never negative

	raw := make([]byte, timeBytes+randomBytes)
	copy(raw, stamp[len(stamp)-timeBytes:])
	_, _ = rand.Read(raw[timeBytes:]) // crypto/rand.Read never returns an error

	return prefix + "_" + encoding.EncodeToString(raw)
}
