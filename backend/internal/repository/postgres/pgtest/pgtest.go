// Package pgtest gives each test its own real database.
package pgtest

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// EnvAddress names the server that tests may create databases on. Tests that
// need a database are skipped without it; CI always sets it.
const EnvAddress = "TEST_DATABASE_URL"

// New creates an empty database, removed after the test, and returns its address.
func New(t *testing.T) string {
	t.Helper()
	server := os.Getenv(EnvAddress)
	if server == "" {
		t.Skip("set " + EnvAddress + " to run database tests")
	}
	admin, err := sql.Open("postgres", server)
	if err != nil {
		t.Fatal(err)
	}
	name := id.New("test")
	if _, err := admin.ExecContext(t.Context(), `CREATE DATABASE "`+name+`"`); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.ExecContext(context.Background(), `DROP DATABASE "`+name+`" WITH (FORCE)`); err != nil {
			t.Errorf("drop database: %v", err)
		}
		_ = admin.Close()
	})
	address, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	address.Path = "/" + name
	return address.String()
}
