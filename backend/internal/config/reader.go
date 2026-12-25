package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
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

func (r *reader) boolean(name string, fallback bool) bool {
	value, err := strconv.ParseBool(r.text(name, strconv.FormatBool(fallback)))
	if err != nil {
		r.fail(name, "must be true or false")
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

// address reads an optional https address without a path.
func (r *reader) address(name string) *url.URL {
	value := r.text(name, "")
	if value == "" {
		return nil
	}
	address, err := url.Parse(strings.TrimSuffix(value, "/"))
	if err != nil || address.Scheme != "https" || address.Host == "" || address.Path != "" || address.RawQuery != "" || address.User != nil {
		r.fail(name, "must be an address such as https://firsthour.example, without a path")
		return nil
	}
	return address
}

// serviceAddress reads the address of a service this one sends a key to, so it
// must be encrypted unless it is on this machine.
func (r *reader) serviceAddress(name, fallback string) string {
	value := r.text(name, fallback)
	address, err := url.Parse(value)
	if err != nil || address.Hostname() == "" || address.User != nil ||
		(address.Scheme != "https" && !slices.Contains([]string{"localhost", "127.0.0.1"}, address.Hostname())) {
		r.fail(name, "must be an https address")
		return fallback
	}
	return value
}

func (r *reader) phoneNumber(name string) domain.PhoneNumber {
	numbers := r.phoneNumbers(name)
	if len(numbers) > 1 {
		r.fail(name, "must be a single phone number")
	}
	if len(numbers) == 0 {
		return domain.PhoneNumber{}
	}
	return numbers[0]
}

// phoneNumbers reads an optional list separated by commas.
func (r *reader) phoneNumbers(name string) []domain.PhoneNumber {
	value := r.text(name, "")
	if value == "" {
		return nil
	}
	var numbers []domain.PhoneNumber
	for text := range strings.SplitSeq(value, ",") {
		number, ok := domain.ParsePhoneNumber(strings.TrimSpace(text))
		if !ok {
			r.fail(name, "must use the international form, such as +18165550123")
			return nil
		}
		numbers = append(numbers, number)
	}
	return numbers
}

// together requires settings that only make sense as a group: all or none.
func (r *reader) together(purpose string, names ...string) {
	var missing []string
	for _, name := range names {
		if r.text(name, "") == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) == len(names) {
		return
	}
	for _, name := range missing {
		r.fail(name, "is needed for "+purpose)
	}
}

func (r *reader) logLevel(name, fallback string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(r.text(name, fallback))); err != nil {
		r.fail(name, "must be one of: debug, info, warn, error")
	}
	return level
}
