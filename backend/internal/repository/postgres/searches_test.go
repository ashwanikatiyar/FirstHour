package postgres_test

import (
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

func TestOnlyRealSearchesThatNeverEndedAreOpen(t *testing.T) {
	db, _ := open(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	record := func(id domain.SearchID, sequence int64, payload event.Payload) {
		t.Helper()
		if err := db.Record(t.Context(), event.Event{SearchID: id, Sequence: sequence, OccurredAt: now, Payload: payload}); err != nil {
			t.Fatal(err)
		}
	}
	for id, change := range map[domain.SearchID]func(*domain.Search){
		"srch_open":   func(*domain.Search) {},
		"srch_closed": func(*domain.Search) {},
		"srch_found":  func(*domain.Search) {},
		"srch_old":    func(s *domain.Search) { s.StartedAt = now.Add(-13 * time.Hour) },
		"srch_drill":  func(s *domain.Search) { s.IsDrill = true },
	} {
		search := drill.Walter(now)
		search.ID, search.IsDrill, search.StartedAt, search.Profile, search.Wearing = id, false, now, "walter-h", "a blue cardigan"
		change(&search)
		record(id, 1, event.SearchStarted{Search: search})
	}
	record("srch_closed", 2, event.SearchClosed{})
	gate := domain.Sighting{ID: "sight_1", SearchID: "srch_found", CallID: "call_1", Place: "the park gate", Point: drill.Offset(700, 150), SeenAt: now, ReportedAt: now}
	record("srch_found", 2, event.SightingScored{Sighting: gate, Assessment: domain.Assessment{Verdict: domain.VerdictConfirmed}})

	kept, err := db.OpenSearches(t.Context(), now.Add(-12*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[domain.SearchID]domain.OpenSearch)
	for _, search := range kept {
		byID[search.ID] = search
	}
	if len(byID) != 2 {
		t.Fatalf("open searches = %+v, want srch_open and srch_found", kept)
	}
	if s := byID["srch_open"]; s.Found || s.LastSequence != 1 || s.Profile != "walter-h" || s.Wearing != "a blue cardigan" || !s.StartedAt.Equal(now) {
		t.Errorf("srch_open = %+v", s)
	}
	if s := byID["srch_found"]; !s.Found || s.LastSequence != 2 || s.LastTrusted.Place != gate.Place || s.LastTrusted.Point != gate.Point {
		t.Errorf("srch_found = %+v", s)
	}

	for _, step := range []struct {
		id   domain.SearchID
		want bool
	}{{"srch_open", true}, {"srch_open", false}, {"srch_found", false}, {"srch_closed", false}} {
		if claimed, err := db.ClaimRecall(t.Context(), step.id); err != nil || claimed != step.want {
			t.Errorf("ClaimRecall(%s) = %t, %v, want %t", step.id, claimed, err, step.want)
		}
	}
}
