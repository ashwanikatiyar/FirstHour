// Command migrate brings the database schema up to date. The server never does
// this by itself, so a schema change is always a deliberate step.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres"
	"github.com/ashwanikatiyar/FirstHour/backend/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run() (err error) {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}
	if !cfg.Database.Address.IsSet() {
		return errors.New("set DATABASE_URL first")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	db, err := postgres.Open(cfg.Database.Address.Reveal())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	applied, err := db.Migrate(ctx, migrations.Files)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Println("The database is up to date.")
	}
	for _, name := range applied {
		fmt.Println("Applied", name)
	}
	return nil
}
