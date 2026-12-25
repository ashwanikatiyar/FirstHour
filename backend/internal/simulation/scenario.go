// Package simulation runs a whole practice search with simulated calls. It uses
// the same engine as the server, so what it shows is how the service behaves.
package simulation

import (
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/ai/scripted"
)

// Scenario is a practice search.
type Scenario struct {
	Subject       domain.Subject
	LastSeen      domain.Point
	LastSeenPlace string
	LastSeenAgo   time.Duration
	Length        time.Duration
	Participants  []Participant
}

// Participant is one simulated person on a call.
type Participant struct {
	Name string
	// Position is set for people who are out looking.
	Position *domain.Point
	Lines    []Line
}

// Line is something a participant says, and what the AI makes of it.
type Line struct {
	// At is when they say it, counted from the start of the scenario.
	At time.Duration
	// AfterRedirect makes At count from the moment they hear a redirect instead.
	AfterRedirect bool
	Text          string
	Answer        scripted.Answer
}

const metersPerDegree = 111_195 // of latitude

func offset(from domain.Point, northMeters, eastMeters float64) domain.Point {
	return domain.Point{
		Latitude:  from.Latitude + northMeters/metersPerDegree,
		Longitude: from.Longitude + eastMeters/(metersPerDegree*0.777), // at 39 degrees north
	}
}

// Walter is the standard practice search. Every person and place is fictional.
//
// A baker reports a sighting while a searcher on another call is in the middle
// of a sentence. A prank report arrives as well, and must move nobody.
func Walter() Scenario {
	home := domain.Point{Latitude: 39.0300, Longitude: -94.5800}
	parkGate := offset(home, 700, 150)
	library, station := offset(home, 450, 200), offset(home, -600, -300)

	return Scenario{
		Subject:       domain.Subject{Name: "Walter", Appearance: "a blue cardigan and white hair"},
		LastSeen:      home,
		LastSeenPlace: "home",
		LastSeenAgo:   20 * time.Minute,
		Length:        60 * time.Second,
		Participants: []Participant{
			{
				Name: "Rosa, baker",
				Lines: []Line{{
					At:   14 * time.Second,
					Text: "Yes, a man in a blue cardigan walked past my window about five minutes ago, toward the park gate.",
					Answer: scripted.Answer{
						Reply: "Thank you, that really helps. I'm sending someone to look right now.",
						Sighting: &scripted.Report{
							Place: "the park gate", Point: parkGate, Ago: 5 * time.Minute, Direction: "north",
							Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
						},
					},
				}},
			},
			{
				Name: "Daniel, searcher", Position: &library,
				Lines: []Line{
					{
						At:     19 * time.Second,
						Text:   "I haven't seen him yet, but I've checked the front of the library and the parking lot, and now I'm walking around to the back.",
						Answer: scripted.Answer{Reply: "Great, thank you."},
					},
					{
						At: 5 * time.Second, AfterRedirect: true,
						Text: "I see him! He's sitting on the bench by the park gate.",
						Answer: scripted.Answer{
							Reply: "Wonderful. Please stay near him, speak calmly from the front, and call 911 if he needs help.",
							Sighting: &scripted.Report{
								Place: "the bench by the park gate", Point: parkGate,
								Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
							},
						},
					},
				},
			},
			{
				Name: "Mei, searcher", Position: &station,
				Lines: []Line{{
					At:     15 * time.Second,
					Text:   "No, sorry, but I can look around the station.",
					Answer: scripted.Answer{Reply: "That would help a lot. Please stay on the line."},
				}},
			},
			{
				Name: "Leo, prank caller",
				Lines: []Line{{
					At:   15 * time.Second,
					Text: "Yeah, I saw him at the airport two minutes ago.",
					Answer: scripted.Answer{
						Reply: "Thank you. I've written that down.",
						Sighting: &scripted.Report{
							Place: "the airport", Point: offset(home, 28_000, -9_000), Ago: 2 * time.Minute,
							Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
						},
					},
				}},
			},
		},
	}
}
