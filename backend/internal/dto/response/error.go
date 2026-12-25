// Package response defines the bodies the API sends.
package response

// Error is the single shape of every failed API response.
type Error struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail explains one failure.
type ErrorDetail struct {
	Code      string       `json:"code"`
	Message   string       `json:"message"`
	RequestID string       `json:"request_id"`
	Fields    []FieldError `json:"fields"`
}

// FieldError explains one invalid input field.
type FieldError struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}
