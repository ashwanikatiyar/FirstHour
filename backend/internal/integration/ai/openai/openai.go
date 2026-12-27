// Package openai understands callers with any AI model that speaks the OpenAI
// chat format, which includes Nebius Token Factory.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/ai"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
)

var errUnusable = errors.New("the AI model gave no usable answer")

// Settings choose the model.
type Settings struct {
	BaseURL         string
	APIKey          string
	Model           string
	ReasoningEffort string // empty for models that do not reason
}

// Understander turns speech into facts with an AI model.
type Understander struct {
	settings Settings
	http     *http.Client
}

var _ session.Understander = (*Understander)(nil)

// NewUnderstander builds an understander. The caller's context limits how long
// it may take.
func NewUnderstander(settings Settings) *Understander {
	return &Understander{settings: settings, http: &http.Client{}}
}

// Understand asks the model once. A second try would keep the caller waiting.
func (u *Understander) Understand(ctx context.Context, turn session.Turn) (session.Understanding, error) {
	content, err := u.ask(ctx, u.request(turn))
	if err != nil {
		return session.Understanding{}, err
	}
	var reading ai.Reading
	if err := json.Unmarshal([]byte(content), &reading); err != nil {
		return session.Understanding{}, errUnusable // the detail could quote the caller
	}
	understanding := check(reading, turn)
	if understanding.Reply == "" {
		return session.Understanding{}, errUnusable
	}
	return understanding, nil
}

func (u *Understander) request(turn session.Turn) ai.ChatRequest {
	messages := []ai.Message{{Role: constants.AIRoleSystem, Content: prompt.Listener(turn.Search, turn.Redirect, turn.Language, turn.HeardAt)}}
	for _, line := range turn.History {
		role := constants.AIRoleUser
		if line.ByAgent {
			role = constants.AIRoleAssistant
		}
		messages = append(messages, ai.Message{Role: role, Content: line.Text})
	}
	places := make([]string, 0, len(turn.Search.Landmarks))
	for _, landmark := range turn.Search.Landmarks {
		places = append(places, string(landmark.ID))
	}
	return ai.ChatRequest{
		Model:           u.settings.Model,
		Messages:        append(messages, ai.Message{Role: constants.AIRoleUser, Content: turn.Text}),
		MaxTokens:       constants.AIMaxTokens,
		Temperature:     constants.AITemperature,
		ReasoningEffort: u.settings.ReasoningEffort,
		ResponseFormat:  ai.ReadingFormat(places),
	}
}

func (u *Understander) ask(ctx context.Context, body ai.ChatRequest) (string, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("encode question: %w", err)
	}
	address, err := url.JoinPath(u.settings.BaseURL, "chat", "completions")
	if err != nil {
		return "", fmt.Errorf("build address: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(encoded))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	request.Header.Set(constants.HeaderContentType, constants.ContentTypeJSON)
	request.Header.Set(constants.HeaderAuthorization, constants.AuthorizationBearer+u.settings.APIKey)

	response, err := u.http.Do(request)
	if err != nil {
		return "", fmt.Errorf("reach the AI model: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the AI model answered with status %d", response.StatusCode)
	}
	var answer ai.ChatResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, constants.AIMaxResponseBytes)).Decode(&answer); err != nil {
		return "", fmt.Errorf("read the AI model's answer: %w", err)
	}
	if len(answer.Choices) == 0 {
		return "", errUnusable
	}
	return answer.Choices[0].Message.Content, nil
}

// check keeps only what makes sense for this search. A sighting needs a known
// place and a time; without them the reply asks for more.
func check(reading ai.Reading, turn session.Turn) session.Understanding {
	understanding := session.Understanding{Reply: clean(reading.Reply, constants.AIMaxReplyLength)}
	ago := time.Duration(reading.MinutesAgo) * time.Minute
	if place, known := landmark(turn.Search, reading.SightingPlace); known && reading.SawPerson && ago >= 0 && ago <= constants.AIOldestSighting {
		understanding.Sighting = &session.Facts{
			Place:      place.Name,
			Point:      place.Point,
			SeenAt:     turn.HeardAt.Add(-ago),
			Direction:  clean(reading.Direction, constants.AIMaxDetailLength),
			Appearance: appearance(reading.Appearance),
			Certainty:  certainty(reading.Certainty),
		}
	}
	if place, known := landmark(turn.Search, reading.CallerPlace); known && reading.OffersToLook {
		understanding.Offer = &session.Offer{Place: place.Name, Point: place.Point}
	}
	understanding.StopCalling = reading.StopCalling
	// Only somebody who was sent somewhere can say that it is empty.
	understanding.NobodyThere = reading.NobodyThere && turn.Redirect != nil && understanding.Sighting == nil
	return understanding
}

func landmark(search domain.Search, id string) (domain.Landmark, bool) {
	for _, landmark := range search.Landmarks {
		if string(landmark.ID) == id {
			return landmark, true
		}
	}
	return domain.Landmark{}, false
}

func appearance(value string) domain.Match {
	switch value {
	case constants.AIAppearanceMatches:
		return domain.MatchYes
	case constants.AIAppearanceDiffers:
		return domain.MatchNo
	}
	return domain.MatchUnknown
}

func certainty(value string) domain.Certainty {
	switch value {
	case constants.AICertaintySure:
		return domain.CertaintySure
	case constants.AICertaintyUnsure:
		return domain.CertaintyUnsure
	}
	return domain.CertaintyUnknown
}

// clean makes text safe to say: one line, no symbols a voice would read out,
// and not too long. A long text is cut at the end of a sentence if possible.
func clean(text string, limit int) string {
	text = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if strings.ContainsRune("*_#`", r) { // text formatting
			return -1
		}
		if strings.ContainsRune("<>[]{}|\\", r) || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	text = string(runes[:limit])
	if end := strings.LastIndexAny(text, ".?!।"); end > 0 {
		_, size := utf8.DecodeRuneInString(text[end:])
		return text[:end+size]
	}
	return text[:max(strings.LastIndex(text, " "), 0)]
}
