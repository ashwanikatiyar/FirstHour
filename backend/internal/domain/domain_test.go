package domain_test

import (
	"math"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

var (
	now  = time.Date(2027, 1, 8, 18, 0, 0, 0, time.UTC)
	home = domain.Point{Latitude: 39.0300, Longitude: -94.5800}
	park = north(home, 600)
	last = domain.Observation{Point: home, Place: "home", At: now.Add(-20 * time.Minute)}
)

var rules = domain.ScoringRules{
	CheckAt: 50, ConfirmAt: 85,
	RecentWithin: 10 * time.Minute, StaleAfter: 45 * time.Minute,
	MaxWalkingSpeed: 1.8, PlaceTolerance: 150,
	CorroborationDistance: 250, CorroborationWindow: 15 * time.Minute,
	ClockTolerance: time.Minute,
}

// north returns the point some meters north of p.
func north(p domain.Point, meters float64) domain.Point {
	return domain.Point{Latitude: p.Latitude + meters/111_195, Longitude: p.Longitude}
}

func strongSighting() domain.Sighting {
	return domain.Sighting{
		ID: "sight_1", CallID: "call_baker", Place: "the park", Point: park,
		SeenAt: now.Add(-5 * time.Minute), Direction: "north",
		Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
	}
}

func TestDistanceTo(t *testing.T) {
	if got := home.DistanceTo(park); math.Abs(got-600) > 1 {
		t.Errorf("distance = %.1f, want about 600", got)
	}
	if got := home.DistanceTo(home); got != 0 {
		t.Errorf("distance to itself = %v", got)
	}
}

func TestPointValidate(t *testing.T) {
	for _, bad := range []domain.Point{{Latitude: 91}, {Longitude: -181}, {Latitude: math.NaN()}, {Longitude: math.Inf(1)}} {
		if bad.Validate() == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
	if err := home.Validate(); err != nil {
		t.Errorf("a real point was refused: %v", err)
	}
}

func TestAssessVerdicts(t *testing.T) {
	second := strongSighting()
	second.ID, second.CallID = "sight_2", "call_searcher"

	tests := map[string]struct {
		change  func(*domain.Sighting)
		earlier []domain.Sighting
		want    domain.Verdict
	}{
		"one strong caller sends one searcher": {want: domain.VerdictCheck},
		"a second caller confirms":             {earlier: []domain.Sighting{second}, want: domain.VerdictConfirmed},
		"wrong appearance moves nobody": {
			change: func(s *domain.Sighting) { s.Appearance = domain.MatchNo }, want: domain.VerdictStored,
		},
		"vague and unsure moves nobody": {
			change: func(s *domain.Sighting) {
				s.Appearance, s.Certainty, s.Direction = domain.MatchUnknown, domain.CertaintyUnsure, ""
			}, want: domain.VerdictStored,
		},
		"too far to walk is rejected": {
			change: func(s *domain.Sighting) { s.Point = north(home, 20_000) }, want: domain.VerdictRejected,
		},
		"a time in the future is rejected": {
			change: func(s *domain.Sighting) { s.SeenAt = now.Add(5 * time.Minute) }, want: domain.VerdictRejected,
		},
		"an impossible point is rejected": {
			change: func(s *domain.Sighting) { s.Point.Latitude = math.NaN() }, want: domain.VerdictRejected,
		},
		"older than the last known place moves nobody": {
			change: func(s *domain.Sighting) { s.SeenAt = last.At.Add(-time.Minute) }, want: domain.VerdictStored,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			sighting := strongSighting()
			if tt.change != nil {
				tt.change(&sighting)
			}
			got := rules.Assess(sighting, last, tt.earlier, 0, now)
			if got.Verdict != tt.want {
				t.Errorf("verdict = %s (score %d, %v), want %s", got.Verdict, got.Score, got.Reasons, tt.want)
			}
			if len(got.Reasons) == 0 {
				t.Error("every assessment must explain itself")
			}
		})
	}
}

func TestOneCallerCannotConfirmAlone(t *testing.T) {
	var earlier []domain.Sighting
	for range 5 {
		sighting := strongSighting()
		if got := rules.Assess(sighting, last, earlier, 0, now); got.Verdict == domain.VerdictConfirmed {
			t.Fatal("a caller repeating the same report confirmed it")
		}
		earlier = append(earlier, sighting)
	}
}

func TestCorroborationNeedsTheSamePlaceAndTime(t *testing.T) {
	tests := map[string]func(*domain.Sighting){
		"far apart":              func(s *domain.Sighting) { s.Point = north(park, 800) },
		"long ago":               func(s *domain.Sighting) { s.SeenAt = s.SeenAt.Add(-16 * time.Minute) },
		"describes someone else": func(s *domain.Sighting) { s.Appearance = domain.MatchNo },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			other := strongSighting()
			other.CallID = "call_other"
			change(&other)
			if got := rules.Assess(strongSighting(), last, []domain.Sighting{other}, 0, now); got.Verdict != domain.VerdictCheck {
				t.Errorf("verdict = %s, want check", got.Verdict)
			}
		})
	}
}

func TestNearestSortsAndExcludes(t *testing.T) {
	searchers := []domain.Searcher{
		{CallID: "far", Position: north(park, 900)},
		{CallID: "tie_b", Position: north(park, 100)},
		{CallID: "tie_a", Position: north(park, 100)},
		{CallID: "reporter", Position: park},
	}
	got := domain.Nearest(searchers, park, map[domain.CallID]bool{"reporter": true})
	want := []domain.CallID{"tie_a", "tie_b", "far"}
	if len(got) != len(want) {
		t.Fatalf("got %d searchers, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].CallID != want[i] {
			t.Errorf("position %d = %s, want %s", i, got[i].CallID, want[i])
		}
	}
}

func TestACallerWhoWasWrongCannotSendAnyoneAlone(t *testing.T) {
	alone := rules.Assess(strongSighting(), last, nil, 1, now)
	if alone.Verdict != domain.VerdictStored {
		t.Errorf("alone: %+v, want stored", alone)
	}
	other := strongSighting()
	other.ID, other.CallID = "sight_other", "call_other"
	if backed := rules.Assess(strongSighting(), last, []domain.Sighting{other}, 1, now); backed.Verdict != domain.VerdictCheck {
		t.Errorf("with a second caller: %+v, want check", backed)
	}
}

func TestOnePersonCannotConfirmThemselvesByCallingTwice(t *testing.T) {
	first, second := strongSighting(), strongSighting()
	first.ID, first.CallID, first.Witness = "sight_1", "call_1", "phone_a"
	second.ID, second.CallID, second.Witness = "sight_2", "call_2", "phone_a"
	if got := rules.Assess(second, last, []domain.Sighting{first}, 0, now); got.Verdict != domain.VerdictCheck {
		t.Errorf("same phone twice: %s, want check", got.Verdict)
	}
	if known, repeats := rules.Repeats(second, []domain.Sighting{first}); !repeats || known.ID != "sight_1" {
		t.Errorf("Repeats() = %v, %v; want the first report", known.ID, repeats)
	}
	second.Witness = "phone_b"
	if got := rules.Assess(second, last, []domain.Sighting{first}, 0, now); got.Verdict != domain.VerdictConfirmed {
		t.Errorf("two phones: %s, want confirmed", got.Verdict)
	}
	if _, repeats := rules.Repeats(second, []domain.Sighting{first}); repeats {
		t.Error("another person's report was taken for a repetition")
	}
}
