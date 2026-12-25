package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/event"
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

// viewer is a map that watches a drill.
type viewer struct {
	t    *testing.T
	conn *websocket.Conn
}

func (w *world) watch(id, token string, after int64) *viewer {
	w.t.Helper()
	conn, answer, err := websocket.Dial(w.t.Context(), "ws://"+w.address+"/ws/v1/searches/"+id,
		&websocket.DialOptions{HTTPHeader: http.Header{"Origin": {website}}})
	if err != nil {
		w.t.Fatal(err)
	}
	if answer.Body != nil {
		_ = answer.Body.Close()
	}
	w.t.Cleanup(func() { _ = conn.CloseNow() })
	first, _ := json.Marshal(map[string]any{"token": token, "after": after})
	if err := conn.Write(w.t.Context(), websocket.MessageText, first); err != nil {
		w.t.Fatal(err)
	}
	return &viewer{t: w.t, conn: conn}
}

// next returns the next event, or the code the socket closed with.
func (v *viewer) next() (event.Envelope, websocket.StatusCode) {
	v.t.Helper()
	ctx, cancel := context.WithTimeout(v.t.Context(), 5*time.Second)
	defer cancel()
	_, data, err := v.conn.Read(ctx)
	if code := websocket.CloseStatus(err); code != -1 {
		return event.Envelope{}, code
	}
	if err != nil {
		v.t.Fatal(err)
	}
	var envelope event.Envelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		v.t.Fatal(err)
	}
	return envelope, 0
}

// waitFor skips events until one of this type.
func (v *viewer) waitFor(kind string) event.Envelope {
	v.t.Helper()
	for {
		envelope, closed := v.next()
		if closed != 0 {
			v.t.Fatalf("the socket closed with %d before %s", closed, kind)
		}
		if envelope.Type == kind {
			return envelope
		}
	}
}

func TestAWatchedDrillPlaysAndCanBeResumed(t *testing.T) {
	w := startWorld(t, nil)
	drill := w.startDrill("everyone")
	v := w.watch(drill.SearchID, drill.ViewToken, 0)
	names := map[string]bool{}
	var last int64
	for len(names) < 4 {
		envelope, closed := v.next()
		if closed != 0 || envelope.Sequence != last+1 {
			t.Fatalf("event %d after %d, closed %d", envelope.Sequence, last, closed)
		}
		if last = envelope.Sequence; last == 1 && envelope.Type != "search.started" {
			t.Errorf("the first event is %s", envelope.Type)
		}
		if payload, _ := envelope.Payload.(map[string]any); envelope.Type == "call.started" {
			name, _ := payload["name"].(string)
			names[name] = payload["simulated"] == true
		}
	}
	if !names["Rosa"] || !names["Daniel"] || !names["Mei"] || !names["Leo"] {
		t.Errorf("simulated people = %v", names)
	}
	if resumed, _ := w.watch(drill.SearchID, drill.ViewToken, 2).next(); resumed.Sequence != 3 {
		t.Errorf("resumed at %d, want 3", resumed.Sequence)
	}
}

func TestOnlyTheRightTokenCanWatch(t *testing.T) {
	w := startWorld(t, nil)
	mine, other := w.startDrill("nobody"), w.startDrill("nobody")
	for name, token := range map[string]string{"another drill's token": other.ViewToken, "no token": ""} {
		if _, closed := w.watch(mine.SearchID, token, 0).next(); closed != constants.WatchRefused {
			t.Errorf("%s: closed with %d, want %d", name, closed, constants.WatchRefused)
		}
	}
	conn, answer, err := websocket.Dial(t.Context(), "ws://"+w.address+"/ws/v1/searches/"+mine.SearchID,
		&websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if err == nil {
		_ = conn.CloseNow()
		t.Error("another website could open the socket")
	}
	if answer != nil && answer.Body != nil {
		_ = answer.Body.Close()
	}
}

func TestStoppingTheServerEndsWatching(t *testing.T) {
	w := startWorld(t, nil)
	drill := w.startDrill("nobody")
	v := w.watch(drill.SearchID, drill.ViewToken, 0)
	v.waitFor("search.started")
	go w.stop()
	if _, closed := v.next(); closed != constants.WatchEnded {
		t.Errorf("closed with %d, want %d", closed, constants.WatchEnded)
	}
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
	mine, other := w.startDrill("nobody"), w.startDrill("nobody")
	wrong := "0000"
	for wrong == mine.Code || wrong == other.Code {
		wrong = "0" + wrong[:2] + "7"
	}

	again := w.dial("CA-1", wrong)
	if again.Gather == nil || !strings.Contains(again.Gather.Say, "don't know that code") {
		t.Fatalf("after a wrong code: %+v", again)
	}
	w.openRelay("CA-1", callIDFrom(t, w.enter("CA-1", mine.Code, again))).hears("Walter")

	v := w.watch(mine.SearchID, mine.ViewToken, 0)
	if payload, _ := v.waitFor("call.started").Payload.(map[string]any); payload["simulated"] != false || payload["name"] != nil {
		t.Errorf("a real caller is shown as %v", payload)
	}
	if line, _ := v.waitFor("line.spoken").Payload.(map[string]any); line["by_agent"] != true {
		t.Errorf("first line = %v", line)
	}
	quiet := w.watch(other.SearchID, other.ViewToken, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, data, err := quiet.conn.Read(ctx); err == nil {
		t.Errorf("the other drill heard %s", data)
	}

	lost := w.dial("CA-2", wrong)
	lost = w.enter("CA-2", wrong, lost)
	callIDFrom(t, w.enter("CA-2", wrong, lost)) // after three tries they get their own drill
}

func TestReadingIsLimitedPerVisitor(t *testing.T) {
	w := startWorld(t, nil)
	refused := 0
	for range constants.ReadsPerVisitor + 3 {
		if w.ask(http.MethodGet, "/api/v1/phone", "", website).status == http.StatusTooManyRequests {
			refused++
		}
	}
	if refused == 0 || refused > 3 { // one more may come back while the test runs
		t.Errorf("%d requests were refused, want up to 3", refused)
	}
}
