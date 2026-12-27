package service_test

import (
	"context"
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
	for e, more := f.next(); more; e, more = f.next() {
		if p, ok := e.Payload.(event.RedirectOrdered); ok {
			orders = append(orders, p.Redirect)
		}
	}
	return orders
}

// next returns the next event, or false once there are no more.
func (f *fixture) next() (event.Event, bool) {
	synctest.Wait()
	select {
	case e := <-f.events:
		return e, true
	default:
		return event.Event{}, false
	}
}

func (f *fixture) scored(verdict domain.Verdict) event.SightingScored {
	return event.SightingScored{Sighting: f.sighting, Assessment: domain.Assessment{Verdict: verdict}}
}

func TestUnconfirmedSightingMovesOnlyTheNearest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		orders := f.ordered(f.scored(domain.VerdictCheck))
		if len(orders) != 1 || orders[0].CallID != "nearest" || orders[0].News != domain.NewsCheck {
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
		if len(orders) != 4 {
			t.Fatalf("%d orders, want 3 searchers told and the finder coached", len(orders))
		}
		for _, order := range orders {
			if (order.CallID == "reporter") != (order.News == domain.NewsCoach) || !order.News.Certain() {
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

func TestAnEmptyPlaceWithdrawsTheReport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		order := f.ordered(f.scored(domain.VerdictCheck))[0]
		sightings := service.NewSightingService(slog.New(slog.NewTextHandler(io.Discard, nil)), f.store, f.bus, domain.ScoringRules{})
		empty := event.Event{SearchID: "srch_1", Payload: event.PlaceEmpty{CallID: order.CallID, Redirect: order}}
		f.must(sightings.Handle(t.Context(), empty))
		f.must(sightings.Handle(t.Context(), empty)) // said twice

		withdrawn := 0
		for e, more := f.next(); more; e, more = f.next() {
			if e.Payload.EventType() == event.TypeSightingNotFound {
				withdrawn++
			}
		}
		usable, err := f.store.UsableSightings(t.Context(), "srch_1")
		f.must(err)
		wrong, err := f.store.NotFound(t.Context(), "srch_1", "reporter")
		f.must(err)
		if withdrawn != 1 || len(usable) != 0 || wrong != 1 {
			t.Errorf("withdrawn %d times, %d still usable, %d counted against the caller; want 1, 0, 1", withdrawn, len(usable), wrong)
		}
	})
}

func TestTheWitnessIsThankedOnceSomebodyIsFound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		f.must(f.store.RemoveSearcher(t.Context(), "reporter")) // this witness is not searching
		order := f.ordered(f.scored(domain.VerdictCheck))[0]
		found := f.sighting
		found.ID, found.CallID = "sight_2", order.CallID
		orders := f.ordered(event.SightingScored{Sighting: found, Assessment: domain.Assessment{Verdict: domain.VerdictConfirmed}})
		thanked := 0
		for _, o := range orders {
			if o.News == domain.NewsThanks {
				thanked++
				if o.CallID != "reporter" {
					t.Errorf("%s was thanked, want the witness", o.CallID)
				}
			}
		}
		if thanked != 1 || len(orders) != 4 { // the two other searchers are told as well, and the finder is coached
			t.Errorf("%d thanks in %d orders, want 1 in 4", thanked, len(orders))
		}
	})
}

// People answer questions about what they saw, and the AI model then reports it
// again. Nobody may be sent twice because of that.
func TestAddingDetailDoesNotSendAnybodyTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		rules := domain.ScoringRules{
			CheckAt: 50, ConfirmAt: 85, RecentWithin: 10 * time.Minute, MaxWalkingSpeed: 1.8, PlaceTolerance: 150,
			CorroborationDistance: 250, CorroborationWindow: 15 * time.Minute, StaleAfter: 45 * time.Minute, ClockTolerance: time.Minute,
		}
		sightings := service.NewSightingService(slog.New(slog.NewTextHandler(io.Discard, nil)), f.store, f.bus, rules)
		sent, scored := 0, 0
		say := func(id domain.SightingID, appearance domain.Match) {
			s := f.sighting
			s.ID, s.CallID, s.Appearance, s.Place, s.Point = id, "witness", appearance, "the church", north(-700)
			f.must(sightings.Handle(t.Context(), event.Event{SearchID: "srch_1", Payload: event.SightingReported{Sighting: s}}))
			for {
				e, more := f.next()
				if !more {
					return
				}
				if p, ok := e.Payload.(event.SightingScored); ok {
					scored++
					f.must(f.redirects.Handle(t.Context(), e))
					if p.Sighting.ID != "first" {
						t.Errorf("the report became %s, want the first one to be updated", p.Sighting.ID)
					}
				}
				if _, ok := e.Payload.(event.RedirectOrdered); ok {
					sent++
				}
			}
		}
		say("first", domain.MatchUnknown)
		say("second", domain.MatchYes)
		say("third", domain.MatchNo) // now they are unsure about the clothes
		say("fourth", domain.MatchYes)
		if sent != 1 || scored != 3 {
			t.Errorf("%d people were sent after %d verdicts, want 1 after 3 changes of mind", sent, scored)
		}
	})
}

