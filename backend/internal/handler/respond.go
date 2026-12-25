package handler

import (
	"log/slog"
	"net/http"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/requestid"
)

// writeJSON sends a response. A failure means the client has gone, so it is
// only logged.
func writeJSON(log *slog.Logger, w http.ResponseWriter, r *http.Request, status int, body any) {
	if err := httpx.WriteJSON(w, status, body); err != nil {
		log.WarnContext(r.Context(), "could not write response", slog.Any(constants.LogKeyError, err))
	}
}

// writeError sends an error and logs the ones nobody expected.
func writeError(log *slog.Logger, w http.ResponseWriter, r *http.Request, err error) {
	if apperror.CodeOf(err) == apperror.CodeInternal {
		log.ErrorContext(r.Context(), "request failed", slog.Any(constants.LogKeyError, err))
	}
	status, body := mapper.ErrorToResponse(err, requestid.From(r.Context()))
	writeJSON(log, w, r, status, body)
}
