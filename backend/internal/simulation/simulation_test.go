package simulation_test

import (
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/simulation"
)

// The promise of the project: a sighting on one live call changes another, a
// caller is never cut off, and a prank moves nobody.
func TestOneCallChangesAnother(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg, err := config.Load(func(string) (string, bool) { return "", false })
		if err != nil {
			t.Fatal(err)
		}
		var moments []simulation.Moment
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		err = simulation.Run(t.Context(), cfg, log, simulation.Everyone(), func(m simulation.Moment) {
			moments = append(moments, m)
		})
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}

		verdicts := map[string]domain.Verdict{}
		var orders []event.RedirectOrdered
		var spoken []event.RedirectSpoken
		var relative string
		for _, m := range moments {
			switch p := m.Event.(type) {
			case event.SightingScored:
				verdicts[p.Sighting.Place] = p.Assessment.Verdict
			case event.RedirectOrdered:
				orders = append(orders, p)
			case event.RedirectSpoken:
				spoken = append(spoken, p)
			case event.FamilyJoined:
				relative = p.Name
			case event.RedirectUndelivered:
				t.Errorf("a redirect was not heard: %+v", p)
			}
		}

		want := map[string]domain.Verdict{
			"the airport":   domain.VerdictRejected,
			"the park gate": domain.VerdictConfirmed, // the last verdict: first it was only checked
		}
		for place, verdict := range want {
			if verdicts[place] != verdict {
				t.Errorf("%s = %q, want %q", place, verdicts[place], verdict)
			}
		}
		var news []domain.News
		for _, order := range orders {
			news = append(news, order.Redirect.News)
		}
		if want := []domain.News{domain.NewsLook, domain.NewsLook, domain.NewsCheck, domain.NewsConfirmed, domain.NewsThanks, domain.NewsCoach, domain.NewsFamily}; !slices.Equal(news, want) {
			t.Fatalf("news = %v, want %v", news, want)
		}
		if len(spoken) != len(orders) {
			t.Fatalf("%d redirects were heard, want %d", len(spoken), len(orders))
		}
		if relative != drill.Relative {
			t.Errorf("%q joined the finder's call, want Walter's daughter", relative)
		}
		said(t, moments, "agent to Mei", "Thank you for helping. Walter often goes to the train station.")
		said(t, moments, "agent to Daniel", "If you can see Walter now, walk up slowly from the front")
		said(t, moments, "agent to Rosa", "Un momento, tengo buenas noticias. Acaban de encontrar a Walter")

		daniel := said(t, moments, "Daniel", "I haven't seen him yet")
		redirect := said(t, moments, "agent to Daniel", "One moment, I have news")
		// Daniel's words are reported once he has finished them.
		if redirect < daniel {
			t.Errorf("the agent spoke at %v, while Daniel was still talking", redirect)
		}
		if wait := redirect - daniel; wait > 5*time.Second {
			t.Errorf("Daniel waited %v after he stopped talking, want at most 5s", wait)
		}
	})
}

func said(t *testing.T, moments []simulation.Moment, who, start string) time.Duration {
	t.Helper()
	for _, m := range moments {
		if m.Who == who && strings.HasPrefix(m.What, start) {
			return m.At
		}
	}
	t.Fatalf("%s never said %q", who, start)
	return 0
}
