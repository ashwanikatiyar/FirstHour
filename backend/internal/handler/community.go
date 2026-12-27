package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/request"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
)

// Enroller lets neighbors join a community.
type Enroller interface {
	Community() domain.Community
	Begin(ctx context.Context, signUp domain.SignUp) (domain.SignUp, error)
}

// Community answers the sign-up page.
type Community struct {
	log      *slog.Logger
	enroller Enroller // nil when this server has no community
	consent  response.Consent
	number   string
}

// NewCommunity builds the handler. Number is the one that confirms a sign-up.
func NewCommunity(log *slog.Logger, enroller Enroller, consent response.Consent, number string) *Community {
	return &Community{log: log, enroller: enroller, consent: consent, number: number}
}

var errNoCommunity = apperror.New(apperror.CodeNotFound, "This demo has no real community, so nobody can sign up and no phone numbers are collected.")

// Show describes the community and what neighbors agree to.
func (h *Community) Show(w http.ResponseWriter, r *http.Request) {
	if h.enroller == nil {
		writeError(h.log, w, r, errNoCommunity)
		return
	}
	writeJSON(h.log, w, r, http.StatusOK, mapper.CommunityToDTO(h.enroller.Community(), h.consent))
}

// Join begins a sign-up, which is finished by phone.
func (h *Community) Join(w http.ResponseWriter, r *http.Request) {
	if h.enroller == nil {
		writeError(h.log, w, r, errNoCommunity)
		return
	}
	var body request.CreateNeighbor
	if err := httpx.ReadJSON(w, r, &body); err != nil {
		writeError(h.log, w, r, err)
		return
	}
	signUp, err := h.enroller.Begin(r.Context(), mapper.SignUpFromDTO(body))
	if err != nil {
		writeError(h.log, w, r, err)
		return
	}
	writeJSON(h.log, w, r, http.StatusCreated, mapper.SignUpToDTO(signUp, h.number))
}
