package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/community"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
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
