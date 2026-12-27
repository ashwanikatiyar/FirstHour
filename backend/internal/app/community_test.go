package app

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/community"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twiml"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/passphrase"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/sealer"
)

const familyPhrase = "yellow bicycle summer"

// inCommunity returns settings for a server that looks after the community in
// the example file.
func inCommunity(t *testing.T) map[string]string {
	t.Helper()
	content, err := os.ReadFile("../../../community.example.json")
	if err != nil {
		t.Fatal(err)
	}
	var file community.File
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields() // the example must not teach a wrong field
	if err := decoder.Decode(&file); err != nil {
		t.Fatal(err)
	}
	if file.People[0].PassphraseHash, err = passphrase.Hash(familyPhrase); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "community.json")
	if content, err = json.Marshal(file); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"COMMUNITY_FILE": path, "PHONE_KEY": sealer.NewSecret(), "CALL_DAILY_MINUTES": "100", "CALL_TOTAL_MINUTES": "100"}
}

// api calls the public API like the website does and decodes the answer.
func (w *world) api(method, path string, body, into any) int {
	w.t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		w.t.Fatal(err)
	}
	answer := w.ask(method, path, string(encoded), website)
	if err := json.Unmarshal(answer.body, into); err != nil {
		w.t.Fatal(err)
	}
	return answer.status
}

// signUp joins on the website and returns the code to call with.
func (w *world) signUp(near, language string) string {
	w.t.Helper()
	var signUp response.SignUp
	choice := map[string]string{"near": near, "language": language, "agreed_to": prompt.ConsentVersion}
	if status := w.api(http.MethodPost, "/api/v1/neighbors", choice, &signUp); status != http.StatusCreated || signUp.Number != "+18165550100" {
		w.t.Fatalf("status %d, %+v", status, signUp)
	}
	return signUp.Code
}

// types calls the number, enters a code, and returns what the caller hears.
func (w *world) types(sid, number, code string) string {
	w.t.Helper()
	form := url.Values{"CallSid": {sid}, "From": {number}}
	_, asked := w.webhook("/twilio/voice/inbound", form)
	if asked.Gather == nil {
		w.t.Fatalf("nobody asked for a code: %+v", asked)
	}
	form.Set("Digits", code)
	_, answer := w.webhook(strings.TrimPrefix(asked.Gather.Action, testPublic), form)
	if answer.Gather != nil {
		return answer.Gather.Say
	}
	return answer.Say
}

func TestNeighborsJoinAndLeaveFromTheirOwnPhone(t *testing.T) {
	w := startWorld(t, inCommunity(t))
	var shown response.Community
	if status := w.api(http.MethodGet, "/api/v1/community", nil, &shown); status != http.StatusOK || len(shown.Places) != 3 ||
		!strings.Contains(shown.Consent.Text, "AI voice") || !strings.Contains(shown.Consent.Text, "0000") {
		t.Fatalf("status %d, %+v", status, shown)
	}
	if text, _ := json.Marshal(shown); strings.Contains(string(text), "Walter") {
		t.Error("the page tells strangers who the community looks after")
	}

	code := w.signUp("library", "es")
	for i, step := range []struct{ number, code, want string }{
		{"", code, "hides its number"},
		{"+18165550121", "9999", "don't know that code"}, // or it is taken by chance
		{"+18165550121", code, "now a FirstHour neighbor"},
		{"+18165550122", code, "don't know that code"}, // it works once
		{"+18165550121", "0000", "not on our list any more"},
		{"+18165550121", "0000", "not on our list any more"}, // nobody is told whether it was
	} {
		if step.code == "9999" && code == "9999" {
			continue
		}
		if heard := w.types("CA-"+string(rune('a'+i)), step.number, step.code); !strings.Contains(heard, step.want) {
			t.Errorf("step %d: heard %q, want %q", i+1, heard, step.want)
		}
	}
}

func TestJoiningNeedsConsentAndAKnownPlace(t *testing.T) {
	w := startWorld(t, inCommunity(t))
	for name, choice := range map[string]map[string]string{
		"nothing agreed":   {"near": "library", "language": "en"},
		"an old text":      {"near": "library", "language": "en", "agreed_to": "2020-01"},
		"an unknown place": {"near": "moon", "language": "en", "agreed_to": prompt.ConsentVersion},
		"another language": {"near": "library", "language": "de", "agreed_to": prompt.ConsentVersion},
	} {
		var refused response.Error
		if status := w.api(http.MethodPost, "/api/v1/neighbors", choice, &refused); status != http.StatusBadRequest || len(refused.Error.Fields) != 1 {
			t.Errorf("%s: status %d, %+v", name, status, refused)
		}
	}
}

// The public demo must not collect anybody's phone number.
func TestADemoWithoutACommunityTakesNoSignUps(t *testing.T) {
	w := startWorld(t, nil)
	for method, path := range map[string]string{http.MethodGet: "/api/v1/community", http.MethodPost: "/api/v1/neighbors"} {
		var refused response.Error
		if status := w.api(method, path, map[string]string{}, &refused); status != http.StatusNotFound {
			t.Errorf("%s %s: status %d, want 404", method, path, status)
		}
	}
	if heard := w.types("CA-1", "+18165550121", "0000"); !strings.Contains(heard, "don't know that code") {
		t.Errorf("heard %q", heard)
	}
}

