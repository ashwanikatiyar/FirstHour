package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // imitates Twilio's signature
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twiml"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres/pgtest"
	"github.com/ashwanikatiyar/FirstHour/backend/migrations"
)

const (
	testAccount = "AC00000000000000000000000000000000"
	testToken   = "test-token"
	testPublic  = "https://firsthour.example"
)

// Each request uses its own connection, so an idle one cannot delay the stop.
var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

// world is a running server with a pretend Twilio around it.
type world struct {
	t       *testing.T
	address string
	stop    func()
	dialed  chan url.Values // calls the server asked Twilio to place
}

func startWorld(t *testing.T, settings map[string]string, more ...Option) *world {
	t.Helper()
	w := &world{t: t, dialed: make(chan url.Values, 10)}
	api := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		account, token, _ := r.BasicAuth()
		if account != testAccount || token != testToken || r.URL.Path != "/2010-04-01/Accounts/"+testAccount+"/Calls.json" {
			rw.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = r.ParseForm()
		// The phone company names a call after the number, so tests can too.
		sid := "CA-to-" + r.PostForm.Get("To")
		w.dialed <- r.PostForm
		rw.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(rw).Encode(map[string]string{"sid": sid})
	}))
	t.Cleanup(api.Close)

	model := httptest.NewServer(http.HandlerFunc(answerAsModel))
	t.Cleanup(model.Close)
	values := map[string]string{
		"AI_BASE_URL": model.URL, "AI_API_KEY": "key", "AI_MODEL": "m",
		"PUBLIC_URL": testPublic, "TWILIO_ACCOUNT_SID": testAccount, "TWILIO_AUTH_TOKEN": testToken,
		"TWILIO_PHONE_NUMBER": "+18165550100", "SHUTDOWN_TIMEOUT": "2s",
	}
	maps.Copy(values, settings)
	cfg, err := config.Load(func(name string) (string, bool) { value, ok := values[name]; return value, ok })
	if err != nil {
		t.Fatal(err)
	}
	service, err := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), append(more, WithTwilioAPI(api.URL))...)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	w.address = listener.Addr().String()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- service.serve(ctx, listener) }()
	w.stop = func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("serve() error = %v", err)
			}
			done <- nil
		case <-time.After(10 * time.Second):
			t.Error("the server did not stop")
		}
	}
	t.Cleanup(w.stop)
	return w
}

// answerAsModel understands the two sentences the tests use.
func answerAsModel(w http.ResponseWriter, r *http.Request) {
	var question struct {
		Messages []struct{ Content string }
	}
	_ = json.NewDecoder(r.Body).Decode(&question)
	reading := map[string]any{"reply": "Okay.", "minutes_ago": -1}
	switch last := question.Messages[len(question.Messages)-1].Content; last {
	case "I can look near the library.":
		reading = map[string]any{"reply": "Thank you, please stay on the line.", "offers_to_look": true, "caller_place": "library"}
	case "Please never call me again.":
		reading = map[string]any{"reply": "All right.", "stop_calling": true, "minutes_ago": -1}
	case "I saw him at the park gate.":
		reading = map[string]any{
			"reply": "That really helps.", "saw_person": true, "sighting_place": "park_gate",
			"minutes_ago": 3, "appearance": "matches", "certainty": "sure",
		}
	}
	content, _ := json.Marshal(reading)
	_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": string(content)}}}})
}

