package domain

import (
	"log/slog"
	"regexp"
	"time"
)

// Direction says who placed a call.
type Direction string

// Directions of a call.
const (
	DirectionInbound  Direction = "inbound"
	DirectionOutbound Direction = "outbound"
)

// Call is one phone call in a search.
type Call struct {
	ID        CallID
	SearchID  SearchID
	Direction Direction
	// ProviderID is the phone company's own name for the call.
	ProviderID string
	Witness    WitnessID
	CreatedAt  time.Time
	// Neighbor, Language and Position are set for people from the list.
	Neighbor NeighborID
	Language Language
	Position *Point
	// FamilyCallID counts the minutes of the family's side. It is set once this
	// caller found the person and is about to be connected.
	FamilyCallID CallID
	FamilyJoined bool
}

// PhoneNumber is a number in international form, such as +18165550123. It hides
// itself when printed or logged; E164 is the only way to read it.
type PhoneNumber struct{ digits string }

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// ParsePhoneNumber checks a number written in international form. It returns no
// number at all for anything else.
func ParsePhoneNumber(text string) (PhoneNumber, bool) {
	if !e164.MatchString(text) {
		return PhoneNumber{}, false
	}
	return PhoneNumber{text}, true
}

// IsSet reports whether there is a number.
func (p PhoneNumber) IsSet() bool { return p.digits != "" }

// E164 returns the full number, for dialing only.
func (p PhoneNumber) E164() string { return p.digits }

// String hides all but the last two digits.
func (p PhoneNumber) String() string {
	const shown = 2
	if len(p.digits) <= shown {
		return "(none)"
	}
	return "…" + p.digits[len(p.digits)-shown:]
}

// GoString keeps the number hidden when a value is printed for debugging.
func (p PhoneNumber) GoString() string { return p.String() }

// LogValue keeps the number hidden in logs.
func (p PhoneNumber) LogValue() slog.Value { return slog.StringValue(p.String()) }
