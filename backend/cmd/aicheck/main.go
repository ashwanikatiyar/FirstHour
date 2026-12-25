// Command aicheck measures how well and how fast the chosen AI model understands
// callers. It makes about a dozen short requests.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/app"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/evaluation"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "aicheck:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}
	if !cfg.AI.APIKey.IsSet() {
		return errors.New("set AI_API_KEY and AI_MODEL first")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Println("Model:", cfg.AI.Model)
	var took []time.Duration
	passed := 0
	evaluation.Run(ctx, app.NewUnderstander(cfg.AI), cfg.Call.UnderstandTimeout, func(r evaluation.Result) {
		took = append(took, r.Took)
		mark := "FAIL"
		if len(r.Problems) == 0 {
			mark, passed = "ok  ", passed+1
		}
		fmt.Printf("%s %5.2fs  %-28s %s\n", mark, r.Took.Seconds(), r.Case.Name, r.Reply)
		if len(r.Problems) > 0 {
			fmt.Printf("               %s\n", strings.Join(r.Problems, "; "))
		}
	})
	slices.Sort(took)
	fmt.Printf("\n%d of %d understood. Middle %.2fs, slowest %.2fs. The goal is 1.5s.\n",
		passed, len(took), took[len(took)/2].Seconds(), took[len(took)-1].Seconds())
	return ctx.Err()
}
