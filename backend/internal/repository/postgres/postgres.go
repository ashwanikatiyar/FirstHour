// Package postgres keeps the permanent record in PostgreSQL. All SQL lives here.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"

	_ "github.com/lib/pq" // registers the driver

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
)

var errAddress = errors.New("the database address must look like postgres://user:password@host/name")

// DB is a pool of connections.
type DB struct{ pool *sql.DB }

// Open prepares a pool. It connects on first use, so a sleeping database does
// not keep the server from starting.
func Open(address string) (*DB, error) {
	prepared, err := prepare(address)
	if err != nil {
		return nil, err
	}
	pool, err := sql.Open("postgres", prepared)
	if err != nil {
		return nil, errAddress // the detail could contain the password
	}
	pool.SetMaxOpenConns(constants.DatabaseMaxConnections)
	pool.SetMaxIdleConns(constants.DatabaseMaxConnections)
	// An idle connection would keep a free database awake and use up its hours.
	pool.SetConnMaxIdleTime(constants.DatabaseIdleTime)
	return &DB{pool: pool}, nil
}

// prepare adjusts an address the way hosting companies hand it out.
func prepare(address string) (string, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" || !slices.Contains([]string{"postgres", "postgresql"}, parsed.Scheme) {
		return "", errAddress
	}
	options := parsed.Query()
	options.Del("channel_binding") // the driver does not know this option and would refuse to connect
	options.Set("binary_parameters", "yes")
	if !isLocal(parsed.Hostname()) {
		options.Set("sslmode", "verify-full") // "require" alone would accept any certificate
	}
	parsed.RawQuery = options.Encode()
	return parsed.String(), nil
}

func isLocal(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

// Name identifies the database in readiness checks.
func (d *DB) Name() string { return "database" }

// Check reports whether the database answers.
func (d *DB) Check(ctx context.Context) error { return d.pool.PingContext(ctx) }

// Close releases every connection.
func (d *DB) Close() error { return d.pool.Close() }

// inTransaction runs work so that all of it happens or none of it.
func (d *DB) inTransaction(ctx context.Context, work func(tx *sql.Tx) error) error {
	tx, err := d.pool.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	if err := work(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
