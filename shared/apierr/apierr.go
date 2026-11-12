// Package apierr defines the API error/data envelope shared by every
// Ruqqi Academy Go service (see REBUILD-BACKEND-PLAN.md §7):
//
//	success: {"data": ...}
//	error:   {"error": {"code": "...", "message": "...", "details": ...}}
//
// Error codes are stable strings; clients must switch on Code, never on
// the human-readable message.
package apierr

import (
	"encoding/json"
	"net/http"
)

// Code is a stable, machine-readable error identifier.
type Code string

const (
	CodeUnauthenticated  Code = "UNAUTHENTICATED"
	CodeForbidden        Code = "FORBIDDEN"
	CodeNotFound         Code = "NOT_FOUND"
	CodeValidationFailed Code = "VALIDATION_FAILED"
	CodeConflict         Code = "CONFLICT"
	CodeRateLimited      Code = "RATE_LIMITED"
	CodeInternal         Code = "INTERNAL"
	CodeNotImplemented   Code = "NOT_IMPLEMENTED"
)

// ErrorBody is the payload inside the "error" key of an error envelope.
type ErrorBody struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ErrorEnvelope is the top-level shape of every error response.
type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

// DataEnvelope is the top-level shape of every success response.
type DataEnvelope struct {
	Data any `json:"data"`
}

// WriteJSON writes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes an error envelope. details is optional (nil omits it)
// and should carry structured, client-actionable information only —
// never stack traces, never secrets.
func WriteError(w http.ResponseWriter, code Code, message string, status int, details any) {
	WriteJSON(w, status, ErrorEnvelope{
		Error: ErrorBody{Code: code, Message: message, Details: details},
	})
}

// WriteData writes a success envelope.
func WriteData(w http.ResponseWriter, status int, data any) {
	WriteJSON(w, status, DataEnvelope{Data: data})
}
