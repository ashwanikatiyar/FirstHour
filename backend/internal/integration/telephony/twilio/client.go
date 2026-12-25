package twilio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	dto "github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twilio"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twiml"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
)

// Settings are what the client needs to place calls.
type Settings struct {
	BaseURL    string // the API's address
	AccountSID string
	AuthToken  string
	From       domain.PhoneNumber
	RelayURL   string
	EndedURL   string
	StatusURL  string
	MaxLength  time.Duration // Twilio itself ends a call after this
}

// Client places calls through Twilio's REST API.
type Client struct {
	settings Settings
	http     *http.Client
}

var _ service.Dialer = (*Client)(nil)

// NewClient builds a client.
func NewClient(settings Settings) *Client {
	return &Client{settings: settings, http: &http.Client{Timeout: constants.TwilioTimeout}}
}

// Dial places one call. It never retries, because a request that seems to fail
// may still have rung somebody's phone.
func (c *Client) Dial(ctx context.Context, callID domain.CallID, to domain.PhoneNumber) (string, error) {
	instructions, err := twiml.ConnectAgent(c.settings.RelayURL, c.settings.EndedURL, string(callID)).Encode()
	if err != nil {
		return "", err
	}
	form := url.Values{
		"To":             {to.E164()},
		"From":           {c.settings.From.E164()},
		"Twiml":          {string(instructions)},
		"Timeout":        {strconv.Itoa(int(constants.TwilioRingFor.Seconds()))},
		"TimeLimit":      {strconv.Itoa(int(c.settings.MaxLength.Seconds()))},
		"StatusCallback": {c.settings.StatusURL},
	}
	address, err := url.JoinPath(c.settings.BaseURL, "2010-04-01", "Accounts", c.settings.AccountSID, "Calls.json")
	if err != nil {
		return "", fmt.Errorf("build address: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	request.Header.Set(constants.HeaderContentType, constants.ContentTypeForm)
	request.SetBasicAuth(c.settings.AccountSID, c.settings.AuthToken)

	response, err := c.http.Do(request)
	if err != nil {
		return "", fmt.Errorf("reach Twilio: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body := json.NewDecoder(io.LimitReader(response.Body, constants.TwilioMaxResponseBytes))

	if response.StatusCode != http.StatusCreated {
		var failure dto.Failure
		_ = body.Decode(&failure) // the status alone is still worth reporting
		return "", fmt.Errorf("twilio refused the call: status %d, code %d", response.StatusCode, failure.Code)
	}
	var call dto.Call
	if err := body.Decode(&call); err != nil || call.SID == "" {
		return "", fmt.Errorf("read Twilio's answer: %w", err)
	}
	return call.SID, nil
}
