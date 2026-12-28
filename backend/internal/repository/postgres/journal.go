package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
)

var _ service.Journal = (*DB)(nil)

// Record saves an event and what it changed. Recording the same event twice
// changes nothing.
func (d *DB) Record(ctx context.Context, e event.Event) error {
	envelope, err := mapper.EventToDTO(e)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(envelope.Payload)
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}
	return d.inTransaction(ctx, func(tx *sql.Tx) error {
		if err := apply(ctx, tx, e); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO search_events (search_id, sequence, type, occurred_at, payload)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			envelope.SearchID, envelope.Sequence, envelope.Type, envelope.OccurredAt, string(payload)); err != nil {
			return fmt.Errorf("save event: %w", err)
		}
		return nil
	})
}

// apply updates the tables that show the current state.
func apply(ctx context.Context, tx *sql.Tx, e event.Event) error {
	var err error
	switch p := e.Payload.(type) {
	case event.SearchStarted:
		last := p.Search.LastTrusted
		_, err = tx.ExecContext(ctx, `
			INSERT INTO searches (id, subject_name, subject_appearance, is_drill,
				last_seen_place, last_seen_lat, last_seen_lng, last_seen_at, started_at, profile, wearing)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT DO NOTHING`,
			string(e.SearchID), p.Search.Subject.Name, p.Search.Subject.Appearance, p.Search.IsDrill,
			last.Place, last.Point.Latitude, last.Point.Longitude, last.At, p.Search.StartedAt,
			string(p.Search.Profile), p.Search.Wearing)
	case event.SearchClosed:
		_, err = tx.ExecContext(ctx, `UPDATE searches SET closed_at = $2 WHERE id = $1 AND closed_at IS NULL`, string(e.SearchID), e.OccurredAt)
	case event.CallStarted:
		_, err = tx.ExecContext(ctx, `INSERT INTO calls (id, search_id, started_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			string(p.CallID), string(e.SearchID), e.OccurredAt)
	case event.CallEnded:
		_, err = tx.ExecContext(ctx, `UPDATE calls SET ended_at = $2 WHERE id = $1 AND ended_at IS NULL`, string(p.CallID), e.OccurredAt)
	case event.SightingScored:
		err = saveSighting(ctx, tx, p)
	case event.SightingNotFound:
		_, err = tx.ExecContext(ctx, `UPDATE sightings SET verdict = $2 WHERE id = $1`, string(p.Sighting.ID), string(domain.VerdictNotFound))
	}
	if err != nil {
		return fmt.Errorf("apply %s: %w", e.Payload.EventType(), err)
	}
	return nil
}

func saveSighting(ctx context.Context, tx *sql.Tx, p event.SightingScored) error {
	s := p.Sighting
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sightings (id, search_id, call_id, place, lat, lng, direction, seen_at, reported_at, score, verdict)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET call_id = excluded.call_id, direction = excluded.direction, seen_at = excluded.seen_at,
			score = excluded.score, verdict = excluded.verdict`,
		string(s.ID), string(s.SearchID), string(s.CallID), s.Place, s.Point.Latitude, s.Point.Longitude,
		s.Direction, s.SeenAt, s.ReportedAt, p.Assessment.Score, string(p.Assessment.Verdict)); err != nil {
		return err
	}
	if p.Assessment.Verdict != domain.VerdictConfirmed {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE searches SET found = true WHERE id = $1`, string(s.SearchID)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE searches SET last_seen_place = $2, last_seen_lat = $3, last_seen_lng = $4, last_seen_at = $5
		WHERE id = $1 AND last_seen_at < $5`,
		string(s.SearchID), s.Place, s.Point.Latitude, s.Point.Longitude, s.SeenAt)
	return err
}

// DeleteOld removes searches that started before a time, with everything that
// belongs to them.
func (d *DB) DeleteOld(ctx context.Context, drillsBefore, searchesBefore time.Time) (int64, error) {
	result, err := d.pool.ExecContext(ctx, `
		DELETE FROM searches WHERE started_at < CASE WHEN is_drill THEN $1::timestamptz ELSE $2::timestamptz END`,
		drillsBefore, searchesBefore)
	if err != nil {
		return 0, fmt.Errorf("delete old searches: %w", err)
	}
	return result.RowsAffected()
}
