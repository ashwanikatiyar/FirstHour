package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/request"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
)

// Searcher runs searches for real people.
type Searcher interface {
	Start(ctx context.Context, request domain.SearchRequest) (domain.Search, error)
	Close(ctx context.Context, id domain.SearchID) error
}

// Tokens makes and checks what allows somebody to see one search.
type Tokens interface {
	TokenSigner
	TokenVerifier
}

// Search answers the family's page.
type Search struct {
	log      *slog.Logger
	searches Searcher // nil when this server has no community
	tokens   Tokens
}

// NewSearch builds the handler.
func NewSearch(log *slog.Logger, searches Searcher, tokens Tokens) *Search {
	return &Search{log: log, searches: searches, tokens: tokens}
}

// Start begins a real search.
func (h *Search) Start(w http.ResponseWriter, r *http.Request) {
	if h.searches == nil {
		writeError(h.log, w, r, errNoCommunity)
		return
	}
	var body request.StartSearch
	if err := httpx.ReadJSON(w, r, &body); err != nil {
		writeError(h.log, w, r, err)
		return
	}
	search, err := h.searches.Start(r.Context(), mapper.SearchRequestFromDTO(body))
	if err != nil {
		writeError(h.log, w, r, err)
		return
	}
	token := h.tokens.Sign(string(search.ID), time.Now().Add(constants.SearchLongest))
	writeJSON(h.log, w, r, http.StatusCreated, mapper.SearchToDTO(search, token))
}

// Close ends a search, for whoever started it.
func (h *Search) Close(w http.ResponseWriter, r *http.Request) {
	if h.searches == nil {
		writeError(h.log, w, r, errNoCommunity)
		return
	}
	var body request.CloseSearch
	if err := httpx.ReadJSON(w, r, &body); err != nil {
		writeError(h.log, w, r, err)
		return
	}
	id := r.PathValue(constants.PathValueID)
	if !h.tokens.Verify(body.Token, id, time.Now()) {
		writeError(h.log, w, r, apperror.New(apperror.CodeForbidden, "This link does not work any more."))
		return
	}
	if err := h.searches.Close(r.Context(), domain.SearchID(id)); err != nil {
		writeError(h.log, w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
