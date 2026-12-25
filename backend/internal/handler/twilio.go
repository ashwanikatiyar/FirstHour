package handler

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	dto "github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twilio"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twiml"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/socket"
)

// CallAnswerer connects an incoming call to a search.
type CallAnswerer interface {
	Answer(ctx context.Context, providerID string) (domain.Call, error)
}

// CallFinisher records how long a call lasted.
type CallFinisher interface {
	Finished(ctx context.Context, providerID string, lasted time.Duration) error
}

// PhoneCalls is what the handler asks of the call service.
type PhoneCalls interface {
	CallAnswerer
	CallFinisher
}

// LineRunner holds a conversation on an open relay socket.
type LineRunner interface {
	RunLine(ctx context.Context, connection socket.Socket) error
}

// Apologies are the words for a caller the agent cannot talk to.
type Apologies struct {
	Closed string // calls are switched off, or today's minutes are used up
	Broken string // something went wrong
}

// TwilioSettings are the fixed facts the handler needs.
type TwilioSettings struct {
	AccountSID string
	RelayURL   string
	EndedURL   string
	Apologies  Apologies
}

// Twilio answers Twilio's requests about calls. Every route must sit behind the
// signature check.
type Twilio struct {
	log      *slog.Logger
	calls    PhoneCalls
	lines    LineRunner
	settings TwilioSettings
}

// NewTwilio builds the handler.
func NewTwilio(log *slog.Logger, calls PhoneCalls, lines LineRunner, settings TwilioSettings) *Twilio {
	return &Twilio{log: log, calls: calls, lines: lines, settings: settings}
}

// Inbound tells Twilio what to do with an incoming call. It always answers with
// words, because an error status would make the caller hear a system message.
func (h *Twilio) Inbound(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	call, err := h.calls.Answer(r.Context(), webhook.CallSID)
	switch {
	case err == nil:
		h.instruct(w, r, twiml.ConnectAgent(h.settings.RelayURL, h.settings.EndedURL, string(call.ID)))
	case apperror.CodeOf(err) == apperror.CodeUnavailable:
		h.log.WarnContext(r.Context(), "turned a call away", slog.Any(constants.LogKeyError, err))
		h.instruct(w, r, twiml.Goodbye(h.settings.Apologies.Closed))
	default:
		h.log.ErrorContext(r.Context(), "could not answer a call", slog.Any(constants.LogKeyError, err))
		h.instruct(w, r, twiml.Goodbye(h.settings.Apologies.Broken))
	}
}

// Ended runs when the agent has left a call. If the agent was cut off, the
// caller hears an apology instead of silence.
func (h *Twilio) Ended(w http.ResponseWriter, r *http.Request) {
	webhook, ok := h.decode(w, r)
	if !ok {
		return
	}
	if webhook.SessionStatus == constants.RelaySessionFailed {
		h.log.ErrorContext(r.Context(), "the relay failed during a call", slog.String("code", webhook.ErrorCode))
		h.instruct(w, r, twiml.Goodbye(h.settings.Apologies.Broken))
		return
	}
	h.instruct(w, r, twiml.Goodbye(""))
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