func sign(address string, form url.Values) string {
	for _, name := range slices.Sorted(maps.Keys(form)) {
		address += name + form.Get(name)
	}
	mac := hmac.New(sha1.New, []byte(testToken))
	mac.Write([]byte(address))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// webhook sends a signed request the way Twilio does.
func (w *world) webhook(path string, form url.Values) (int, twiml.Response) {
	w.t.Helper()
	form.Set("AccountSid", testAccount)
	request, err := http.NewRequestWithContext(w.t.Context(), http.MethodPost, "http://"+w.address+path, strings.NewReader(form.Encode()))
	if err != nil {
		w.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("X-Twilio-Signature", sign(testPublic+path, form))
	response, err := client.Do(request)
	if err != nil {
		w.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var answer twiml.Response
	if body, _ := io.ReadAll(response.Body); len(body) > 0 && response.StatusCode == http.StatusOK {
		if err := xml.Unmarshal(body, &answer); err != nil {
			w.t.Fatalf("not TwiML: %q", body)
		}
	}
	return response.StatusCode, answer
}

// dial calls in and enters a drill code, or none. It returns what Twilio is told
// in the end.
func (w *world) dial(callSID, code string) twiml.Response {
	w.t.Helper()
	return w.dialFrom(callSID, "", code)
}

func (w *world) dialFrom(callSID, number, code string) twiml.Response {
	w.t.Helper()
	_, answer := w.webhook("/twilio/voice/inbound", url.Values{"CallSid": {callSID}, "From": {number}})
	if answer.Gather == nil {
		return answer
	}
	return w.enter(callSID, code, answer)
}

// enter presses keys when the agent asks for a code.
func (w *world) enter(callSID, code string, asked twiml.Response) twiml.Response {
	w.t.Helper()
	if asked.Gather == nil {
		w.t.Fatalf("nobody asked for a code: %+v", asked)
	}
	form := url.Values{"CallSid": {callSID}}
	if code != "" {
		form.Set("Digits", code)
	}
	_, answer := w.webhook(strings.TrimPrefix(asked.Gather.Action, testPublic), form)
	return answer
}

// phone is Twilio's end of a relay socket.
type phone struct {
	t    *testing.T
	conn *websocket.Conn
}

func (w *world) openRelay(callSID, callID string) *phone { return w.relay(callSID, callID, "initial") }

func (w *world) reconnectRelay(callSID, callID string) *phone {
	return w.relay(callSID, callID, "reconnect")
}

func (w *world) relay(callSID, callID, connection string) *phone {
	w.t.Helper()
	conn, response, err := websocket.Dial(w.t.Context(), "ws://"+w.address+"/twilio/relay", &websocket.DialOptions{
		HTTPHeader: http.Header{"X-Twilio-Signature": {sign("wss://firsthour.example/twilio/relay", nil)}},
	})
	if err != nil {
		w.t.Fatalf("open relay: %v", err)
	}
	if response.Body != nil {
		_ = response.Body.Close()
	}
	w.t.Cleanup(func() { _ = conn.CloseNow() })
	p := &phone{t: w.t, conn: conn}
	p.send(map[string]any{
		"type": "setup", "accountSid": testAccount, "callSid": callSID, "connectionType": connection, "customParameters": map[string]string{"callId": callID},
	})
	return p
}

func (p *phone) send(message any) {
	p.t.Helper()
	data, err := json.Marshal(message)
	if err != nil {
		p.t.Fatal(err)
	}
	if err := p.conn.Write(p.t.Context(), websocket.MessageText, data); err != nil {
		p.t.Fatalf("send: %v", err)
	}
}

// receive returns the next message, or nil once the server closes the socket.
func (p *phone) receive() map[string]any {
	p.t.Helper()
	ctx, cancel := context.WithTimeout(p.t.Context(), 5*time.Second)
	defer cancel()
	_, data, err := p.conn.Read(ctx)
	if websocket.CloseStatus(err) != -1 {
		return nil
	}
	if err != nil {
		p.t.Fatalf("receive: %v", err)
	}
	var message map[string]any
	if err := json.Unmarshal(data, &message); err != nil {
		p.t.Fatal(err)
	}
	return message
}

func callIDFrom(t *testing.T, answer twiml.Response) string {
	t.Helper()
	if answer.Connect == nil || len(answer.Connect.Relay.Parameters) != 1 {
		t.Fatalf("the call was not connected to the agent: %+v", answer)
	}
	return answer.Connect.Relay.Parameters[0].Value
}

func TestInboundCallTalksToTheAgent(t *testing.T) {
	w := startWorld(t, nil)
	answer := w.dial("CA-1", "")
	callID := callIDFrom(t, answer)
	if answer.Connect.Relay.URL != "wss://firsthour.example/twilio/relay" || answer.Connect.Relay.ListenLanguage != "multi" ||
		answer.Connect.Action != "https://firsthour.example/twilio/voice/relay-ended" {
		t.Errorf("instructions %+v", answer.Connect)
	}
	if again := w.dial("CA-1", ""); callIDFrom(t, again) != callID {
		t.Error("a repeated webhook made a second call")
	}

	first := w.openRelay("CA-1", callID).receive()
	if text, _ := first["token"].(string); !strings.Contains(text, "AI assistant") || !strings.Contains(text, "practice drill") {
		t.Errorf("opening = %v, want it to say it is an AI and this is a drill", first)
	}
	if _, after := w.webhook("/twilio/voice/relay-ended", url.Values{"CallSid": {"CA-1"}, "SessionStatus": {"ended"}}); after.Hangup == nil || after.Say != "" {
		t.Errorf("after the agent left: %+v", after)
	}
	if _, after := w.webhook("/twilio/voice/relay-ended", url.Values{"CallSid": {"CA-1"}, "SessionStatus": {"failed"}}); after.Hangup == nil || after.Say == "" {
		t.Errorf("after a failure: %+v, want an apology", after)
	}
}

func TestRelayRefusesACallItDoesNotKnow(t *testing.T) {
	w := startWorld(t, nil)
	answer := w.dial("CA-1", "")
	for name, p := range map[string]*phone{
		"unknown call":         w.openRelay("CA-1", "call_guess"),
		"another phone's call": w.openRelay("CA-2", callIDFrom(t, answer)),
	} {
		if message := p.receive(); message["type"] != "end" || message["handoffData"] != "broken" {
			t.Errorf("%s: the server answered %v, want it to give up", name, message)
		}
	}
}

func TestUnsignedRequestsAreRefused(t *testing.T) {
	w := startWorld(t, nil)
	for method, path := range map[string]string{http.MethodPost: "/twilio/voice/inbound", http.MethodGet: "/twilio/relay"} {
		request, err := http.NewRequestWithContext(t.Context(), method, "http://"+w.address+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusForbidden {
			t.Errorf("%s: status = %d, want 403", path, response.StatusCode)
		}
	}
}

func TestANewDrillCallsTheNeighborsOnce(t *testing.T) {
	w := startWorld(t, map[string]string{"CALL_NEIGHBORS": "+18165550111"})
	w.dial("CA-1", "")
	w.dial("CA-1", "") // the phone company may announce a call twice

	var call url.Values
	select {
	case call = <-w.dialed:
	case <-time.After(5 * time.Second):
		t.Fatal("nobody was called")
	}
	if call.Get("To") != "+18165550111" || call.Get("From") != "+18165550100" || call.Get("TimeLimit") != "300" {
		t.Errorf("call = %v", call)
	}
	var instructions twiml.Response
	if err := xml.Unmarshal([]byte(call.Get("Twiml")), &instructions); err != nil {
		t.Fatal(err)
	}
	if opening := w.openRelay("CA-to-+18165550111", callIDFrom(t, instructions)).receive(); opening["type"] != "text" {
		t.Errorf("the neighbor heard %v", opening)
	}
	select {
	case second := <-w.dialed:
		t.Errorf("an extra call was placed: %v", second)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestStoppingTheServerEndsLiveCalls(t *testing.T) {
	w := startWorld(t, nil)
	answer := w.dial("CA-1", "")
	p := w.openRelay("CA-1", callIDFrom(t, answer))
	p.receive() // the opening
	stopped := make(chan struct{})
	go func() { defer close(stopped); w.stop() }()
	if message := p.receive(); message["type"] != "end" {
		t.Errorf("last message = %v, want end", message)
	}
	_ = p.receive()
	<-stopped
}

func TestCallsStopWhenTheMinutesAreUsedUp(t *testing.T) {
	w := startWorld(t, map[string]string{"CALL_DAILY_MINUTES": "5"})
	first := w.dial("CA-1", "")
	callIDFrom(t, first)
	if refused := w.dial("CA-2", ""); refused.Connect != nil || refused.Hangup == nil || !strings.Contains(refused.Say, "911") {
		t.Errorf("second call = %+v, want kind words and a hang-up", refused)
	}
	// The first call turns out to have lasted no time at all, so its minutes return.
	if status, _ := w.webhook("/twilio/voice/status", url.Values{"CallSid": {"CA-1"}, "CallStatus": {"completed"}, "CallDuration": {"0"}}); status != http.StatusNoContent {
		t.Errorf("status = %d, want 204", status)
	}
	third := w.dial("CA-3", "")
	callIDFrom(t, third)
}

func TestOffSwitchRefusesCalls(t *testing.T) {
	w := startWorld(t, map[string]string{"CALLS_ENABLED": "false", "CALL_NEIGHBORS": "+18165550111"})
	if refused := w.dial("CA-1", ""); refused.Connect != nil {
		t.Errorf("a call was taken while calls are switched off: %+v", refused)
	}
	select {
	case <-w.dialed:
		t.Error("a neighbor was called while calls are switched off")
	case <-time.After(100 * time.Millisecond):
	}
}

// hears waits for the agent to say something, then reports it as fully played.
func (p *phone) hears(want string) {
	p.t.Helper()
	message := p.receive()
	text, _ := message["token"].(string)
	if !strings.Contains(text, want) {
		p.t.Fatalf("heard %v, want %q", message, want)
	}
	p.send(map[string]any{"type": "info", "name": "agentSpeaking", "value": "on"})
	p.send(map[string]any{"type": "info", "name": "tokensPlayed", "value": text})
	p.send(map[string]any{"type": "info", "name": "agentSpeaking", "value": "off"})
}

func (p *phone) says(text string) {
	p.t.Helper()
	p.send(map[string]any{"type": "info", "name": "clientSpeaking", "value": "on"})
	p.send(map[string]any{"type": "info", "name": "clientSpeaking", "value": "off"})
	p.send(map[string]any{"type": "prompt", "voicePrompt": text, "last": true})
}

// The promise of the project, through the real server: two phones, real sockets,
// signed webhooks and an AI model over HTTP. Only Twilio and the model are fake.
func TestASightingOnOnePhoneRedirectsAnother(t *testing.T) {
	w := startWorld(t, nil)
	drill := w.startDrill("nobody")
	first, second := w.dial("CA-baker", drill.Code), w.dial("CA-daniel", drill.Code)
	baker, daniel := w.openRelay("CA-baker", callIDFrom(t, first)), w.openRelay("CA-daniel", callIDFrom(t, second))
	baker.hears("Walter")
	daniel.hears("Walter")

	daniel.says("I can look near the library.")
	daniel.hears("stay on the line")
	daniel.hears("often goes to the library")
	baker.says("I saw him at the park gate.")
	baker.hears("That really helps")
	daniel.hears("may have just been seen at the park gate")
}

func TestMinutesAndSearchesSurviveARestart(t *testing.T) {
	address := pgtest.New(t)
	db, err := postgres.Open(address)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Migrate(t.Context(), migrations.Files); err != nil {
		t.Fatal(err)
	}
	settings := map[string]string{"DATABASE_URL": address, "CALL_DAILY_MINUTES": "5"}

	first := startWorld(t, settings)
	answer := first.dial("CA-1", first.startDrill("nobody").Code)
	first.openRelay("CA-1", callIDFrom(t, answer)).hears("Walter")
	first.stop()

	inside, err := sql.Open("postgres", address)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = inside.Close() }()
	var kept string
	if err := inside.QueryRowContext(t.Context(), `SELECT string_agg(type, ' ' ORDER BY sequence) FROM search_events`).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if kept != "search.started call.started call.ended" {
		t.Errorf("the record holds %q, including what happened while stopping", kept)
	}

	second := startWorld(t, settings) // one minute was used, so five more do not fit
	if _, refused := second.webhook("/twilio/voice/inbound", url.Values{"CallSid": {"CA-2"}}); refused.Connect != nil {
		t.Error("the server forgot the minutes that were used before the restart")
	}
}

// One prankster with one phone calls twice into the same drill.
func TestOnePhoneCannotConfirmItsOwnReport(t *testing.T) {
	for name, test := range map[string]struct{ first, second, want string }{
		"same phone":     {"+18165550121", "+18165550121", "check"},
		"hidden numbers": {"anonymous", "", "check"},
		"two phones":     {"+18165550121", "+18165550122", "confirmed"},
	} {
		t.Run(name, func(t *testing.T) {
			w := startWorld(t, nil)
			drill := w.startDrill("nobody")
			v := w.watch(drill.SearchID, drill.ViewToken, 0)
			verdict := ""
			for i, from := range []string{test.first, test.second} {
				sid := []string{"CA-1", "CA-2"}[i]
				_, asked := w.webhook("/twilio/voice/inbound", url.Values{"CallSid": {sid}, "From": {from}})
				p := w.openRelay(sid, callIDFrom(t, w.enter(sid, drill.Code, asked)))
				p.hears("Walter")
				p.says("I saw him at the park gate.")
				p.hears("That really helps")
				// A decision usually comes before the reply, but on a busy machine it
				// may come just after it.
				undecided := func() bool { return i == 1 && test.want == "confirmed" && verdict != test.want }
				for thanked := false; !thanked || undecided(); {
					envelope, closed := v.next()
					if closed != 0 {
						t.Fatalf("the socket closed with %d", closed)
					}
					payload, _ := envelope.Payload.(map[string]any)
					if assessment, scored := payload["assessment"].(map[string]any); scored {
						verdict, _ = assessment["verdict"].(string)
					}
					thanked = thanked || payload["text"] == "That really helps."
				}
			}
			if verdict != test.want {
				t.Errorf("verdict = %q, want %q", verdict, test.want)
			}
		})
	}
}

// found plays a drill on two phones until the searcher has found Walter and is
// about to be connected with his family.
func found(t *testing.T, w *world) (finder *phone, watching *viewer) {
	t.Helper()
	drill := w.startDrill("nobody")
	watching = w.watch(drill.SearchID, drill.ViewToken, 0)
	first, second := w.dialFrom("CA-baker", "+18165550121", drill.Code), w.dialFrom("CA-daniel", "+18165550122", drill.Code)
	baker, daniel := w.openRelay("CA-baker", callIDFrom(t, first)), w.openRelay("CA-daniel", callIDFrom(t, second))
	baker.hears("Walter")
	daniel.hears("Walter")
	baker.says("I saw him at the park gate.")
	baker.hears("That really helps")
	daniel.says("I saw him at the park gate.")
	daniel.hears("That really helps")
	daniel.hears("walk up slowly from the front")
	return daniel, watching
}

func TestTheFinderIsConnectedWithTheFamily(t *testing.T) {
	for name, answered := range map[string]bool{"they answer": true, "voicemail": false} {
		t.Run(name, func(t *testing.T) {
			w := startWorld(t, map[string]string{"CALL_FAMILY": "+18165550199"})
			daniel, watching := found(t, w)
			daniel.hears("connect you with Grace")
			if end := daniel.receive(); end["type"] != "end" || end["handoffData"] != "family" {
				t.Fatalf("the agent left with %v", end)
			}

			_, next := w.webhook("/twilio/voice/relay-ended", url.Values{"CallSid": {"CA-daniel"}, "SessionStatus": {"ended"}, "HandoffData": {"family"}})
			if next.Dial == nil || next.Dial.Number.Digits != "+18165550199" || next.Dial.TimeLimit < 60 || next.Dial.TimeLimit > 300 {
				t.Fatalf("instructions = %+v, want a call to the family", next)
			}
			_, greeting := w.webhook(strings.TrimPrefix(next.Dial.Number.URL, testPublic), url.Values{"CallSid": {"CA-grace"}, "ParentCallSid": {"CA-daniel"}})
			if greeting.Gather == nil || greeting.Hangup == nil || !strings.Contains(greeting.Gather.Say, "AI assistant") || !strings.Contains(greeting.Gather.Say, "practice drill") {
				t.Fatalf("the family hears %+v", greeting)
			}
			if answered {
				status, silence := w.webhook(strings.TrimPrefix(greeting.Gather.Action, testPublic), url.Values{"CallSid": {"CA-grace"}, "ParentCallSid": {"CA-daniel"}, "Digits": {"1"}})
				if status != http.StatusOK || silence.Hangup != nil || silence.Say != "" {
					t.Errorf("status %d, %+v; want no words, so that they are connected", status, silence)
				}
				watching.waitFor("family.joined")
			}
			_, after := w.webhook(strings.TrimPrefix(next.Dial.Action, testPublic), url.Values{"CallSid": {"CA-daniel"}, "DialCallDuration": {"20"}})
			if sorry := strings.Contains(after.Say, "did not answer"); after.Hangup == nil || sorry == answered {
				t.Errorf("answered: %v, and then the finder hears %+v", answered, after)
			}
		})
	}
}

// Without a family contact, the finder keeps the agent.
func TestWithoutAFamilyTheAgentStays(t *testing.T) {
	w := startWorld(t, nil)
	daniel, _ := found(t, w)
	daniel.says("I can look near the library.")
	daniel.hears("stay on the line")
}

// The connection between Twilio and this server breaks in the middle of a call.
func TestACallSurvivesALostConnection(t *testing.T) {
	w := startWorld(t, nil)
	drill := w.startDrill("nobody")
	callID := callIDFrom(t, w.dial("CA-1", drill.Code))
	before := w.openRelay("CA-1", callID)
	before.hears("Walter")
	_ = before.conn.CloseNow()

	after := w.reconnectRelay("CA-1", callID)
	after.says("I can look near the library.")
	after.hears("stay on the line") // and not the opening again
	after.hears("often goes to the library")
}

func TestACallTheServerForgotGetsAnApology(t *testing.T) {
	w := startWorld(t, nil)
	lost := w.reconnectRelay("CA-1", "call_from_before_a_restart")
	if end := lost.receive(); end["type"] != "end" || end["handoffData"] != "broken" {
		t.Fatalf("Twilio is told %v", end)
	}
	_, sorry := w.webhook("/twilio/voice/relay-ended", url.Values{"CallSid": {"CA-1"}, "SessionStatus": {"ended"}, "HandoffData": {"broken"}})
	if sorry.Hangup == nil || !strings.Contains(sorry.Say, "technical problem") {
		t.Errorf("the caller hears %+v", sorry)
	}
}
