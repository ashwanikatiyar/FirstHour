package service_test

import (
	"io"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/memory"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
)

var origin = domain.Point{Latitude: 39.03, Longitude: -94.58}

func north(meters float64) domain.Point {
	return domain.Point{Latitude: origin.Latitude + meters/111_195, Longitude: origin.Longitude}
}

type fixture struct {
	t         *testing.T
	store     *memory.Store
	bus       *event.MemoryBus
	events    <-chan event.Event
	redirects *service.RedirectService
	sighting  domain.Sighting
}

// setUp prepares a search with one sighting 500 meters away and three
// searchers, named by how near they are.
func setUp(t *testing.T) *fixture {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, bus := memory.NewStore(), event.NewMemoryBus(log, 100)
	t.Cleanup(bus.Close)
	f := &fixture{
		t: t, store: store, bus: bus, events: bus.Subscribe("test").Events(),
		redirects: service.NewRedirectService(log, store, bus, 45*time.Second),
		sighting: domain.Sighting{
			ID: "sight_1", SearchID: "srch_1", CallID: "reporter", Place: "the park",
			Point: north(500), SeenAt: time.Now().Add(-time.Minute),
		},
	}
	f.must(store.SaveSearch(t.Context(), domain.Search{
		ID: "srch_1", LastTrusted: domain.Observation{Point: origin, At: time.Now().Add(-20 * time.Minute)},
	}))
	for id, distance := range map[domain.CallID]float64{"third": 2000, "nearest": 400, "second": 900, "reporter": 500} {
		f.must(store.AddSearcher(t.Context(), "srch_1", domain.Searcher{CallID: id, Position: north(distance)}))
	}
	f.must(store.SaveSighting(t.Context(), f.sighting, domain.Assessment{Verdict: domain.VerdictCheck}))
	return f
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

// ordered passes an event to the redirect service and returns the new orders.
func (f *fixture) ordered(payload event.Payload) []domain.Redirect {
	f.t.Helper()
	f.must(f.redirects.Handle(f.t.Context(), event.Event{SearchID: "srch_1", Payload: payload}))
	var orders []domain.Redirect
	for {
		synctest.Wait()
		select {
		case e := <-f.events:
			if p, ok := e.Payload.(event.RedirectOrdered); ok {
				orders = append(orders, p.Redirect)
			}
		default:
			return orders
		}
	}
}

func (f *fixture) scored(verdict domain.Verdict) event.SightingScored {
	return event.SightingScored{Sighting: f.sighting, Assessment: domain.Assessment{Verdict: verdict}}
}

func TestUnconfirmedSightingMovesOnlyTheNearest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		orders := f.ordered(f.scored(domain.VerdictCheck))
		if len(orders) != 1 || orders[0].CallID != "nearest" || orders[0].Confirmed {
			t.Errorf("orders = %+v", orders)
		}
	})
}

func TestWeakSightingsMoveNobody(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		for _, verdict := range []domain.Verdict{domain.VerdictStored, domain.VerdictRejected} {
			if orders := f.ordered(f.scored(verdict)); len(orders) != 0 {
				t.Errorf("%s moved %d people", verdict, len(orders))
			}
		}
	})
}

func TestConfirmedSightingTellsEveryoneButTheReporter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		orders := f.ordered(f.scored(domain.VerdictConfirmed))
		if len(orders) != 3 {
			t.Fatalf("%d people were told, want 3", len(orders))
		}
		for _, order := range orders {
			if order.CallID == "reporter" || !order.Confirmed {
				t.Errorf("unexpected order %+v", order)
			}
		}
	})
}

func TestSomeoneElseGoesWhenARedirectIsNotHeard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		orders := f.ordered(f.scored(domain.VerdictCheck))
		var sent []domain.CallID
		for len(orders) == 1 { // each person in turn fails to hear it
			sent = append(sent, orders[0].CallID)
			orders = f.ordered(event.RedirectUndelivered{Redirect: orders[0], Reason: event.UndeliveredCallEnded})
		}
		if len(sent) != 3 || sent[0] != "nearest" || sent[1] != "second" || sent[2] != "third" {
			t.Errorf("sent = %v", sent)
		}
	})
}

func TestOldNewsIsNotPassedOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		orders := f.ordered(f.scored(domain.VerdictCheck))
		f.must(f.store.SetLastTrusted(t.Context(), "srch_1", domain.Observation{Point: origin, At: time.Now()}))
		if next := f.ordered(event.RedirectUndelivered{Redirect: orders[0]}); len(next) != 0 {
			t.Errorf("someone was sent to an outdated place: %+v", next)
		}
	})
}

func TestAWaitingSightingGoesToTheNextPersonWhoOffers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		for _, id := range []domain.CallID{"nearest", "second", "third"} {
			f.must(f.store.RemoveSearcher(t.Context(), id))
		}
		if orders := f.ordered(f.scored(domain.VerdictCheck)); len(orders) != 0 {
			t.Fatalf("somebody was sent although nobody was free: %+v", orders)
		}
		offer := event.SearcherAvailable{Searcher: domain.Searcher{CallID: "late", Position: north(100)}}
		if orders := f.ordered(offer); len(orders) != 1 || orders[0].CallID != "late" {
			t.Fatalf("orders = %+v", orders)
		}
		if orders := f.ordered(offer); len(orders) != 0 {
			t.Errorf("the same person was sent twice: %+v", orders)
		}
	})
}

func TestSearcherWhoHangsUpIsNotSentAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		f.must(service.NewRosterService(f.store).Handle(t.Context(), event.Event{Payload: event.CallEnded{CallID: "nearest"}}))
		if orders := f.ordered(f.scored(domain.VerdictCheck)); len(orders) != 1 || orders[0].CallID != "second" {
			t.Errorf("orders = %+v", orders)
		}
	})
}
