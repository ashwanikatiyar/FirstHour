package prompt_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
)

// Whatever the language, nothing may be missing, and the rules hold: the agent
// says it is an AI, a drill is called a drill, and emergencies go to 911.
func TestEveryLanguageSaysEverything(t *testing.T) {
	search := drill.Walter(time.Now())
	promises := map[domain.Language]struct{ ai, drill string }{
		domain.English: {"AI assistant", "practice drill"},
		domain.Spanish: {"inteligencia artificial", "simulacro"},
		domain.Hindi:   {"ए आई", "अभ्यास"},
	}
	for _, language := range domain.Languages() {
		book, subject, promise := prompt.In(language), search.Subject.In(language), promises[language]
		place := search.PlaceIn(language, "the park gate")
		if language != domain.English && (place == "the park gate" || subject.Calming == search.Subject.Calming) {
			t.Errorf("%s: the drill is not translated", language)
		}
		says := map[string]struct {
			text string
			must []string
		}{
			"opening":       {book.Opening(subject, false), []string{promise.ai, subject.Name, subject.Appearance}},
			"drill opening": {book.Opening(subject, true), []string{promise.ai, promise.drill, subject.Name, subject.Appearance}},
			"look":          {book.Redirect(subject, domain.NewsLook, place), []string{subject.Name, place}},
			"check":         {book.Redirect(subject, domain.NewsCheck, place), []string{subject.Name, place}},
			"confirmed":     {book.Redirect(subject, domain.NewsConfirmed, place), []string{subject.Name, place, "911"}},
			"thanks":        {book.Redirect(subject, domain.NewsThanks, place), []string{subject.Name, place}},
			"coach":         {book.Redirect(subject, domain.NewsCoach, place), []string{subject.Name, subject.Calming, "911"}},
			"still there":   {book.StillThere(), []string{"?"}},
			"goodbye":       {book.Goodbye(), []string{"911"}},
			"search over":   {book.SearchOver(subject), []string{subject.Name}},
			"removed":       {book.Removed(), []string{" "}},
			"did not catch": {book.DidNotCatch(), []string{" "}},
		}
		for name, said := range says {
			for _, must := range said.must {
				if !strings.Contains(said.text, must) {
					t.Errorf("%s, %s: %q does not say %q", language, name, said.text, must)
				}
			}
			if strings.Contains(said.text, "%") {
				t.Errorf("%s, %s: %q has a gap", language, name, said.text)
			}
		}
	}
}

func TestSpanishJoinsWordsTheWayPeopleDo(t *testing.T) {
	said := prompt.In(domain.Spanish).Redirect(domain.Subject{Name: "el señor Ruiz"}, domain.NewsConfirmed, "el parque")
	if !strings.Contains(said, "visto al señor Ruiz en el parque") {
		t.Errorf("said %q", said)
	}
}
