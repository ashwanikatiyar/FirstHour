package domain

import (
	"slices"
	"strings"
)

// Language is a language the agent speaks.
type Language string

// Languages the agent speaks. English is used when nothing else is known.
const (
	English Language = "en"
	Spanish Language = "es"
	Hindi   Language = "hi"
)

// Languages lists every language the agent speaks.
func Languages() []Language { return []Language{English, Spanish, Hindi} }

// ParseLanguage reads a language tag such as "es" or "es-MX". It returns false
// for a language the agent does not speak.
func ParseLanguage(tag string) (Language, bool) {
	primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
	language := Language(primary)
	return language, slices.Contains(Languages(), language)
}

// In returns the subject's description in a language, or in English if nobody
// has translated it.
func (s Subject) In(language Language) Subject {
	if translated, found := s.Translations[language]; found {
		return translated
	}
	return s
}

// PlaceIn returns what a place is called in a language. A place that is not a
// landmark, or has no name in that language, keeps its English name.
func (s Search) PlaceIn(language Language, place string) string {
	for _, landmark := range s.Landmarks {
		if landmark.Name == place && landmark.Translations[language] != "" {
			return landmark.Translations[language]
		}
	}
	return place
}
