// Package httpx encodes and decodes HTTP bodies.
package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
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
