// Package prompt holds everything the agent says in fixed words.
package prompt

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

// Wording. The agent says it is an AI in its first sentence, and a drill is
// announced as a drill.
const (
	openingReal  = "Hi, I'm FirstHour, an AI assistant helping a family look for %s, who is missing. %s has %s. Have you seen anyone like that?"
	openingDrill = "Hi, I'm FirstHour, an AI assistant. This is only a practice drill. We're looking for %s, who has %s. Have you seen anyone like that?"

	redirectLook      = "Thank you for helping. %s often goes to %s. Could you look there first?"
	redirectCheck     = "One moment, I have news. %s may have just been seen at %s. Could you look there now?"
	redirectConfirmed = "One moment, I have good news. Two people have now seen %s at %s. Please head there calmly, and call 911 if anyone needs help."

	closed = "Thank you for calling FirstHour. The demo line is resting right now. If someone is missing or in danger, please hang up and call 911."
	broken = "I'm sorry, FirstHour has a technical problem and has to go. If someone is in danger, please call 911."

	askCode   = "Welcome to FirstHour. If you have a drill code, enter its four digits now. If not, please wait."
	wrongCode = "I don't know that code. Please check it and enter the four digits again, or wait to start your own drill."

	stillThere = "Are you still there?"
	goodbye    = "I have to go now. Thank you for helping. If someone is in danger, please call 911. Goodbye."

	redirectThanks = "One moment, I have good news. A searcher has just found %s at %s, where you said. Thank you. Your call made the difference."

	coachApproach = "If you can see %s now, walk up slowly from the front and say your name."
	coachStay     = "Please stay close, without holding on, and call 911 if anyone is hurt."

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
	switch redirect.News {
	case domain.NewsThanks:
		return fmt.Sprintf(redirectThanks, subject.Name, redirect.Place)
	case domain.NewsConfirmed:
		return fmt.Sprintf(redirectConfirmed, subject.Name, redirect.Place)
	case domain.NewsCoach:
		return join(fmt.Sprintf(coachApproach, subject.Name), subject.Calming, coachStay)
	case domain.NewsLook:
		return fmt.Sprintf(redirectLook, subject.Name, redirect.Place)
	case domain.NewsCheck:
	}
	return fmt.Sprintf(redirectCheck, subject.Name, redirect.Place)
}

// AskCode greets a caller and asks which drill they are in.
func (English) AskCode() string { return askCode }

// WrongCode asks again.
func (English) WrongCode() string { return wrongCode }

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

// join puts sentences together and leaves out empty ones.
func join(sentences ...string) string {
	kept := slices.DeleteFunc(sentences, func(sentence string) bool { return sentence == "" })
	return strings.Join(kept, " ")
}
