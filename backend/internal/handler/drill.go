package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/request"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
)

// DrillCreator starts practice searches.
type DrillCreator interface {
	Create(ctx context.Context, cast domain.Cast) (domain.Drill, error)
}

// PhoneStatus reports whether calls are being taken.
type PhoneStatus interface {
	Open(ctx context.Context) (bool, error)
}

// TokenSigner makes tokens for viewers.
type TokenSigner interface {
	Sign(subject string, expires time.Time) string
}

// Drill answers the drill page.
type Drill struct {
	log    *slog.Logger
	drills DrillCreator
	tokens TokenSigner
	phone  PhoneStatus // nil when no phone account is set up
	number string
}

// NewDrill builds the handler. Number is the one callers dial.
func NewDrill(log *slog.Logger, drills DrillCreator, tokens TokenSigner, phone PhoneStatus, number string) *Drill {
	return &Drill{log: log, drills: drills, tokens: tokens, phone: phone, number: number}
}

// Create starts a drill.
func (h *Drill) Create(w http.ResponseWriter, r *http.Request) {
	var body request.CreateDrill
	if err := httpx.ReadJSON(w, r, &body); err != nil {
		writeError(h.log, w, r, err)
		return
	}
	cast, err := mapper.CastFromDTO(body)
	if err != nil {
		writeError(h.log, w, r, err)
		return
	}
	drill, err := h.drills.Create(r.Context(), cast)
	if err != nil {
		writeError(h.log, w, r, err)
		return
	}
	token := h.tokens.Sign(string(drill.SearchID), time.Now().Add(constants.ViewTokenLifetime))
	writeJSON(h.log, w, r, http.StatusCreated, mapper.DrillToDTO(drill, token))
}

// Phone says which number to call and whether it is answered.
func (h *Drill) Phone(w http.ResponseWriter, r *http.Request) {
	body := response.Phone{Number: h.number}
	if h.phone != nil {
		open, err := h.phone.Open(r.Context())
		if err != nil {
			writeError(h.log, w, r, err)
			return
		}
		body.Open = open
	}
	writeJSON(h.log, w, r, http.StatusOK, body)
}
