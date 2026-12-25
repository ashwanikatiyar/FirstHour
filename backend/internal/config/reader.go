package config

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
)

// reader converts raw variables to typed values and collects every problem.
type reader struct {
	lookup   Lookup
	problems []error
}

func (r *reader) err() error { return errors.Join(r.problems...) }

func (r *reader) fail(name, reason string) {
	r.problems = append(r.problems, fmt.Errorf("setting %s %s", name, reason))
}

func (r *reader) text(name, fallback string) string {
	if value, ok := r.lookup(name); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func (r *reader) oneOf(name, fallback string, allowed ...string) string {
	value := r.text(name, fallback)
	if !slices.Contains(allowed, value) {
		r.fail(name, "must be one of: "+strings.Join(allowed, ", "))
	}
	return value
}

func (r *reader) integer(name string, fallback, low, high int) int {
	value, err := strconv.Atoi(r.text(name, strconv.Itoa(fallback)))
	if err != nil || value < low || value > high {
		r.fail(name, fmt.Sprintf("must be a whole number from %d to %d", low, high))
		return fallback
	}
	return value
}

func (r *reader) number(name string, fallback, low, high float64) float64 {
	value, err := strconv.ParseFloat(r.text(name, strconv.FormatFloat(fallback, 'f', -1, 64)), 64)
	if err != nil || !(value >= low && value <= high) { // written this way to refuse NaN too
		r.fail(name, fmt.Sprintf("must be a number from %g to %g", low, high))
		return fallback
	}
	return value
}

func (r *reader) duration(name, fallback string) time.Duration {
	value, err := time.ParseDuration(r.text(name, fallback))
	if err != nil || value <= 0 {
		r.fail(name, "must be a positive duration such as 10s")
		return 0
	}
	return value
}

func (r *reader) logLevel(name, fallback string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(r.text(name, fallback))); err != nil {
		r.fail(name, "must be one of: debug, info, warn, error")
	}
	return level
}
