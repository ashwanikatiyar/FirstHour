// Package prompt holds everything the agent says in fixed words, and what the AI
// model is told.
package prompt

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

// Book is what the agent says in one language. In every language it says that it
// is an AI in its first sentence, and it announces a drill as a drill.
//
// In the texts, %[1]s is the missing person's name. %[2]s is their appearance in
// an opening, and a place everywhere else.
type Book struct {
	openingReal  string
	openingDrill string

	look          string
	check         string
	confirmed     string
	thanks        string
	coachApproach string
	coachStay     string
	family        string

	stillThere  string
	goodbye     string
	searchOver  string
	removed     string
	didNotCatch string

	// tidy repairs grammar that depends on the words put into a text.
	tidy *strings.Replacer
}

// In returns the phrasebook of a language, or the English one if there is none.
func In(language domain.Language) Book {
	switch language {
	case domain.Spanish:
		return spanish
	case domain.Hindi:
		return hindi
	case domain.English:
	}
	return english
}

// Opening is the first thing a neighbor hears.
func (b Book) Opening(subject domain.Subject, drill bool) string {
	if drill {
		return b.fill(b.openingDrill, subject.Name, subject.Appearance)
	}
	return b.fill(b.openingReal, subject.Name, subject.Appearance)
}

// Redirect passes on news about a place. It says nothing about who reported it.
func (b Book) Redirect(subject domain.Subject, news domain.News, place string) string {
	switch news {
	case domain.NewsLook:
		return b.fill(b.look, subject.Name, place)
	case domain.NewsConfirmed:
		return b.fill(b.confirmed, subject.Name, place)
	case domain.NewsThanks:
		return b.fill(b.thanks, subject.Name, place)
	case domain.NewsCoach:
		return join(b.fill(b.coachApproach, subject.Name), subject.Calming, b.coachStay)
	case domain.NewsCheck, domain.NewsFamily: // see Family
	}
	return b.fill(b.check, subject.Name, place)
}

// Family announces that the caller will be connected with a relative.
func (b Book) Family(subject domain.Subject, relative string) string {
	return b.fill(b.family, subject.Name, relative)
}

// StillThere asks a silent caller if they are on the line.
func (b Book) StillThere() string { return b.stillThere }

// Goodbye is said before the agent ends a call.
func (b Book) Goodbye() string { return b.goodbye }

// SearchOver is said when the family has ended the search.
func (b Book) SearchOver(subject domain.Subject) string { return b.fill(b.searchOver, subject.Name) }

// Removed is said to somebody who asked not to be called again.
func (b Book) Removed() string { return b.removed }

// DidNotCatch asks the caller to repeat themselves.
func (b Book) DidNotCatch() string { return b.didNotCatch }

func (b Book) fill(text string, words ...any) string {
	filled := fmt.Sprintf(text, words...)
	if b.tidy != nil {
		return b.tidy.Replace(filled)
	}
	return filled
}

// join puts sentences together and leaves out empty ones.
func join(sentences ...string) string {
	kept := slices.DeleteFunc(sentences, func(sentence string) bool { return sentence == "" })
	return strings.Join(kept, " ")
}
