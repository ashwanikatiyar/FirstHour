// Package prompt holds everything the agent says in fixed words.
package prompt

import (
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

// Wording. The agent says it is an AI in its first sentence, and a drill is
// announced as a drill.
const (
	openingReal  = "Hi, I'm FirstHour, an AI assistant helping a family look for %s, who is missing. %s has %s. Have you seen anyone like that?"
	openingDrill = "Hi, I'm FirstHour, an AI assistant. This is only a practice drill. We're looking for %s, who has %s. Have you seen anyone like that?"

	redirectCheck     = "One moment, I have news. %s may have just been seen at %s. Could you look there now?"
	redirectConfirmed = "One moment, I have good news. Two people have now seen %s at %s. Please head there calmly, and call 911 if anyone needs help."

	closed = "Thank you for calling FirstHour. The demo line is resting right now. If someone is missing or in danger, please hang up and call 911."
	broken = "I'm sorry, FirstHour has a technical problem and has to go. If someone is in danger, please call 911."

	stillThere = "Are you still there?"
	goodbye    = "I have to go now. Thank you for helping. If someone is in danger, please call 911. Goodbye."

	didNotCatch = "Sorry, I missed that. Could you say it once more?"
)

// English is the phrasebook in English.
type English struct{}

// Opening is the first thing a neighbor hears.
func (English) Opening(search domain.Search) string {
	name, appearance := search.Subject.Name, search.Subject.Appearance
	if search.IsDrill {
		return fmt.Sprintf(openingDrill, name, appearance)
	}
	return fmt.Sprintf(openingReal, name, name, appearance)
}

// Redirect tells a searcher where to go. It names the place and nothing about
// who reported it.
func (English) Redirect(subject domain.Subject, redirect domain.Redirect) string {
	if redirect.Confirmed {
		return fmt.Sprintf(redirectConfirmed, subject.Name, redirect.Place)
	}
	return fmt.Sprintf(redirectCheck, subject.Name, redirect.Place)
}

// Closed is for callers when no calls are taken.
func (English) Closed() string { return closed }

// Broken is for callers when the agent cannot go on.
func (English) Broken() string { return broken }

// StillThere asks a silent caller if they are on the line.
func (English) StillThere() string { return stillThere }

// Goodbye is said before the agent ends a call.
func (English) Goodbye() string { return goodbye }

// DidNotCatch asks the caller to repeat themselves.
func (English) DidNotCatch() string { return didNotCatch }
