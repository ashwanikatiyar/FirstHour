package simulation_test

import (
	"io"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/engine"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/memory"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/simulation"
)

// A judge calls in and reports a sighting. Simulated searchers must react to
// what the judge said, and go home after the judge hangs up.
func TestHelpersReactToARealCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg, err := config.Load(func(string) (string, bool) { return "", false })
		if err != nil {
			t.Fatal(err)
		}
		log, store := slog.New(slog.NewTextHandler(io.Discard, nil)), memory.NewStore()
		running := engine.New(cfg, log, store)
		stage := simulation.NewStage(log, running)
		running.Start(t.Context())
		events := running.Events().Subscribe("test")
		seen := map[event.Type]int{}
		var confirmedAt string
		done := make(chan struct{})
		go func() {
			defer close(done)
			for e := range events.Events() {
				seen[e.Payload.EventType()]++
				if p, ok := e.Payload.(event.SightingScored); ok && p.Assessment.Verdict == domain.VerdictConfirmed {
					confirmedAt = p.Sighting.Place
				}
			}
		}()
		publish := func(payload event.Payload) {
			t.Helper()
			if err := running.Events().Publish(t.Context(), "srch_1", payload); err != nil {
				t.Fatal(err)
			}
		}

		search := drill.Walter(time.Now())
		search.ID = "srch_1"
		if err := store.SaveSearch(t.Context(), search); err != nil {
			t.Fatal(err)
		}
		publish(event.SearchStarted{Search: search, Cast: domain.CastHelpers})
		time.Sleep(time.Minute)
		synctest.Wait()
		if seen[event.TypeCallStarted] != 0 {
			t.Error("helpers came before there was anybody to help")
		}

		publish(event.CallStarted{CallID: "judge"})
		time.Sleep(15 * time.Second)
		publish(event.SightingReported{Sighting: domain.Sighting{
			ID: "sight_1", SearchID: "srch_1", CallID: "judge", Place: "the church", Point: drill.Offset(-250, 420),
			SeenAt: time.Now().Add(-3 * time.Minute), Appearance: domain.MatchYes, Certainty: domain.CertaintySure, ReportedAt: time.Now(),
		}})
		time.Sleep(40 * time.Second)
		synctest.Wait()
		if confirmedAt != "the church" {
			t.Errorf("confirmed at %q, want where the judge saw him", confirmedAt)
		}

		publish(event.CallEnded{CallID: "judge"})
		time.Sleep(30 * time.Second)
		synctest.Wait()
		if seen[event.TypeCallStarted] != 3 || seen[event.TypeCallEnded] != 3 {
			t.Errorf("%d calls started and %d ended, want 3 and 3", seen[event.TypeCallStarted], seen[event.TypeCallEnded])
		}
		stage.Close()
		running.Stop()
		<-done
	})
}

func TestAStageThatClosesSendsEverybodyHome(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg, err := config.Load(func(string) (string, bool) { return "", false })
		if err != nil {
			t.Fatal(err)
		}
		log, store := slog.New(slog.NewTextHandler(io.Discard, nil)), memory.NewStore()
		running := engine.New(cfg, log, store)
		stage := simulation.NewStage(log, running)
		running.Start(t.Context())
		search := drill.Walter(time.Now())
		search.ID = "srch_1"
		started := event.SearchStarted{Search: search, Cast: domain.CastEveryone}
		if err := running.Events().Publish(t.Context(), "srch_1", started); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Second)
		stage.Close() // hangs, and fails the test, if somebody stays
		running.Stop()
	})
}
