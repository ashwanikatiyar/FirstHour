package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	dto "github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twilio"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twiml"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/socket"
)

// CallAnswerer connects an incoming call to a search.
type CallAnswerer interface {
	Answer(ctx context.Context, providerID string, from domain.PhoneNumber) (domain.Call, error)
	Choose(ctx context.Context, providerID, code string) (domain.Call, error)
}

// CallFinisher records how long a call lasted.
type CallFinisher interface {
	Finished(ctx context.Context, providerID string, lasted time.Duration) error
}

// FamilyConnector brings a relative into a finder's call.
type FamilyConnector interface {
	CallFamily(ctx context.Context, providerID string) (service.FamilyCall, error)
	FamilySearch(ctx context.Context, providerID string) (domain.Search, error)
	FamilyJoined(ctx context.Context, providerID string) error
	FamilyLeft(ctx context.Context, providerID string, lasted time.Duration) (talked bool, err error)
}

// SignUps handles codes about joining and leaving the list of neighbors.
type SignUps interface {
	Enter(ctx context.Context, code string, from domain.PhoneNumber) (service.SignUpOutcome, error)
}

// PhoneCalls is what the handler asks of the call service.
type PhoneCalls interface {
	CallAnswerer
	CallFinisher
	FamilyConnector
}

// LineRunner holds a conversation on an open relay socket.
type LineRunner interface {
	RunLine(ctx context.Context, connection socket.Socket) error
}

// Announcements are what a caller hears when the agent is not on the line.
type Announcements struct {
	AskCode   string // at the start of a call
	WrongCode string
	Closed    string // calls are switched off, or today's minutes are used up
	Broken    string // something went wrong
	// SignUp answers each outcome of joining or leaving.
	SignUp map[service.SignUpOutcome]string
	// FamilyMissed is for a finder whose family contact did not answer.
	FamilyMissed string
	// FamilyGreeting is for the relative, before they are connected.
	FamilyGreeting func(domain.Search) string
}

// TwilioSettings are the fixed facts the handler needs.
type TwilioSettings struct {
	AccountSID string
	Agent      twiml.Agent
	CodeURL    string
	Family     twiml.Relative
	// FamilyJoinedURL is called once a relative has pressed a key.
	FamilyJoinedURL string
	Words           Announcements
}

// Twilio answers Twilio's requests about calls. Every route must sit behind the
// signature check.
type Twilio struct {
	log      *slog.Logger
	calls    PhoneCalls
	lines    LineRunner
	signUps  SignUps // nil when this server has no community
	settings TwilioSettings
}

// NewTwilio builds the handler.
func NewTwilio(log *slog.Logger, calls PhoneCalls, lines LineRunner, signUps SignUps, settings TwilioSettings) *Twilio {
	return &Twilio{log: log, calls: calls, lines: lines, signUps: signUps, settings: settings}
}

// Inbound greets an incoming call and asks for a drill code. Like every answer
// here it always uses words, because an error status would make the caller hear
// a system message.
func (h *Twilio) Inbound(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	from, _ := domain.ParsePhoneNumber(webhook.From) // empty if the number is hidden
	call, err := h.calls.Answer(r.Context(), webhook.CallSID, from)
	if err != nil {
		h.turnAway(w, r, err)
		return
	}
	if call.SearchID != "" { // a neighbor calls back during a real search
		h.instruct(w, r, h.settings.Agent.Connect(string(call.ID)))
		return
	}
	h.instruct(w, r, twiml.AskForCode(h.settings.Words.AskCode, h.codeURL(1)))
}

// Code connects a caller to the drill they chose, or to a new one if they
// pressed nothing or cannot find the right code.
func (h *Twilio) Code(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	if done := h.signUp(w, r, webhook); done {
		return
	}
	attempt, _ := strconv.Atoi(r.URL.Query().Get(constants.QueryAttempt)) // signed, so it is our own number
	call, err := h.calls.Choose(r.Context(), webhook.CallSID, webhook.Digits)
	if apperror.CodeOf(err) == apperror.CodeNotFound && webhook.Digits != "" {
		if attempt < constants.PhoneCodeTries {
			h.instruct(w, r, twiml.AskForCode(h.settings.Words.WrongCode, h.codeURL(attempt+1)))
			return
		}
		call, err = h.calls.Choose(r.Context(), webhook.CallSID, "")
	}
	if err != nil {
		h.turnAway(w, r, err)
		return
	}
	h.instruct(w, r, h.settings.Agent.Connect(string(call.ID)))
}

// signUp answers a caller who joins or leaves. It returns false if their code is
// about something else.
func (h *Twilio) signUp(w http.ResponseWriter, r *http.Request, webhook dto.Voice) (done bool) {
	if h.signUps == nil || webhook.Digits == "" {
		return false
	}
	from, _ := domain.ParsePhoneNumber(webhook.From) // not set if the number is hidden
	outcome, err := h.signUps.Enter(r.Context(), webhook.Digits, from)
	switch {
	case err != nil:
		h.turnAway(w, r, err)
	case outcome == service.SignUpNone:
		return false
	default:
		h.instruct(w, r, twiml.Goodbye(h.settings.Words.SignUp[outcome]))
	}
	return true
}

func (h *Twilio) codeURL(attempt int) string {
	return h.settings.CodeURL + "?" + url.Values{constants.QueryAttempt: {strconv.Itoa(attempt)}}.Encode()
}

