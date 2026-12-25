package config

import "log/slog"

const hidden = "(hidden)"

// Secret is a value that must never be printed. Reveal is the only way to read
// it, so every use is easy to find.
type Secret struct{ value string }

// NewSecret wraps a value.
func NewSecret(value string) Secret { return Secret{value} }

// Reveal returns the value itself.
func (s Secret) Reveal() string { return s.value }

// IsSet reports whether there is a value.
func (s Secret) IsSet() bool { return s.value != "" }

// String hides the value when it is printed.
func (s Secret) String() string { return hidden }

// GoString hides the value when it is printed for debugging.
func (s Secret) GoString() string { return hidden }

// LogValue hides the value in logs.
func (s Secret) LogValue() slog.Value { return slog.StringValue(hidden) }
