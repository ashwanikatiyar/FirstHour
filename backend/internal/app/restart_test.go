package app

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres/pgtest"
	"github.com/ashwanikatiyar/FirstHour/backend/migrations"
)

// onDisk returns the settings of a community whose database outlives a server.
func onDisk(t *testing.T) map[string]string {
	t.Helper()
	settings := inCommunity(t)
	settings["DATABASE_URL"] = pgtest.New(t)
	db, err := postgres.Open(settings["DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Migrate(t.Context(), migrations.Files); err != nil {
		t.Fatal(err)
	}
	return settings
}

func (w *world) nobodyIsCalled(within time.Duration) {
	w.t.Helper()
	select {
	case form := <-w.dialed:
		w.t.Errorf("%s was called", form.Get("To"))
	case <-time.After(within):
	}
}

func TestARealSearchGoesOnAfterARestart(t *testing.T) {
	settings := onDisk(t)
	const soon, never = 200 * time.Millisecond, time.Hour

	first := startWorld(t, settings)
	first.types("CA-join-1", conductor, first.signUp("station", "en"))
	first.types("CA-join-2", librarian, first.signUp("library", "en"))
	_, search := first.startSearch(nil)
	page := first.watch(search.SearchID, search.ViewToken, 0)
	first.nextCall()
	first.nextCall()
	last := page.waitFor("search.started").Sequence
	first.stop()
	for {
		if _, code := page.next(); code == constants.WatchInterrupted {
			break
		} else if code != 0 {
			t.Fatalf("the page was told %d, but the search is not over", code)
		}
	}

	// The family's page connects again, and the neighbors are called back.
	second := startWorld(t, settings, WithRecallAfter(soon))
	page = second.watch(search.SearchID, search.ViewToken, last)
	if again := page.waitFor("search.started"); again.Sequence <= last {
		t.Errorf("event %d came after event %d", again.Sequence, last)
	}
	number, callID := second.nextCall()
	if number != librarian {
		t.Errorf("%s was called back first, want the neighbor by the library", number)
	}
	second.openRelay("CA-to-"+number, callID).hears("Walter has white hair and glasses and a blue cardigan")
	if number, _ = second.nextCall(); number != conductor {
		t.Errorf("%s was called back second, want the neighbor by the station", number)
	}
	if status, same := second.startSearch(nil); status != http.StatusCreated || same.SearchID != search.SearchID {
		t.Errorf("status %d, search %s, want %s", status, same.SearchID, search.SearchID)
	}
	second.stop()

	// A server that keeps crashing must not keep calling people.
	third := startWorld(t, settings, WithRecallAfter(soon))
	third.nobodyIsCalled(5 * soon)
	closing := third.ask(http.MethodPost, "/api/v1/searches/"+search.SearchID+"/close", `{"token":"`+search.ViewToken+`"}`, website)
	if closing.status != http.StatusNoContent {
		t.Fatalf("status %d", closing.status)
	}
	third.stop()

	// What the family ended stays ended.
	fourth := startWorld(t, settings, WithRecallAfter(never))
	if _, code := fourth.watch(search.SearchID, search.ViewToken, 0).next(); code != constants.WatchEnded {
		t.Errorf("code %d, want the search to be over", code)
	}
	if _, next := fourth.startSearch(nil); next.SearchID == search.SearchID {
		t.Error("a closed search came back")
	}
}

func TestNobodyIsCalledBackAfterTheFamilyEndedTheSearchElsewhere(t *testing.T) {
	settings := onDisk(t)
	last := startWorld(t, settings)
	last.types("CA-join", conductor, last.signUp("station", "en"))
	_, search := last.startSearch(nil)
	last.watch(search.SearchID, search.ViewToken, 0).waitFor("search.started")
	last.nextCall()
	waitUntilKept(t, settings["DATABASE_URL"], search.SearchID)

	// A hosting company starts the new server while the last one still runs.
	next := startWorld(t, settings, WithRecallAfter(2*time.Second))
	page := next.watch(search.SearchID, search.ViewToken, 0)
	page.waitFor("search.started")
	last.ask(http.MethodPost, "/api/v1/searches/"+search.SearchID+"/close", `{"token":"`+search.ViewToken+`"}`, website)
	last.stop() // writes down everything that is waiting
	page.waitFor("search.closed")
	next.nobodyIsCalled(300 * time.Millisecond)
}

func TestNeighborsOnThePhoneAreNotCalledBack(t *testing.T) {
	settings := onDisk(t)
	first := startWorld(t, settings)
	first.types("CA-join-1", conductor, first.signUp("station", "en"))
	first.types("CA-join-2", librarian, first.signUp("library", "en"))
	_, search := first.startSearch(nil)
	first.nextCall()
	first.nextCall()
	first.stop()

	second := startWorld(t, settings, WithRecallAfter(time.Second))
	if _, back := second.webhook("/twilio/voice/inbound", url.Values{"CallSid": {"CA-back"}, "From": {librarian}}); back.Connect == nil {
		t.Fatalf("a neighbor who calls back hears %+v", back)
	}
	if number, _ := second.nextCall(); number != conductor {
		t.Errorf("%s was called while on the phone for search %s", number, search.SearchID)
	}
	second.nobodyIsCalled(1500 * time.Millisecond)
}

func waitUntilKept(t *testing.T, address, searchID string) {
	t.Helper()
	db, err := postgres.Open(address)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for range 100 {
		open, err := db.OpenSearches(t.Context(), time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		if len(open) == 1 && string(open[0].ID) == searchID {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the search was never written down")
}