// nextCall returns the next call the server places and the ID it gave it.
func (w *world) nextCall() (number, callID string) {
	w.t.Helper()
	select {
	case form := <-w.dialed:
		var instructions twiml.Response
		if err := xml.Unmarshal([]byte(form.Get("Twiml")), &instructions); err != nil {
			w.t.Fatal(err)
		}
		return form.Get("To"), callIDFrom(w.t, instructions)
	case <-time.After(5 * time.Second):
		w.t.Fatal("nobody was called")
		return "", ""
	}
}

func (w *world) startSearch(changes map[string]any) (int, response.Search) {
	w.t.Helper()
	request := map[string]any{"person": "walter-h", "passphrase": familyPhrase, "last_seen": "park_gate", "minutes_ago": 20, "wearing": "a  blue cardigan"}
	maps.Copy(request, changes)
	var search response.Search
	return w.api(http.MethodPost, "/api/v1/searches", request, &search), search
}

const (
	librarian = "+18165550121" // lives by the library and speaks Spanish
	conductor = "+18165550122" // lives by the station, further away
)

func TestARealSearchCallsTheNeighborsNearestFirst(t *testing.T) {
	w := startWorld(t, inCommunity(t))
	w.types("CA-join-1", conductor, w.signUp("station", "en"))
	w.types("CA-join-2", librarian, w.signUp("library", "es"))

	status, search := w.startSearch(nil)
	if status != http.StatusCreated {
		t.Fatalf("status %d", status)
	}
	watching := w.watch(search.SearchID, search.ViewToken, 0)
	number, callID := w.nextCall()
	if number != librarian {
		t.Errorf("%s was called first, want the neighbor by the library", number)
	}
	first := w.openRelay("CA-to-"+librarian, callID)
	first.hears("Una familia no encuentra a Walter y pide ayuda. Lleva gafas y tiene el pelo blanco, a blue cardigan.")
	number, callID = w.nextCall()
	if number != conductor {
		t.Errorf("%s was called second, want the neighbor by the station", number)
	}
	second := w.openRelay("CA-to-"+conductor, callID)
	second.hears("Walter has white hair and glasses and a blue cardigan")

	// Somebody who missed the call and calls back needs no code.
	if _, back := w.webhook("/twilio/voice/inbound", url.Values{"CallSid": {"CA-back"}, "From": {librarian}}); back.Connect == nil {
		t.Errorf("a neighbor who calls back hears %+v", back)
	}
	// A relative who opens the page again comes back to the same search.
	if _, again := w.startSearch(nil); again.SearchID != search.SearchID {
		t.Error("a second search began for the same person")
	}

	first.says("Please never call me again.")
	first.hears("no volveremos a llamar")

	path := "/api/v1/searches/" + search.SearchID + "/close"
	if refused := w.ask(http.MethodPost, path, `{"token":"made up"}`, website); refused.status != http.StatusForbidden {
		t.Errorf("a stranger closed the search: status %d", refused.status)
	}
	if closed := w.ask(http.MethodPost, path, `{"token":"`+search.ViewToken+`"}`, website); closed.status != http.StatusNoContent {
		t.Fatalf("status %d", closed.status)
	}
	second.hears("The search for Walter is over")
	for {
		envelope, closed := watching.next()
		if closed != 0 {
			break
		}
		if envelope.Type == "line.spoken" || envelope.Type == "voice.changed" {
			t.Fatalf("%s was sent, but what people say in a real search is private", envelope.Type)
		}
	}

	// The librarian is off the list, so the next search calls only one person.
	if status, next := w.startSearch(nil); status != http.StatusCreated || next.SearchID == search.SearchID {
		t.Fatalf("status %d, search %s", status, next.SearchID)
	}
	if number, _ := w.nextCall(); number != conductor {
		t.Errorf("%s was called although they asked us not to", number)
	}
	select {
	case form := <-w.dialed:
		t.Errorf("%s was called as well", form.Get("To"))
	case <-time.After(1500 * time.Millisecond):
	}
}

// A stranger must not be able to send a neighborhood after somebody.
func TestOnlyTheFamilyCanStartASearch(t *testing.T) {
	w := startWorld(t, inCommunity(t))
	w.types("CA-join", conductor, w.signUp("station", "en"))
	for name, test := range map[string]struct {
		change map[string]any
		want   int
	}{
		"wrong passphrase": {map[string]any{"passphrase": "yellow bicycle winter"}, http.StatusForbidden},
		"unknown person":   {map[string]any{"person": "somebody"}, http.StatusForbidden},
		"no clothes":       {map[string]any{"wearing": " "}, http.StatusBadRequest},
		"unknown place":    {map[string]any{"last_seen": "moon"}, http.StatusBadRequest},
	} {
		if status, _ := w.startSearch(test.change); status != test.want {
			t.Errorf("%s: status %d, want %d", name, status, test.want)
		}
	}
	select {
	case <-w.dialed:
		t.Error("a neighbor was called")
	case <-time.After(100 * time.Millisecond):
	}
	if status, _ := w.startSearch(nil); status != http.StatusCreated {
		t.Errorf("the family was refused: status %d", status)
	}
	if status, _ := w.startSearch(nil); status != http.StatusTooManyRequests {
		t.Errorf("status %d after five tries, want 429", status)
	}
}

// Practice must never disturb people who agreed to real searches only.
func TestADrillNeverCallsTheNeighbors(t *testing.T) {
	w := startWorld(t, inCommunity(t))
	w.types("CA-join", conductor, w.signUp("station", "en"))
	callIDFrom(t, w.dial("CA-1", ""))
	select {
	case form := <-w.dialed:
		t.Errorf("%s was called for a drill", form.Get("To"))
	case <-time.After(300 * time.Millisecond):
	}
}
