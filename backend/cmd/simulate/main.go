// Command simulate plays a practice search with simulated calls and prints what
// happens. It needs no accounts, no network and no phone.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/simulation"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "simulate:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Println("Practice drill. Every person and place is fictional. It plays in real time, for about a minute and a half.")
	log := logger.New(os.Stderr, max(cfg.App.LogLevel, slog.LevelWarn), false)
	return simulation.Run(ctx, cfg, log, simulation.Everyone(), func(m simulation.Moment) {
		if m.Spoken {
			fmt.Printf("%5.1fs  %-28s %s\n", m.At.Seconds(), m.Who, m.What)
		} else {
			fmt.Printf("%5.1fs  >> %s\n", m.At.Seconds(), m.What)
		}
	})
}