// Until somebody reports the person, searchers look where they often go.
func TestSearchersStartWithUsualPlaces(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		f.must(f.store.SaveSearch(t.Context(), domain.Search{ID: "srch_2", Landmarks: []domain.Landmark{
			{Name: "the shop", Point: north(100)}, // near, but nowhere special
			{Name: "the library", Point: north(300), Usual: true},
			{Name: "the church", Point: north(700), Usual: true},
			{Name: "the lake", Point: north(5000), Usual: true}, // too far to walk
		}}))
		handle := func(payload event.Payload) (sent string) {
			f.must(f.redirects.Handle(t.Context(), event.Event{SearchID: "srch_2", Payload: payload}))
			for e, more := f.next(); more; e, more = f.next() {
				if p, ok := e.Payload.(event.RedirectOrdered); ok {
					sent += string(p.Redirect.CallID) + " to " + p.Redirect.Place + " " + string(p.Redirect.News)
				}
			}
			return sent
		}
		offer := func(id domain.CallID) event.Payload {
			return event.SearcherAvailable{Searcher: domain.Searcher{CallID: id, Position: origin}}
		}
		empty := func(id domain.CallID) event.Payload { return event.PlaceEmpty{CallID: id} }
		lost := func(id domain.CallID) event.Payload {
			orders, err := f.store.Redirects(t.Context(), "srch_2")
			f.must(err)
			for _, order := range orders {
				if order.CallID == id {
					return event.RedirectUndelivered{Redirect: order, Reason: event.UndeliveredCallEnded}
				}
			}
			t.Fatalf("%s was never sent anywhere", id)
			return nil
		}
		for i, step := range []struct {
			what func(domain.CallID) event.Payload
			who  domain.CallID
			want string
		}{
			{offer, "ana", "ana to the library look"},
			{offer, "ana", ""}, // says again that she is looking
			{offer, "ben", "ben to the church look"},
			{offer, "cem", ""}, // every place nearby is taken
			{empty, "ana", ""}, // still taken
			{lost, "ana", ""},  // the library was never looked at
			{offer, "dee", "dee to the library look"},
			{lost, "ben", ""}, // and neither was the church
			{empty, "dee", "dee to the church look"},
		} {
			if got := handle(step.what(step.who)); got != step.want {
				t.Fatalf("step %d: %q, want %q", i+1, got, step.want)
			}
		}
		f.must(f.store.SaveSearch(t.Context(), domain.Search{ID: "srch_2", Landmarks: []domain.Landmark{{Name: "the park", Point: origin, Usual: true}}}))
		f.must(f.store.SetLastTrusted(t.Context(), "srch_2", domain.Observation{Point: origin, At: time.Now()}))
		if got := handle(offer("eve")); got != "" {
			t.Errorf("%q, although the person was found", got)
		}
	})
}

// line is a phone account that may or may not be able to call the family.
type line struct {
	ready     bool
	cancelled int
}

func (l *line) PrepareFamily(context.Context, domain.CallID, domain.Search) (bool, error) {
	return l.ready, nil
}
func (l *line) CancelFamily(context.Context, domain.CallID) error { l.cancelled++; return nil }

func TestTheFamilyIsConnectedWithOneFinderAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := setUp(t)
		phone := &line{}
		families := service.NewFamilyService(slog.New(slog.NewTextHandler(io.Discard, nil)), f.store, phone, f.bus, time.Minute)
		handle := func(payload event.Payload) (offered []domain.Redirect) {
			f.must(families.Handle(t.Context(), event.Event{SearchID: "srch_1", Payload: payload}))
			for e, more := f.next(); more; e, more = f.next() {
				if p, ok := e.Payload.(event.RedirectOrdered); ok && p.Redirect.News == domain.NewsFamily {
					offered = append(offered, p.Redirect)
				}
			}
			return offered
		}
		coached := func(id domain.CallID) event.Payload {
			return event.RedirectSpoken{Redirect: domain.Redirect{SearchID: "srch_1", CallID: id, News: domain.NewsCoach}}
		}
		if got := handle(coached("ana")); len(got) != 0 {
			t.Fatal("a family was offered although the search has none")
		}
		search, err := f.store.Search(t.Context(), "srch_1")
		f.must(err)
		search.Family = &domain.Relative{Name: "Grace"}
		f.must(f.store.SaveSearch(t.Context(), search))
		if got := handle(coached("ana")); len(got) != 0 {
			t.Fatal("a family was offered although nobody could call them")
		}
		phone.ready = true
		first := handle(coached("ana"))
		if len(first) != 1 || first[0].CallID != "ana" {
			t.Fatalf("offered %+v, want Ana to be connected", first)
		}
		if got := handle(coached("ben")); len(got) != 0 {
			t.Error("a second finder was promised the same relative")
		}
		handle(event.RedirectUndelivered{Redirect: first[0]}) // Ana has hung up
		if got := handle(coached("ben")); len(got) != 1 || phone.cancelled != 1 {
			t.Errorf("offered %+v after %d cancelled calls, want Ben after 1", got, phone.cancelled)
		}
	})
}
