// Package apperror defines the typed errors that services return.
package apperror

import (
	"errors"
	"fmt"
)

// Code identifies a kind of failure. Clients may rely on it.
type Code string

// Codes used across the service.
const (
	CodeInternal     Code = "INTERNAL"
	CodeInvalidInput Code = "INVALID_INPUT"
	CodeNotFound     Code = "NOT_FOUND"
	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeForbidden    Code = "FORBIDDEN"
	CodeConflict     Code = "CONFLICT"
	CodeRateLimited  Code = "RATE_LIMITED"
	CodeUnavailable  Code = "UNAVAILABLE"
)

// Field describes one invalid input field.
type Field struct {
	Name   string
	Reason string
}

// Error carries a code, a message that is safe to show, and a private cause.
type Error struct {
	Code    Code
	Message string
	Fields  []Field
	cause   error
}

// New creates an error with a message that is safe to show to a client.
func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// Wrap creates an error that keeps its cause for the logs.
func Wrap(cause error, code Code, message string) *Error {
	return &Error{Code: code, Message: message, cause: cause}
}

// Invalid creates an input error that lists the fields at fault.
func Invalid(message string, fields ...Field) *Error {
	return &Error{Code: CodeInvalidInput, Message: message, Fields: fields}
}

// Error describes the failure for logs, including the private cause.
func (e *Error) Error() string {
	if e.cause == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.cause)
}

// Unwrap returns the cause.
func (e *Error) Unwrap() error { return e.cause }

// CodeOf returns the code of err, or CodeInternal if err has none.
func CodeOf(err error) Code {
	var typed *Error
	if errors.As(err, &typed) {
		return typed.Code
	}
	return CodeInternal
}
