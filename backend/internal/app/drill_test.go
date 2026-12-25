package app

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
)

const website = "http://localhost:3000"

// answer is a response that has been read completely.
type answer struct {
	status  int
	allowed string // the website a browser would let read it
	body    []byte
}

// ask sends an API request the way the drill page does.
func (w *world) ask(method, path, body, origin string) answer {
	w.t.Helper()
	request, err := http.NewRequestWithContext(w.t.Context(), method, "http://"+w.address+path, strings.NewReader(body))
	if err != nil {
		w.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", origin)
	got, err := client.Do(request)
	if err != nil {
		w.t.Fatal(err)
	}
	defer func() { _ = got.Body.Close() }()
	content, err := io.ReadAll(got.Body)
	if err != nil {
		w.t.Fatal(err)
	}
	return answer{status: got.StatusCode, allowed: got.Header.Get("Access-Control-Allow-Origin"), body: content}
}

func (w *world) startDrill(cast string) response.Drill {
	w.t.Helper()
	got := w.ask(http.MethodPost, "/api/v1/drills", `{"cast":"`+cast+`"}`, website)
	var drill response.Drill
	if err := json.Unmarshal(got.body, &drill); err != nil || got.status != http.StatusCreated || len(drill.Code) != 4 {
		w.t.Fatalf("status %d, drill %+v, %v", got.status, drill, err)
	}
	return drill
}

func TestDrillRequestsAreChecked(t *testing.T) {
	w := startWorld(t, nil)
	for body, want := range map[string]string{
		`{"cast":"aliens"}`:              "everyone, helpers or nobody",
		`{"cats":"everyone"}`:            "could not be read",
		`{"cast":"nobody"} trailing`:     "INVALID_INPUT",
		`{"cast":"` + big(20_000) + `"}`: "could not be read",
	} {
		got := w.ask(http.MethodPost, "/api/v1/drills", body, website)
		if got.status != http.StatusBadRequest || !strings.Contains(string(got.body), want) {
			t.Errorf("%.30s: status %d, %s", body, got.status, got.body)
		}
	}
}

func big(n int) string { return strings.Repeat("x", n) }

func TestOnlyTheWebsiteMayUseTheAPI(t *testing.T) {
	w := startWorld(t, nil)
	for origin, want := range map[string]string{website: website, "https://evil.example": ""} {
		if got := w.ask(http.MethodOptions, "/api/v1/drills", "", origin); got.allowed != want || got.status != http.StatusNoContent {
			t.Errorf("%s: status %d, allowed %q", origin, got.status, got.allowed)
		}
	}
}

func TestOneVisitorCannotStartEndlessDrills(t *testing.T) {
	w := startWorld(t, nil)
	refused := 0
	for range constants.DrillsPerVisitor + 2 {
		if w.ask(http.MethodPost, "/api/v1/drills", `{"cast":"nobody"}`, website).status == http.StatusTooManyRequests {
			refused++
		}
	}
	if refused != 2 {
		t.Errorf("%d drills were refused, want 2", refused)
	}
}

func TestThePageLearnsWhetherCallsAreTaken(t *testing.T) {
	for enabled, want := range map[string]bool{"true": true, "false": false} {
		var phone response.Phone
		got := startWorld(t, map[string]string{"CALLS_ENABLED": enabled}).ask(http.MethodGet, "/api/v1/phone", "", website)
		if err := json.Unmarshal(got.body, &phone); err != nil || phone.Number != "+18165550100" || phone.Open != want {
			t.Errorf("CALLS_ENABLED=%s: %+v, %v", enabled, phone, err)
		}
	}
}

func TestACodeLeadsToItsOwnDrill(t *testing.T) {
	w := startWorld(t, nil)
	mine := w.startDrill("nobody")
	wrong := "0000"
	for wrong == mine.Code {
		wrong = "0" + wrong[:2] + "7"
	}

	again := w.dial("CA-1", wrong)
	if again.Gather == nil || !strings.Contains(again.Gather.Say, "don't know that code") {
		t.Fatalf("after a wrong code: %+v", again)
	}
	w.openRelay("CA-1", callIDFrom(t, w.enter("CA-1", mine.Code, again))).hears("Walter")

	lost := w.dial("CA-2", wrong)
	lost = w.enter("CA-2", wrong, lost)
	callIDFrom(t, w.enter("CA-2", wrong, lost)) // after three tries they get their own drill
}
