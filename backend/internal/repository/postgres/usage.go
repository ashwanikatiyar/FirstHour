package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
)

var _ service.UsageStore = (*DB)(nil)

// Reserve sets minutes aside for a call, unless that would pass a limit. A lock
// makes calls that arrive together take turns.
func (d *DB) Reserve(ctx context.Context, usage domain.Usage, limits domain.UsageLimits) (bool, error) {
	allowed := false
	err := d.inTransaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, lockUsage); err != nil {
			return fmt.Errorf("wait for other calls: %w", err)
		}
		var today, ever int
		if err := tx.QueryRowContext(ctx, `
			SELECT coalesce(sum(minutes) FILTER (WHERE day = $1), 0), coalesce(sum(minutes), 0)
			FROM call_usage`, usage.Day).Scan(&today, &ever); err != nil {
			return fmt.Errorf("count minutes: %w", err)
		}
		if allowed = limits.Allow(today, ever, usage.Minutes); !allowed {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO call_usage (call_id, day, minutes) VALUES ($1, $2, $3)`,
			string(usage.CallID), usage.Day, usage.Minutes); err != nil {
			return fmt.Errorf("save minutes: %w", err)
		}
		return nil
	})
	return allowed && err == nil, err
}

// Settle lowers what a call set aside to what it really used.
func (d *DB) Settle(ctx context.Context, callID domain.CallID, minutes int) error {
	if _, err := d.pool.ExecContext(ctx, `UPDATE call_usage SET minutes = least(minutes, $2) WHERE call_id = $1`,
		string(callID), minutes); err != nil {
		return fmt.Errorf("lower minutes: %w", err)
	}
	return nil
}
