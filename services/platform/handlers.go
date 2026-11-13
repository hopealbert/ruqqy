// Shared handler helpers for the platform service (Phase 5).
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// fieldError is one entry of a VALIDATION_FAILED details array.
type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// writeValidationError writes a 400 VALIDATION_FAILED envelope.
func writeValidationError(w http.ResponseWriter, details []fieldError) {
	apierr.WriteError(w, apierr.CodeValidationFailed, "validation failed", http.StatusBadRequest, details)
}

// decodeJSONBody decodes a JSON request body with unknown fields
// rejected. On failure it writes a 400 VALIDATION_FAILED and returns
// false. (Same shape as the identity/learning services' decoder.)
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		msg := err.Error()
		if errors.Is(err, io.EOF) {
			msg = "request body is required"
		}
		writeValidationError(w, []fieldError{{Field: "body", Message: msg}})
		return false
	}
	// Reject a body holding more than one JSON value.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeValidationError(w, []fieldError{{Field: "body", Message: "request body must contain a single JSON object"}})
		return false
	}
	return true
}

// writeStoreError maps a store error to the API error envelope:
// ErrNotFound → 404 NOT_FOUND, anything else → 500 INTERNAL (logged,
// details never leaked).
func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
	default:
		s.Log.Error("store error", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
	}
}

// parsePagination parses ?cursor=&limit= from the query string. A
// non-integer limit is 400; limit is clamped to 1..100 (default 20)
// by clampLimit in pagination.go.
func parsePagination(r *http.Request) (cursor string, limit int, ok bool) {
	cursor = r.URL.Query().Get("cursor")
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return cursor, 20, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return "", 0, false
	}
	return cursor, n, true
}

// parseLimitQuery is parsePagination's limit half, for handlers that
// only need a limit.
func parseLimitQuery(r *http.Request, def int) (int, bool) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	return n, true
}

// validEmail is a minimal email shape check (one "@" with non-empty
// local and domain parts). It is a validation gate, not an RFC
// parser; delivery-time verification belongs to the mail provider.
func validEmail(email string) bool {
	if email == "" {
		return false
	}
	at := -1
	for i := 0; i < len(email); i++ {
		if email[i] == '@' {
			if at != -1 {
				return false
			}
			at = i
		}
	}
	return at > 0 && at < len(email)-1
}
