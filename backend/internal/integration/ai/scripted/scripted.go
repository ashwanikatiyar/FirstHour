// Package scripted stands in for the AI model with prepared answers, so a whole
// search can run without a network or a bill.
package scripted

import (
	"context"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

// Answer is what the model would make of one sentence.
type Answer struct {
	Reply       string
	Translation string // of the reply, if it is not in English
	Sighting    *Report
	// NobodyThere means they found nobody where they were sent.
	NobodyThere bool
}

// Report is a sighting the way a script describes it.
type Report struct {
	Place      string
	Point      domain.Point
	Ago        time.Duration
	Direction  string
	Appearance domain.Match
	Certainty  domain.Certainty
}

// Understander looks up each sentence in its answers.
type Understander struct {
	// ThinkTime imitates the delay of a real model.
	ThinkTime time.Duration

	mu      sync.Mutex
	answers map[string]Answer
}

var _ session.Understander = (*Understander)(nil)

// Expect prepares the answer to a sentence.
func (u *Understander) Expect(text string, answer Answer) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.answers == nil {
		u.answers = make(map[string]Answer)
	}
	u.answers[text] = answer
}

// Understand returns the prepared answer, or an empty one.
func (u *Understander) Understand(ctx context.Context, turn session.Turn) (session.Understanding, error) {
	select {
	case <-time.After(u.ThinkTime):
	case <-ctx.Done():
		return session.Understanding{}, ctx.Err()
	}
	u.mu.Lock()
	answer := u.answers[turn.Text]
	u.mu.Unlock()
	understanding := session.Understanding{Reply: answer.Reply, Translation: answer.Translation, NobodyThere: answer.NobodyThere}
	if report := answer.Sighting; report != nil {
		understanding.Sighting = &session.Facts{
			Place: report.Place, Point: report.Point, SeenAt: turn.HeardAt.Add(-report.Ago),
			Direction: report.Direction, Appearance: report.Appearance, Certainty: report.Certainty,
		}
	}
	return understanding, nil
}
