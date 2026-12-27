// Package ai defines what is sent to and received from an AI model that speaks
// the OpenAI chat format.
package ai

import "github.com/ashwanikatiyar/FirstHour/backend/internal/constants"

type (
	// ChatRequest asks for one reply.
	ChatRequest struct {
		Model           string         `json:"model"`
		Messages        []Message      `json:"messages"`
		MaxTokens       int            `json:"max_tokens"`
		Temperature     float64        `json:"temperature"`
		ReasoningEffort string         `json:"reasoning_effort,omitempty"`
		ResponseFormat  ResponseFormat `json:"response_format"`
	}

	// Message is one part of the conversation.
	Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}

	// ResponseFormat makes the model answer with a fixed set of fields.
	ResponseFormat struct {
		Type       string     `json:"type"`
		JSONSchema JSONSchema `json:"json_schema"`
	}

	// JSONSchema names a schema.
	JSONSchema struct {
		Name   string `json:"name"`
		Strict bool   `json:"strict"`
		Schema Schema `json:"schema"`
	}

	// Schema is the part of JSON Schema this service uses.
	Schema struct {
		Type                 string            `json:"type"`
		Description          string            `json:"description,omitempty"`
		Enum                 []string          `json:"enum,omitempty"`
		Properties           map[string]Schema `json:"properties,omitempty"`
		Required             []string          `json:"required,omitempty"`
		AdditionalProperties *bool             `json:"additionalProperties,omitempty"`
	}

	// ChatResponse is the model's answer.
	ChatResponse struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	// Reading is what the model understood. The service checks every field again,
	// because a model can be wrong or be talked into something.
	Reading struct {
		Reply         string `json:"reply"`
		SawPerson     bool   `json:"saw_person"`
		SightingPlace string `json:"sighting_place"`
		MinutesAgo    int    `json:"minutes_ago"`
		Direction     string `json:"direction"`
		Appearance    string `json:"appearance"`
		Certainty     string `json:"certainty"`
		NobodyThere   bool   `json:"nobody_there"`
		StopCalling   bool   `json:"stop_calling"`
		OffersToLook  bool   `json:"offers_to_look"`
		CallerPlace   string `json:"caller_place"`
	}
)

// ReadingFormat describes Reading to the model. Places are the only ones it may
// name.
func ReadingFormat(places []string) ResponseFormat {
	closed := false
	known := append([]string{constants.AIPlaceUnknown}, places...)
	properties := map[string]Schema{
		"saw_person":     {Type: "boolean", Description: "true only if the caller says they saw, or see, the missing person"},
		"sighting_place": {Type: "string", Enum: known, Description: "where they saw the person"},
		"minutes_ago":    {Type: "integer", Description: "how many minutes ago that was; 0 if now, -1 if they did not say"},
		"direction":      {Type: "string", Description: "where the person was heading, in a few words, or empty"},
		"appearance":     {Type: "string", Enum: []string{constants.AIAppearanceMatches, constants.AIAppearanceDiffers, constants.AIUnknown}, Description: "whether what the caller described fits the missing person"},
		"certainty":      {Type: "string", Enum: []string{constants.AICertaintySure, constants.AICertaintyUnsure, constants.AIUnknown}},
		"nobody_there":   {Type: "boolean", Description: "true only if the caller reached the place they were asked to check and the person is not there"},
		"stop_calling":   {Type: "boolean", Description: "true only if the caller asks not to be called again"},
		"offers_to_look": {Type: "boolean", Description: "true if the caller agrees to go and look, or is already looking"},
		"caller_place":   {Type: "string", Enum: known, Description: "where the caller is now"},
		"reply":          {Type: "string", Description: "what to say next, in one or two short spoken sentences"},
	}
	return ResponseFormat{Type: "json_schema", JSONSchema: JSONSchema{
		Name: "reading", Strict: true,
		Schema: Schema{
			Type: "object", Properties: properties, AdditionalProperties: &closed,
			Required: []string{"saw_person", "sighting_place", "minutes_ago", "direction", "appearance", "certainty", "nobody_there", "stop_calling", "offers_to_look", "caller_place", "reply"},
		},
	}}
}
