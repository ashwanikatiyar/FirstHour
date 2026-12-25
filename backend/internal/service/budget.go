package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
)

// UsageStore counts call minutes.
type UsageStore interface {
	// Reserve sets minutes aside for a call, unless that would pass a limit. Two
	// calls at the same moment must never both take the last minutes.
	Reserve(ctx context.Context, usage domain.Usage, limits domain.UsageLimits) (bool, error)
	// Used returns the minutes counted on one day and ever.
	Used(ctx context.Context, day time.Time) (today, ever int, err error)
	// Settle lowers what a call set aside to what it really used. It never
	// raises it, so reports may arrive in any order and more than once.
	Settle(ctx context.Context, callID domain.CallID, minutes int) error
}

// BudgetService makes sure calls can never cost more than was planned.
type BudgetService struct {
	store   UsageStore
	enabled bool
	limits  domain.UsageLimits
	perCall time.Duration
}

// NewBudgetService builds the service. With enabled false, no call is taken or
// placed. PerCall is the longest a call can last.
func NewBudgetService(store UsageStore, enabled bool, limits domain.UsageLimits, perCall time.Duration) *BudgetService {
	return &BudgetService{store: store, enabled: enabled, limits: limits, perCall: perCall}
}

// Reserve sets aside the longest a call can last. If the count cannot be read,
// the call is refused: an unknown bill is worse than a missed call.
func (s *BudgetService) Reserve(ctx context.Context, callID domain.CallID) error {
	const message = "No calls are being taken right now."
	if !s.enabled {
		return apperror.New(apperror.CodeUnavailable, message)
	}
	usage := domain.Usage{CallID: callID, Day: domain.DayOf(time.Now()), Minutes: domain.BilledMinutes(s.perCall)}
	reserved, err := s.store.Reserve(ctx, usage, s.limits)
	if err != nil {
		return apperror.Wrap(err, apperror.CodeUnavailable, message)
	}
	if !reserved {
		return apperror.New(apperror.CodeUnavailable, message)
	}
	return nil
}

// Open reports whether a call would be taken now.
func (s *BudgetService) Open(ctx context.Context) (bool, error) {
	if !s.enabled {
		return false, nil
	}
	today, ever, err := s.store.Used(ctx, domain.DayOf(time.Now()))
	if err != nil {
		return false, fmt.Errorf("count minutes: %w", err)
	}
	return s.limits.Allow(today, ever, domain.BilledMinutes(s.perCall)), nil
}

// Settle records how long a call really lasted.
func (s *BudgetService) Settle(ctx context.Context, callID domain.CallID, lasted time.Duration) error {
	if err := s.store.Settle(ctx, callID, domain.BilledMinutes(lasted)); err != nil {
		return fmt.Errorf("settle minutes: %w", err)
	}
	return nil
}
