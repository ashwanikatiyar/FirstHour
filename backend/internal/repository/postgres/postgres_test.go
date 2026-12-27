package postgres_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres/pgtest"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/sealer"
	"github.com/ashwanikatiyar/FirstHour/backend/migrations"
)

// open returns an up-to-date database, and a plain connection to look inside.
func open(t *testing.T) (*postgres.DB, *sql.DB) {
	t.Helper()
	address := pgtest.New(t)
	db, err := postgres.Open(address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Migrate(t.Context(), migrations.Files); err != nil {
		t.Fatal(err)
	}
	inside, err := sql.Open("postgres", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inside.Close() })
	return db, inside
}

func count(t *testing.T, inside *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := inside.QueryRowContext(t.Context(), query).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestOpenAcceptsWhatHostingCompaniesGive(t *testing.T) {
	db, err := postgres.Open(pgtest.New(t) + "&channel_binding=require")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Check(t.Context()); err != nil {
		t.Errorf("Check() error = %v", err)
	}
}

func TestOpenNeverRepeatsABadAddress(t *testing.T) {
	for _, address := range []string{"mysql://user:secret@host/db", "secret", "postgres://user:secret@:5432/db", "postgres://user:secret@ho st/db"} {
		if _, err := postgres.Open(address); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("Open() error = %v", err)
		}
	}
}

func TestMigrationsRunOnceEvenIfStartedTogether(t *testing.T) {
	db, err := postgres.Open(pgtest.New(t))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var applied atomic.Int32
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			names, err := db.Migrate(t.Context(), migrations.Files)
			if err != nil {
				t.Errorf("Migrate() error = %v", err)
			}
			applied.Add(int32(len(names))) //nolint:gosec // a handful of files
		})
	}
	group.Wait()
	files, err := fs.Glob(migrations.Files, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if int(applied.Load()) != len(files) {
		t.Errorf("%d migrations were applied, want each of the %d once", applied.Load(), len(files))
	}

	broken := fstest.MapFS{"9001_good.sql": {Data: []byte("CREATE TABLE extra (id int)")}, "9002_bad.sql": {Data: []byte("CREATE nonsense")}}
	if _, err := db.Migrate(t.Context(), broken); err == nil {
		t.Fatal("a broken migration was accepted")
	}
	fixed := fstest.MapFS{"9001_good.sql": broken["9001_good.sql"]}
	if names, err := db.Migrate(t.Context(), fixed); err != nil || len(names) != 1 {
		t.Errorf("a failed run left something behind: %v, %v", names, err)
	}
}

