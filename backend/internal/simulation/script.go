// Package simulation plays simulated people. They talk to the same engine as
// real callers, so what a drill shows is how the service behaves.
package simulation

import (
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/ai/scripted"
)

// idleEvery is how often somebody who is walking around says so.
const idleEvery = 35 * time.Second

// Script is what a group of simulated people do.
type Script struct {
	Length       time.Duration
	Participants []Participant
}

// Participant is one simulated person on a call.
type Participant struct {
	Name     string
	At       *domain.Point // where they are when the call starts, if known
	Searches bool          // they are out looking from the start
	Language domain.Language
	Lines    []Line
	// Idle is what they say now and then while they wait to be sent somewhere.
	Idle      string
	IdleReply string
}

// Line is something a participant says, and what the AI makes of it.
type Line struct {
	// At is when they say it, counted from the start.
	At time.Duration
	// AfterRedirect makes At count from the moment they hear a redirect instead,
	// and moves any sighting to the place they were sent to.
	AfterRedirect bool
	Text          string
	// Translation is the same in English, if Text is in another language.
	Translation string
	Answer      scripted.Answer
}

// Everyone is the full practice search. Every person and place is fictional.
//
// A baker reports a sighting in Spanish while a searcher on another call is in the middle
// of a sentence. A prank report arrives as well, and must move nobody.
func Everyone() Script {
	daniel, mei := helpers()
	daniel.Lines = append([]Line{{
		At:     19 * time.Second,
		Text:   "I haven't seen him yet, but I've checked the front of the library and the parking lot, and now I'm walking around to the back.",
		Answer: scripted.Answer{Reply: "Great, thank you."},
	}}, daniel.Lines...)
	mei.Lines = []Line{{
		At:     15 * time.Second,
		Text:   "I'm at the station now. No sign of him on this side, but I'll keep looking.",
		Answer: scripted.Answer{Reply: "Thank you. Please stay on the line."},
	}}
	return Script{
		Length: 75 * time.Second,
		Participants: []Participant{
			{
				Name: "Rosa", At: &drill.BakeryAt, Language: domain.Spanish,
				Lines: []Line{{
					At:          14 * time.Second,
					Text:        "Sí, un señor con un suéter azul pasó por mi ventana hace unos cinco minutos, hacia la puerta del parque.",
					Translation: "Yes, a man in a blue cardigan walked past my window about five minutes ago, toward the park gate.",
					Answer: scripted.Answer{
						Reply:       "Gracias, eso ayuda mucho.",
						Translation: "Thank you, that really helps.",
						Sighting: &scripted.Report{
							Place: "the park gate", Point: drill.ParkAt, Ago: 5 * time.Minute, Direction: "north",
							Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
						},
					},
				}},
			},
			daniel,
			mei,
			{
				Name: "Leo",
				Lines: []Line{{
					At:   15 * time.Second,
					Text: "Yeah, I saw him at the airport two minutes ago.",
					Answer: scripted.Answer{
						Reply: "Thank you. I've written that down.",
						Sighting: &scripted.Report{
							Place: "the airport", Point: drill.Offset(28_000, -9_000), Ago: 2 * time.Minute,
							Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
						},
					},
				}},
			},
		},
	}
}

// Helpers are two searchers who react to whatever a real caller reports.
func Helpers() Script {
	daniel, mei := helpers()
	return Script{Length: 4 * time.Minute, Participants: []Participant{daniel, mei}}
}

func helpers() (daniel, mei Participant) {
	found := []Line{{
		At: 5 * time.Second, AfterRedirect: true,
		Text: "I see him! He's sitting on a bench, right here.",
		Answer: scripted.Answer{
			Reply: "Wonderful. Thank you for finding him.",
			Sighting: &scripted.Report{
				Appearance: domain.MatchYes, Certainty: domain.CertaintySure,
			},
		},
	}}
	const reply = "Thank you. Please stay on the line."
	daniel = Participant{Name: "Daniel", At: &drill.LibraryAt, Searches: true, Lines: found, Idle: "Nothing yet. I'm still looking around the library.", IdleReply: reply}
	mei = Participant{Name: "Mei", At: &drill.StationAt, Searches: true, Lines: found, Idle: "No sign of him at the station so far.", IdleReply: reply}
	return daniel, mei
}
