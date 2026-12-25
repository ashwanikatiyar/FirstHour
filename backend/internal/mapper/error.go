// Package mapper converts between boundary types and domain types.
package mapper

import (
	"errors"
	"net/http"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
)

const genericMessage = "Something went wrong. Please try again."

var statusByCode = map[apperror.Code]int{
	apperror.CodeInternal:     http.StatusInternalServerError,
	apperror.CodeInvalidInput: http.StatusBadRequest,
	apperror.CodeNotFound:     http.StatusNotFound,
	apperror.CodeUnauthorized: http.StatusUnauthorized,
	apperror.CodeForbidden:    http.StatusForbidden,
	apperror.CodeConflict:     http.StatusConflict,
	apperror.CodeRateLimited:  http.StatusTooManyRequests,
	apperror.CodeUnavailable:  http.StatusServiceUnavailable,
}

// ErrorToResponse is the only place that turns an error into an HTTP status and
// body. An unexpected error is reported without any detail.
func ErrorToResponse(err error, requestID string) (int, response.Error) {
	detail := response.ErrorDetail{
		Code:      string(apperror.CodeInternal),
		Message:   genericMessage,
		RequestID: requestID,
		Fields:    []response.FieldError{},
	}

	var typed *apperror.Error
	if !errors.As(err, &typed) || typed.Code == apperror.CodeInternal {
		return http.StatusInternalServerError, response.Error{Error: detail}
	}
	status, known := statusByCode[typed.Code]
	if !known {
		return http.StatusInternalServerError, response.Error{Error: detail}
	}

	detail.Code = string(typed.Code)
	detail.Message = typed.Message
	for _, field := range typed.Fields {
		detail.Fields = append(detail.Fields, response.FieldError{Name: field.Name, Reason: field.Reason})
	}
	return status, response.Error{Error: detail}
}
