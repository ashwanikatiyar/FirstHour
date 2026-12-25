package openai_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/ai"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/ai/openai"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

var heardAt = time.Date(2027, 1, 10, 18, 0, 0, 0, time.UTC)

// understand sends one turn to a pretend model that answers with content.
func understand(t *testing.T, content string, turn session.Turn) (session.Understanding, ai.ChatRequest, error) {
	t.Helper()
	var asked ai.ChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &asked)
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content}}}})
	}))
	defer server.Close()
	turn.Search, turn.HeardAt = drill.Walter(heardAt), heardAt
	model := openai.NewUnderstander(openai.Settings{BaseURL: server.URL + "/v1", APIKey: "key", Model: "test-model"})
	got, err := model.Understand(t.Context(), turn)
	return got, asked, err
}

func reading(change func(*ai.Reading)) string {
	r := ai.Reading{
		Reply: "Thank you.", SawPerson: true, SightingPlace: "park_gate", MinutesAgo: 5, Direction: "north",
		Appearance: "matches", Certainty: "sure", CallerPlace: "unknown",
	}
	if change != nil {
		change(&r)
	}
	encoded, _ := json.Marshal(r)
	return string(encoded)
}

func TestUnderstandTurnsAnAnswerIntoFacts(t *testing.T) {
	got, asked, err := understand(t, reading(func(r *ai.Reading) { r.OffersToLook, r.CallerPlace = true, "library" }), session.Turn{
		Text: "He went by the park.", History: []session.Line{{ByAgent: true, Text: "Have you seen him?"}},
		Redirect: &domain.Redirect{Place: "the church"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := session.Facts{
		Place: "the park gate", Point: drill.Offset(700, 150), SeenAt: heardAt.Add(-5 * time.Minute),
		Direction: "north", Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
	}
	if got.Sighting == nil || *got.Sighting != want {
		t.Errorf("sighting = %+v, want %+v", got.Sighting, want)
	}
	if got.Offer == nil || got.Offer.Place != "the library" {
		t.Errorf("offer = %+v", got.Offer)
	}

	if asked.Model != "test-model" || len(asked.Messages) != 3 || asked.Messages[1].Role != "assistant" || asked.Messages[2].Content != "He went by the park." {
		t.Errorf("the model was asked %+v", asked.Messages)
	}
	system := asked.Messages[0].Content
	for _, needed := range []string{"Walter", "blue cardigan", "park_gate = the park gate", "20 minutes ago", "go to the church"} {
		if !strings.Contains(system, needed) {
			t.Errorf("the instructions do not mention %q", needed)
		}
	}
	if places := asked.ResponseFormat.JSONSchema.Schema.Properties["sighting_place"].Enum; len(places) != 8 || places[0] != "unknown" {
		t.Errorf("places the model may name = %v", places)
	}
}

// Whatever the model answers, only facts that make sense may reach the search.
func TestUnderstandDoesNotTrustTheModel(t *testing.T) {
	tests := map[string]func(*ai.Reading){
		"place it invented": func(r *ai.Reading) { r.SightingPlace = "the moon" },
		"no place":          func(r *ai.Reading) { r.SightingPlace = "unknown" },
		"no time":           func(r *ai.Reading) { r.MinutesAgo = -1 },
		"days ago":          func(r *ai.Reading) { r.MinutesAgo = 5000 },
		"nothing seen":      func(r *ai.Reading) { r.SawPerson = false },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			got, _, err := understand(t, reading(change), session.Turn{Text: "hello"})
			if err != nil || got.Sighting != nil || got.Reply == "" {
				t.Errorf("Understand() = %+v, %v; want a reply and no sighting", got, err)
			}
		})
	}
}

func TestNobodyThereCountsOnlyAfterARedirect(t *testing.T) {
	empty := func(r *ai.Reading) { r.SawPerson, r.NobodyThere = false, true }
	for name, test := range map[string]struct {
		redirect *domain.Redirect
		change   func(*ai.Reading)
		want     bool
	}{
		"was sent":         {&domain.Redirect{Place: "the park gate"}, empty, true},
		"never sent":       {nil, empty, false},
		"but saw somebody": {&domain.Redirect{Place: "the park gate"}, func(r *ai.Reading) { r.NobodyThere = true }, false},
	} {
		got, _, err := understand(t, reading(test.change), session.Turn{Text: "nobody", Redirect: test.redirect})
		if err != nil || got.NobodyThere != test.want {
			t.Errorf("%s: nobody there = %v, %v; want %v", name, got.NobodyThere, err, test.want)
		}
	}
}

func TestRepliesAreSafeToSpeak(t *testing.T) {
	long := strings.Repeat("This is a sentence. ", 40)
	for reply, want := range map[string]string{
		"**Thanks!**\n- Which *way*?":  "Thanks! - Which way?",
		"<script>Hi</script> there":    "script Hi /script there",
		long:                           strings.TrimSpace(strings.Repeat("This is a sentence. ", 16)),
		strings.Repeat("a", 400) + "b": "",
	} {
		got, _, err := understand(t, reading(func(r *ai.Reading) { r.Reply = reply }), session.Turn{Text: "hello"})
		if got.Reply != want || (want == "") != (err != nil) {
			t.Errorf("reply %.30q became %q, %v", reply, got.Reply, err)
		}
	}
}

func TestFailuresNeverQuoteTheCaller(t *testing.T) {
	_, _, err := understand(t, `the caller said "my secret"`, session.Turn{Text: "my secret"})
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("error = %v", err)
	}
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	model := openai.NewUnderstander(openai.Settings{BaseURL: "https://ai.example/v1"})
	if _, err := model.Understand(stopped, session.Turn{Text: "my secret"}); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("error = %v", err)
	}
}
