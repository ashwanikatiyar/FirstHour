package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
)

var _ service.SearchArchive = (*DB)(nil)

// OpenSearches returns the searches for real people that began after a time and
// were never closed.
func (d *DB) OpenSearches(ctx context.Context, after time.Time) ([]domain.OpenSearch, error) {
	rows, err := d.pool.QueryContext(ctx, `
		SELECT id, profile, wearing, found, last_seen_place, last_seen_lat, last_seen_lng, last_seen_at, started_at,
			(SELECT coalesce(max(sequence), 0) FROM search_events WHERE search_id = searches.id)
		FROM searches
		WHERE NOT is_drill AND closed_at IS NULL AND started_at > $1
		ORDER BY started_at`, after)
	if err != nil {
		return nil, fmt.Errorf("list open searches: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var searches []domain.OpenSearch
	for rows.Next() {
		var s domain.OpenSearch
		last := &s.LastTrusted
		if err := rows.Scan(&s.ID, &s.Profile, &s.Wearing, &s.Found, &last.Place, &last.Point.Latitude, &last.Point.Longitude,
			&last.At, &s.StartedAt, &s.LastSequence); err != nil {
			return nil, fmt.Errorf("read open search: %w", err)
		}
		searches = append(searches, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list open searches: %w", err)
	}
	return searches, nil
}

// ClaimRecall allows the neighbors of a search to be called back, once in its
// life, and only while the person is still missing.
func (d *DB) ClaimRecall(ctx context.Context, id domain.SearchID) (bool, error) {
	result, err := d.pool.ExecContext(ctx, `
		UPDATE searches SET recalled_at = now()
		WHERE id = $1 AND recalled_at IS NULL AND closed_at IS NULL AND NOT found`, string(id))
	if err != nil {
		return false, fmt.Errorf("claim recall: %w", err)
	}
	claimed, err := result.RowsAffected()
	return claimed > 0, err
}
