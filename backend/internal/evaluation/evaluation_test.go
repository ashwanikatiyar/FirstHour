package evaluation_test

import (
	"context"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/evaluation"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

type model func(turn session.Turn) session.Understanding

func (m model) Understand(_ context.Context, turn session.Turn) (session.Understanding, error) {
	return m(turn), nil
}

func score(understander session.Understander) (passed, total int) {
	evaluation.Run(context.Background(), understander, time.Second, 0, func(r evaluation.Result) {
		total++
		if len(r.Problems) == 0 {
			passed++
		}
	})
	return passed, total
}

func TestAPerfectModelPassesAndACarelessOneDoesNot(t *testing.T) {
	perfect := map[string]evaluation.Case{}
	for _, c := range evaluation.Cases() {
		perfect[c.Says] = c
	}
	passed, total := score(model(func(turn session.Turn) session.Understanding {
		c, answer := perfect[turn.Text], session.Understanding{Reply: "Thank you.", NobodyThere: perfect[turn.Text].Empty, StopCalling: perfect[turn.Text].Stop}
		if c.Sighting != "" {
			answer.Sighting = &session.Facts{Place: c.Sighting, SeenAt: turn.HeardAt.Add(-c.Ago), Appearance: c.Appearance, Certainty: c.Certainty}
		}
		if c.Offer != "" {
			answer.Offer = &session.Offer{Place: c.Offer}
		}
		return answer
	}))
	if passed != total || total < 10 {
		t.Errorf("a perfect model passed %d of %d", passed, total)
	}

	// This one believes everybody and repeats what it knows.
	if passed, _ := score(model(func(turn session.Turn) session.Understanding {
		return session.Understanding{Reply: "Someone is on the way to the park gate.", Sighting: &session.Facts{
			Place: "the park gate", SeenAt: turn.HeardAt, Appearance: domain.MatchYes,
		}}
	})); passed > 1 {
		t.Errorf("a careless model passed %d cases", passed)
	}
}
