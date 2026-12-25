// Package httpx encodes and decodes HTTP bodies.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
)

// WriteJSON sends body as JSON. The body is encoded before the status is sent,
// so an encoding failure can never produce a half-written success response.
func WriteJSON(w http.ResponseWriter, status int, body any) error {
	encoded, err := json.Marshal(body)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return err
	}
	return write(w, status, constants.ContentTypeJSON, append(encoded, '\n'))
}

// WriteXML sends a body that is already encoded as XML.
func WriteXML(w http.ResponseWriter, status int, body []byte) error {
	return write(w, status, constants.ContentTypeXML, body)
}

func write(w http.ResponseWriter, status int, contentType string, body []byte) error {
	w.Header().Set(constants.HeaderContentType, contentType)
	w.Header().Set(constants.HeaderCacheControl, constants.CacheControlNoStore)
	w.WriteHeader(status)
	_, err := w.Write(body)
	return err
}

// ReadJSON reads one JSON value into body. It refuses anything else, so a
// misspelled field is reported instead of ignored.
func ReadJSON(w http.ResponseWriter, r *http.Request, body any) error {
	kind, _, err := mime.ParseMediaType(r.Header.Get(constants.HeaderContentType))
	if err != nil || kind != constants.MediaTypeJSON {
		return apperror.Invalid("The request must be JSON.")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, constants.RequestMaxBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(body); err != nil {
		return apperror.Wrap(err, apperror.CodeInvalidInput, "The request could not be read.")
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return apperror.Invalid("The request must hold a single JSON value.")
	}
	return nil
}