func (h *Twilio) turnAway(w http.ResponseWriter, r *http.Request, err error) {
	if apperror.CodeOf(err) == apperror.CodeUnavailable {
		h.log.WarnContext(r.Context(), "turned a call away", slog.Any(constants.LogKeyError, err))
		h.instruct(w, r, twiml.Goodbye(h.settings.Words.Closed))
		return
	}
	h.log.ErrorContext(r.Context(), "could not answer a call", slog.Any(constants.LogKeyError, err))
	h.instruct(w, r, twiml.Goodbye(h.settings.Words.Broken))
}

// Ended runs when the agent has left a call. If the agent was cut off, the
// caller hears an apology instead of silence.
func (h *Twilio) Ended(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	// Some failures in the middle of a call are reported only by their code.
	if webhook.SessionStatus == constants.RelaySessionFailed || webhook.ErrorCode != "" || webhook.HandoffData == constants.RelayHandoffBroken {
		h.log.ErrorContext(r.Context(), "the relay failed during a call", slog.String("code", webhook.ErrorCode))
		h.instruct(w, r, twiml.Goodbye(h.settings.Words.Broken))
		return
	}
	if webhook.HandoffData == constants.RelayHandoffFamily {
		family, err := h.calls.CallFamily(r.Context(), webhook.CallSID)
		if err != nil {
			h.log.ErrorContext(r.Context(), "could not call the family", slog.Any(constants.LogKeyError, err))
			h.instruct(w, r, twiml.Goodbye(h.settings.Words.FamilyMissed))
			return
		}
		h.instruct(w, r, h.settings.Family.Call(family.To.E164(), family.MaxLength))
		return
	}
	h.instruct(w, r, twiml.Goodbye(""))
}

// FamilyGreeting tells a relative who has picked up what this is about. They are
// connected only if they press a key, which voicemail cannot do.
func (h *Twilio) FamilyGreeting(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	search, err := h.calls.FamilySearch(r.Context(), webhook.ParentCallSID)
	if err != nil {
		h.turnAway(w, r, err)
		return
	}
	h.instruct(w, r, twiml.AskForKey(h.settings.Words.FamilyGreeting(search), h.settings.FamilyJoinedURL))
}

// FamilyJoined runs when they have pressed it.
func (h *Twilio) FamilyJoined(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	if err := h.calls.FamilyJoined(r.Context(), webhook.ParentCallSID); err != nil {
		h.log.ErrorContext(r.Context(), "could not record that the family joined", slog.Any(constants.LogKeyError, err))
	}
	h.instruct(w, r, twiml.Continue()) // they talk even if the page never shows it
}

// FamilyEnded runs when the family has hung up, or could not be reached.
func (h *Twilio) FamilyEnded(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	talked, err := h.calls.FamilyLeft(r.Context(), webhook.CallSID, webhook.DialCallDuration)
	if err != nil {
		h.log.ErrorContext(r.Context(), "could not record the family's minutes", slog.Any(constants.LogKeyError, err))
	}
	if talked {
		h.instruct(w, r, twiml.Goodbye(""))
		return
	}
	h.instruct(w, r, twiml.Goodbye(h.settings.Words.FamilyMissed))
}

// Status runs when a call is completely over, or was never answered.
func (h *Twilio) Status(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	if slices.Contains(constants.TwilioFinalStatuses, webhook.CallStatus) {
		if err := h.calls.Finished(r.Context(), webhook.CallSID, webhook.CallDuration); err != nil {
			h.log.WarnContext(r.Context(), "could not record the end of a call", slog.Any(constants.LogKeyError, err))
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// Relay carries one conversation, for as long as it lasts.
func (h *Twilio) Relay(w http.ResponseWriter, r *http.Request) {
	connection, err := socket.Accept(w, r, constants.RelayMaxMessageBytes)
	if err != nil { // Accept has already answered the request
		h.log.WarnContext(r.Context(), "could not open a relay socket", slog.Any(constants.LogKeyError, err))
		return
	}
	defer func() { _ = connection.Close() }()
	if err := h.lines.RunLine(r.Context(), connection); err != nil {
		h.log.ErrorContext(r.Context(), "a call ended with an error", slog.Any(constants.LogKeyError, err))
	}
}

// decode reads a webhook and refuses one about another account.
func (h *Twilio) decode(w http.ResponseWriter, r *http.Request) (dto.Voice, bool) {
	webhook := dto.DecodeVoice(r.PostForm)
	if webhook.AccountSID != h.settings.AccountSID || webhook.CallSID == "" {
		h.log.WarnContext(r.Context(), "refused a webhook about an unknown call")
		w.WriteHeader(http.StatusBadRequest)
		return dto.Voice{}, false
	}
	*r = *r.WithContext(logger.With(r.Context(), slog.String(constants.LogKeyProviderID, webhook.CallSID)))
	return webhook, true
}

func (h *Twilio) instruct(w http.ResponseWriter, r *http.Request, response twiml.Response) {
	body, err := response.Encode()
	if err == nil {
		err = httpx.WriteXML(w, http.StatusOK, body)
	}
	if err != nil {
		h.log.WarnContext(r.Context(), "could not write response", slog.Any(constants.LogKeyError, err))
	}
}
