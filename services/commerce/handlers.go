// Shared handler helpers for the commerce service.
//
// Handler contract:
//   - Server is struct{ Store Store; Catalogue CatalogueClient;
//     Learning LearningClient; Cfg Config; Log *slog.Logger }.
//   - currentUserID resolves the caller's user id from the verified
//     JWT claims (routes run behind withAuth); Sub must parse as a
//     UUID, otherwise 401.
//   - Error codes come from shared/apierr. There is no
//     SERVICE_UNAVAILABLE code in the envelope, so catalogue /
//     learning 502/503s use CodeInternal with the HTTP status
//     carrying the meaning (same convention as the learning service).
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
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
// false. (Same shape as the identity and learning services'
// decoders.)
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
// ErrNotFound → 404 NOT_FOUND, ErrConflict → 409 CONFLICT,
// ErrDiscountExhausted → 409 CONFLICT with the redemption message,
// anything else → 500 INTERNAL (logged, details never leaked).
func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
	case errors.Is(err, ErrConflict):
		apierr.WriteError(w, apierr.CodeConflict, "conflict", http.StatusConflict, nil)
	case errors.Is(err, ErrDiscountExhausted):
		apierr.WriteError(w, apierr.CodeConflict, errCodeMaxRedemptions, http.StatusConflict, nil)
	default:
		s.Log.Error("store error", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
	}
}

// pagedEnvelope is the success envelope for paginated lists: the
// spec puts next_cursor at the top level next to data (null when
// there is no further page). apierr.WriteData only writes {"data":
// ...}, so list handlers use this shape via apierr.WriteJSON
// instead. (Same shape as the catalogue service.)
type pagedEnvelope struct {
	Data       any     `json:"data"`
	NextCursor *string `json:"next_cursor"`
}

// writePaged writes a paginated list response. An empty next cursor
// from the store means "no further page" and is rendered as null.
func writePaged(w http.ResponseWriter, data any, nextCursor string) {
	var nc *string
	if nextCursor != "" {
		nc = &nextCursor
	}
	apierr.WriteJSON(w, http.StatusOK, pagedEnvelope{Data: data, NextCursor: nc})
}

// parsePagination reads ?cursor= and ?limit= from the request. limit
// defaults to 20 and clamps to 1..100; a non-integer limit is a 400.
// (Same rule as the learning service's parsePagination.)
func parsePagination(w http.ResponseWriter, r *http.Request) (cursor string, limit int, ok bool) {
	cursor = r.URL.Query().Get("cursor")
	limit = 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			writeValidationError(w, []fieldError{{Field: "limit", Message: "limit must be an integer"}})
			return "", 0, false
		}
		limit = n
	}
	return cursor, clampLimit(limit), true
}

// currentUserID resolves the caller's user id from the verified JWT
// claims. The claims must be present (routes run behind withAuth)
// and Sub must parse as a UUID; otherwise it writes a 401 and
// returns false.
func (s *Server) currentUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, *auth.Claims, bool) {
	claims, ok := s.currentUser(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return uuid.Nil, nil, false
	}
	userID, err := uuid.Parse(claims.Sub)
	if err != nil {
		s.Log.Error("jwt sub is not a uuid", "sub", claims.Sub)
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return uuid.Nil, nil, false
	}
	return userID, claims, true
}

// --- catalogue errors ---

// writeCatalogueError maps a catalogue client error to the API error
// envelope. notFoundMessage is the 404 message for the resource the
// caller asked about ("programme not found"). Mapping:
//
//	404           → 404 NOT_FOUND with notFoundMessage
//	401           → 401 UNAUTHENTICATED
//	403           → 403 FORBIDDEN
//	503           → 503 INTERNAL ("catalogue unavailable") —
//	                the client's status for "could not be reached"
//	other status  → 502 INTERNAL ("catalogue request failed")
//	no status     → 503 INTERNAL ("catalogue unavailable")
//
// (Same mapping as the learning service.)
func (s *Server) writeCatalogueError(w http.ResponseWriter, err error, notFoundMessage string) {
	var ce *CatalogueError
	if !errors.As(err, &ce) || ce == nil {
		s.Log.Error("catalogue unavailable", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "catalogue unavailable", http.StatusServiceUnavailable, nil)
		return
	}
	switch ce.Status {
	case http.StatusNotFound:
		apierr.WriteError(w, apierr.CodeNotFound, notFoundMessage, http.StatusNotFound, nil)
	case http.StatusUnauthorized:
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
	case http.StatusForbidden:
		apierr.WriteError(w, apierr.CodeForbidden, "catalogue request forbidden", http.StatusForbidden, nil)
	case http.StatusServiceUnavailable:
		s.Log.Error("catalogue unavailable", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "catalogue unavailable", http.StatusServiceUnavailable, nil)
	default:
		s.Log.Error("catalogue request failed", "error", err, "status", ce.Status)
		apierr.WriteError(w, apierr.CodeInternal, "catalogue request failed", http.StatusBadGateway, nil)
	}
}

// currencyOrDefault resolves the currency for a response: the stored
// pricing_settings value, or "USD" when the row is absent. A store
// error is written as a 500 and ok=false.
func (s *Server) currencyOrDefault(w http.ResponseWriter, r *http.Request) (string, bool) {
	currency, err := s.Store.GetCurrency(r.Context())
	if err != nil {
		s.writeStoreError(w, err)
		return "", false
	}
	if currency == "" {
		return "USD", true
	}
	return currency, true
}

// resolveProgramme loads a programme by slug from the catalogue and
// enforces the published gate (unpublished reads as 404, matching
// the current app's getProgrammeForCheckout, which only finds
// published programmes). Catalogue failures are mapped with
// writeCatalogueError.
func (s *Server) resolveProgramme(w http.ResponseWriter, r *http.Request, slug string) (*ProgrammeRef, bool) {
	prog, err := s.Catalogue.GetProgramme(r.Context(), slug)
	if err != nil {
		s.writeCatalogueError(w, err, "programme not found")
		return nil, false
	}
	if !prog.Published {
		apierr.WriteError(w, apierr.CodeNotFound, "programme not found", http.StatusNotFound, nil)
		return nil, false
	}
	return prog, true
}
