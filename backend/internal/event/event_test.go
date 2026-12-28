package event_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

func newBus(w io.Writer, limit int) *event.MemoryBus {
	return event.NewMemoryBus(slog.New(slog.NewTextHandler(w, nil)), limit)
}

func publish(t *testing.T, bus event.Bus, search domain.SearchID, payload event.Payload) {
	t.Helper()
	if err := bus.Publish(t.Context(), search, payload); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
}

func TestEverySubscriberSeesTheSameOrderWithoutGaps(t *testing.T) {
	const publishers, each = 8, 50
	bus := newBus(io.Discard, publishers*each)
	defer bus.Close()
	first, second := bus.Subscribe("first"), bus.Subscribe("second")

	var wg sync.WaitGroup
	for range publishers {
		wg.Go(func() {
			for range each {
				_ = bus.Publish(t.Context(), "srch_1", event.CallStarted{})
			}
		})
	}
	wg.Wait()

	for _, subscription := range []event.Subscription{first, second} {
		for want := int64(1); want <= publishers*each; want++ {
			if got := <-subscription.Events(); got.Sequence != want {
				t.Fatalf("sequence = %d, want %d", got.Sequence, want)
			}
		}
	}
}

func TestResumeContinuesTheNumbersOfAnotherServer(t *testing.T) {
	bus := newBus(io.Discard, 10)
	defer bus.Close()
	all := bus.Subscribe("all")
	bus.Resume("srch_1", 41)
	bus.Resume("srch_1", 7) // numbers never go back
	publish(t, bus, "srch_1", event.CallStarted{})
	if got := <-all.Events(); got.Sequence != 42 {
		t.Errorf("sequence = %d, want 42", got.Sequence)
	}
}

func TestSequencesAreSeparatePerSearch(t *testing.T) {
	bus := newBus(io.Discard, 10)
	defer bus.Close()
	all := bus.Subscribe("all")

	publish(t, bus, "srch_1", event.CallStarted{})
	publish(t, bus, "srch_2", event.CallStarted{})
	publish(t, bus, "srch_1", event.CallEnded{})
	for _, want := range []int64{1, 1, 2} {
		if got := <-all.Events(); got.Sequence != want {
			t.Errorf("%s sequence = %d, want %d", got.SearchID, got.Sequence, want)
		}
	}
}

func TestSubscriberReceivesOnlyItsTypes(t *testing.T) {
	bus := newBus(io.Discard, 10)
	defer bus.Close()
	ended := bus.Subscribe("ended", event.TypeCallEnded)

	publish(t, bus, "srch_1", event.CallStarted{})
	publish(t, bus, "srch_1", event.CallEnded{CallID: "call_1"})
	if got := <-ended.Events(); got.Payload.EventType() != event.TypeCallEnded {
		t.Errorf("received %s", got.Payload.EventType())
	}
}

func TestSlowSubscriberNeverBlocksPublishing(t *testing.T) {
	var logs bytes.Buffer
	bus := newBus(&logs, 2)
	defer bus.Close()
	bus.Subscribe("slow map") // never read

	for range 20 {
		publish(t, bus, "srch_1", event.CallStarted{})
	}
	if !strings.Contains(logs.String(), "slow map") {
		t.Error("dropping events must be logged with the subscriber's name")
	}
}

func TestClosingStopsEverything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bus := newBus(io.Discard, 10)
		subscription := bus.Subscribe("one")
		bus.Close()
		subscription.Close() // closing twice is safe
		if _, open := <-subscription.Events(); open {
			t.Error("the channel should be closed")
		}
		if _, open := <-bus.Subscribe("late").Events(); open {
			t.Error("a late subscription should already be closed")
		}
		if err := bus.Publish(t.Context(), "srch_1", event.CallStarted{}); !errors.Is(err, event.ErrBusClosed) {
			t.Errorf("Publish() error = %v, want ErrBusClosed", err)
		}
	})
}

func TestConsumeSurvivesErrorsAndPanics(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var logs bytes.Buffer
		log := slog.New(slog.NewTextHandler(&logs, nil))
		bus := newBus(io.Discard, 10)
		defer bus.Close()

		var handled []domain.CallID
		ctx, stop := context.WithCancel(t.Context())
		go event.Consume(ctx, log, bus.Subscribe("worker"), func(ctx context.Context, e event.Event) error {
			call := e.Payload.(event.CallStarted).CallID
			handled = append(handled, call)
			switch call {
			case "bad":
				return errors.New("no such call")
			case "worse":
				panic("boom")
			}
			// Publishing from inside a handler must not deadlock.
			if call == "good" {
				return bus.Publish(ctx, e.SearchID, event.CallStarted{CallID: "last"})
			}
			return nil
		})
		for _, call := range []domain.CallID{"bad", "worse", "good"} {
			publish(t, bus, "srch_1", event.CallStarted{CallID: call})
		}
		synctest.Wait()
		stop()
		synctest.Wait()

		if len(handled) != 4 || handled[3] != "last" {
			t.Errorf("handled = %v", handled)
		}
		if !strings.Contains(logs.String(), "no such call") || !strings.Contains(logs.String(), "boom") {
			t.Error("failures must be logged")
		}
	})
}

func TestDrainDeliversWhatIsWaiting(t *testing.T) {
	bus := newBus(io.Discard, 100)
	subscription := bus.Subscribe("slow")
	for range 20 {
		if err := bus.Publish(t.Context(), "srch_1", event.SearchClosed{}); err != nil {
			t.Fatal(err)
		}
	}
	bus.Drain()
	if err := bus.Publish(t.Context(), "srch_1", event.SearchClosed{}); !errors.Is(err, event.ErrBusClosed) {
		t.Errorf("Publish() error = %v, want ErrBusClosed", err)
	}
	received := 0
	for range subscription.Events() {
		received++
	}
	if received != 20 {
		t.Errorf("received %d events, want 20", received)
	}
}