func TestMinutesCannotPassTheLimitInTheDatabase(t *testing.T) {
	db, _ := open(t)
	today := domain.DayOf(time.Now())
	limits := domain.UsageLimits{Daily: 20, Total: 24}
	var taken atomic.Int32
	var callers sync.WaitGroup
	for i := range 20 {
		callers.Go(func() {
			ok, err := db.Reserve(t.Context(), domain.Usage{CallID: domain.CallID(fmt.Sprint("call_", i)), Day: today, Minutes: 5}, limits)
			if err != nil {
				t.Errorf("Reserve() error = %v", err)
			}
			if ok {
				taken.Add(1)
			}
		})
	}
	callers.Wait()
	if taken.Load() != 4 {
		t.Fatalf("%d calls were taken, want 4", taken.Load())
	}

	for i := range 20 { // every call lasted one minute, and a late report says more
		for _, minutes := range []int{1, 9} {
			if err := db.Settle(t.Context(), domain.CallID(fmt.Sprint("call_", i)), minutes); err != nil {
				t.Fatal(err)
			}
		}
	}
	reserve := func(id domain.CallID, day time.Time, minutes int) bool {
		ok, err := db.Reserve(t.Context(), domain.Usage{CallID: id, Day: day, Minutes: minutes}, limits)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !reserve("a", today, 16) || reserve("b", today, 1) {
		t.Error("want exactly the 16 minutes left today")
	}
	if tomorrow := today.AddDate(0, 0, 1); !reserve("c", tomorrow, 4) || reserve("d", tomorrow, 1) {
		t.Error("want exactly the 4 minutes left in total")
	}
}

func TestTheRecordHoldsAWholeSearch(t *testing.T) {
	db, inside := open(t)
	started := time.Now().Truncate(time.Millisecond)
	search := drill.Walter(started)
	search.ID = "srch_1"
	sighting := domain.Sighting{
		ID: "sight_1", SearchID: "srch_1", CallID: "call_1", Place: "the park gate", Point: drill.Offset(700, 150),
		SeenAt: started.Add(-time.Minute), Direction: "north", ReportedAt: started,
	}
	redirect := domain.Redirect{ID: "rdir_1", SearchID: "srch_1", SightingID: "sight_1", CallID: "call_2", Place: "the park gate", OrderedAt: started}
	payloads := []event.Payload{
		event.SearchStarted{Search: search},
		event.CallStarted{CallID: "call_1"},
		event.SearcherAvailable{Searcher: domain.Searcher{CallID: "call_2"}},
		event.SightingReported{Sighting: sighting},
		event.SightingScored{Sighting: sighting, Assessment: domain.Assessment{
			Score: 100, Verdict: domain.VerdictConfirmed, Reasons: []domain.Reason{{Code: domain.ReasonRecent, Points: 15}},
		}},
		event.RedirectOrdered{Redirect: redirect},
		event.RedirectSpoken{Redirect: redirect, StartedAt: started.Add(1500 * time.Millisecond)},
		event.RedirectUndelivered{Redirect: redirect, Reason: event.UndeliveredExpired},
		event.PlaceEmpty{CallID: "call_2", Redirect: redirect},
		event.SightingNotFound{Sighting: sighting, By: "call_2"},
		event.CallEnded{CallID: "call_1"},
		event.SearchClosed{},
	}
	for range 2 { // the second time must change nothing
		for i, payload := range payloads {
			e := event.Event{SearchID: "srch_1", Sequence: int64(i + 1), OccurredAt: started.Add(time.Duration(i) * time.Second), Payload: payload}
			if err := db.Record(t.Context(), e); err != nil {
				t.Fatalf("Record(%s) error = %v", payload.EventType(), err)
			}
		}
	}

	if got := count(t, inside, `SELECT count(*) FROM search_events`); got != len(payloads) {
		t.Errorf("%d events were kept, want %d", got, len(payloads))
	}
	if count(t, inside, `SELECT count(*) FROM searches WHERE last_seen_place = 'the park gate'`) != 1 {
		t.Error("a confirmed sighting did not move the last known place")
	}
	if count(t, inside, `SELECT count(*) FROM calls WHERE ended_at > started_at`) != 1 {
		t.Error("the end of the call is missing")
	}
	if count(t, inside, `SELECT count(*) FROM sightings WHERE verdict = 'not_found'`) != 1 {
		t.Error("the withdrawn sighting still counts")
	}
	var raw string
	if err := inside.QueryRowContext(t.Context(), `SELECT payload FROM search_events WHERE type = 'redirect.spoken'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var spoken struct {
		WaitedMS int64 `json:"waited_ms"`
	}
	if err := json.Unmarshal([]byte(raw), &spoken); err != nil || spoken.WaitedMS != 1500 {
		t.Errorf("redirect.spoken = %s", raw)
	}

	if _, err := db.Reserve(t.Context(), domain.Usage{CallID: "call_1", Day: domain.DayOf(started), Minutes: 5}, domain.UsageLimits{Daily: 9, Total: 9}); err != nil {
		t.Fatal(err)
	}
	if deleted, err := db.DeleteOld(t.Context(), started, started.Add(time.Hour)); err != nil || deleted != 0 {
		t.Errorf("DeleteOld() = %d, %v, want nothing that new", deleted, err)
	}
	if deleted, err := db.DeleteOld(t.Context(), started.Add(time.Second), time.Time{}); err != nil || deleted != 1 {
		t.Errorf("DeleteOld() = %d, %v, want 1", deleted, err)
	}
	for _, table := range []string{"searches", "calls", "sightings", "search_events"} {
		if left := count(t, inside, `SELECT count(*) FROM `+table); left != 0 {
			t.Errorf("%d rows are left in %s", left, table)
		}
	}
	if count(t, inside, `SELECT count(*) FROM call_usage`) != 1 {
		t.Error("deleting a drill also deleted its call minutes")
	}
}

func TestNeighborsAreKeptWithoutReadableNumbers(t *testing.T) {
	db, inside := open(t)
	key, err := sealer.New(sealer.NewSecret())
	if err != nil {
		t.Fatal(err)
	}
	neighbors := postgres.NewNeighbors(db, key)
	phone, _ := domain.ParsePhoneNumber("+18165550121")
	agreed := domain.Consent{Version: "2027-01", At: time.Now().Truncate(time.Millisecond)}
	ana := domain.Neighbor{ID: "nbor_1", Phone: phone, Language: domain.Spanish, Near: "library", Consent: agreed}
	moved := ana
	moved.ID, moved.Near = "nbor_2", "station"
	for _, neighbor := range []domain.Neighbor{ana, moved} { // the same phone signs up twice
		if err := neighbors.SaveNeighbor(t.Context(), neighbor); err != nil {
			t.Fatal(err)
		}
	}
	all, err := neighbors.Neighbors(t.Context())
	if err != nil || len(all) != 1 {
		t.Fatalf("Neighbors() = %v, %v, want one", all, err)
	}
	found, known, err := neighbors.NeighborByPhone(t.Context(), phone)
	if err != nil || !known || found.ID != "nbor_2" || found.Near != "station" || found.Phone != phone || !found.Consent.At.Equal(agreed.At) {
		t.Errorf("found %+v, %v, %v", found, known, err)
	}
	if count(t, inside, `SELECT count(*) FROM neighbors WHERE position('5550121' in encode(phone, 'escape')) > 0`) != 0 {
		t.Error("the number can be read in the database")
	}
	if left, err := neighbors.DeleteNeighbor(t.Context(), "nbor_2"); err != nil || !left {
		t.Errorf("DeleteNeighbor() = %v, %v", left, err)
	}
	if _, known, err := neighbors.NeighborByPhone(t.Context(), phone); err != nil || known {
		t.Errorf("still on the list after leaving: %v, %v", known, err)
	}
}
