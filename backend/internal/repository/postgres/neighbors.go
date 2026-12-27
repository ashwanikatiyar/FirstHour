package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/sealer"
)

var _ service.NeighborStore = (*Neighbors)(nil)

var errStoredPhone = errors.New("a stored phone number is not valid")

// Neighbors keeps the list of people who agreed to be called. Their numbers are
// encrypted, and found again by a keyed hash, so the database alone gives nobody
// away.
type Neighbors struct {
	db     *DB
	sealer *sealer.Sealer
}

// NewNeighbors builds the list on an open database.
func NewNeighbors(db *DB, sealer *sealer.Sealer) *Neighbors {
	return &Neighbors{db: db, sealer: sealer}
}

const neighborColumns = `id, phone, language, near, consent_version, consented_at`

// SaveNeighbor adds somebody, or replaces whoever has the same phone.
func (n *Neighbors) SaveNeighbor(ctx context.Context, neighbor domain.Neighbor) error {
	number := neighbor.Phone.E164()
	if _, err := n.db.pool.ExecContext(ctx, `
		INSERT INTO neighbors (id, phone, phone_key, language, near, consent_version, consented_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (phone_key) DO UPDATE SET id = excluded.id, phone = excluded.phone, language = excluded.language,
			near = excluded.near, consent_version = excluded.consent_version, consented_at = excluded.consented_at`,
		string(neighbor.ID), n.sealer.Seal(number), n.sealer.Key(number), string(neighbor.Language), string(neighbor.Near),
		neighbor.Consent.Version, neighbor.Consent.At); err != nil {
		return fmt.Errorf("save neighbor: %w", err)
	}
	return nil
}

// Neighbors returns everybody on the list.
func (n *Neighbors) Neighbors(ctx context.Context) ([]domain.Neighbor, error) {
	rows, err := n.db.pool.QueryContext(ctx, `SELECT `+neighborColumns+` FROM neighbors ORDER BY consented_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list neighbors: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var neighbors []domain.Neighbor
	for rows.Next() {
		neighbor, err := n.read(rows)
		if err != nil {
			return nil, err
		}
		neighbors = append(neighbors, neighbor)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list neighbors: %w", err)
	}
	return neighbors, nil
}

// NeighborByPhone finds somebody by their number.
func (n *Neighbors) NeighborByPhone(ctx context.Context, phone domain.PhoneNumber) (domain.Neighbor, bool, error) {
	neighbor, err := n.read(n.db.pool.QueryRowContext(ctx,
		`SELECT `+neighborColumns+` FROM neighbors WHERE phone_key = $1`, n.sealer.Key(phone.E164())))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Neighbor{}, false, nil
	}
	return neighbor, err == nil, err
}

// DeleteNeighbor takes somebody off the list, together with their consent.
func (n *Neighbors) DeleteNeighbor(ctx context.Context, id domain.NeighborID) (bool, error) {
	result, err := n.db.pool.ExecContext(ctx, `DELETE FROM neighbors WHERE id = $1`, string(id))
	if err != nil {
		return false, fmt.Errorf("delete neighbor: %w", err)
	}
	deleted, err := result.RowsAffected()
	return deleted > 0, err
}

func (n *Neighbors) read(row interface{ Scan(into ...any) error }) (domain.Neighbor, error) {
	var neighbor domain.Neighbor
	var sealed []byte
	if err := row.Scan(&neighbor.ID, &sealed, &neighbor.Language, &neighbor.Near, &neighbor.Consent.Version, &neighbor.Consent.At); err != nil {
		return domain.Neighbor{}, fmt.Errorf("read neighbor: %w", err)
	}
	number, err := n.sealer.Open(sealed)
	if err != nil {
		return domain.Neighbor{}, fmt.Errorf("read neighbor %s: %w", neighbor.ID, err)
	}
	phone, valid := domain.ParsePhoneNumber(number)
	if !valid {
		return domain.Neighbor{}, fmt.Errorf("read neighbor %s: %w", neighbor.ID, errStoredPhone)
	}
	neighbor.Phone = phone
	return neighbor, nil
}
