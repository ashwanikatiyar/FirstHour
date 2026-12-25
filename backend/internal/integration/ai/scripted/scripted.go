// Package scripted stands in for the AI model with prepared answers, so a whole
// search can run without a network or a bill.
package scripted

import (
	"context"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

// Answer is what the model would make of one sentence.
type Answer struct {
	Reply    string
	Sighting *Report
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
	Answers map[string]Answer
	// ThinkTime imitates the delay of a real model.
	ThinkTime time.Duration
}

var _ session.Understander = Understander{}

// Understand returns the prepared answer, or an empty one.
func (u Understander) Understand(ctx context.Context, turn session.Turn) (session.Understanding, error) {
	select {
	case <-time.After(u.ThinkTime):
	case <-ctx.Done():
		return session.Understanding{}, ctx.Err()
	}
	answer := u.Answers[turn.Text]
	understanding := session.Understanding{Reply: answer.Reply}
	if report := answer.Sighting; report != nil {
		understanding.Sighting = &session.Facts{
			Place: report.Place, Point: report.Point, SeenAt: turn.HeardAt.Add(-report.Ago),
			Direction: report.Direction, Appearance: report.Appearance, Certainty: report.Certainty,
		}
	}
	return understanding, nil
}
