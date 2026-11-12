// Shared handler helpers for the learning service (Phase 3, Worker B).
//
// Handler contract — Worker A owns the foundation files (types.go,
// store.go, pgstore.go, config.go, server.go, middleware.go,
// catalogue.go); this file codes against exactly that contract:
//
//   - Server is struct{ Store Store; Catalogue CatalogueClient;
//     Cfg Config; Log *slog.Logger }.
//   - currentUser(r) returns the verified JWT claims as
//     (*auth.Claims, bool): Sub, Role, Staff, Enrolled (programme
//     slugs), Grants. (Same shape the catalogue service stores in
//     its request context.)
//   - Store is the interface from the Phase 3 brief, with
//     ErrNotFound as its only sentinel.
//   - CatalogueClient is the interface from the Phase 3 brief, PLUS
//     GetCourse (added by Worker B — see CourseRef below). Worker A:
//     add the method to catalogue.go; it calls
//     GET /api/v1/catalogue/courses/by-id/{id}, the endpoint added
//     for Phase 3 in services/catalogue/handlers_lookup.go.
//   - ProgrammeRef is Worker A's type; only its ID (uuid.UUID) and
//     Slug (string) fields are used here.
//   - The catalogue client returns a typed error carrying the upstream
//     HTTP status. Worker A's *CatalogueError carries it as the Status
//     field (transport failures arrive as Status 503); the
//     StatusCode()/Status() method shapes are also accepted, so a
//     future client shape keeps working. An error carrying no status
//     means the catalogue was never reached (transport failure) and
//     maps to 503 "catalogue unavailable".
//
// Error codes come from shared/apierr. There is no SERVICE_UNAVAILABLE
// code in the envelope, so catalogue 502/503s use CodeInternal with
// the HTTP status carrying the meaning.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// CourseRef is a course's metadata as returned by
// CatalogueClient.GetCourse. It decodes from the catalogue service's
// Course JSON (GET /api/v1/catalogue/courses/by-id/{id}); unknown
// fields are ignored. Worker A: if you prefer this type to live in
// catalogue.go, move it there and delete this definition — exactly
// one definition must exist in the package.
type CourseRef struct {
	ID          uuid.UUID `json:"id"`
	ProgrammeID uuid.UUID `json:"programme_id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Published   bool      `json:"published"`
}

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
// false. (Same shape as the identity service's decoder.)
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

// --- catalogue errors ---

// statusCoder is the preferred shape of the catalogue client's typed
// error: the upstream HTTP status it received.
type statusCoder interface {
	StatusCode() int
}

// statusGetter is the alternate shape, accepted for the same purpose.
type statusGetter interface {
	Status() int
}

// catalogueStatus returns the upstream HTTP status carried by a
// catalogue client error, and whether one was carried at all. The
// client's *CatalogueError carries it as the Status field (Worker A:
// transport failures arrive as Status 503); the StatusCode()/Status()
// method shapes are accepted as fallbacks. No status means the
// request never reached the catalogue (transport failure), which
// callers map to 503.
func catalogueStatus(err error) (int, bool) {
	var ce *CatalogueError
	if errors.As(err, &ce) && ce != nil {
		return ce.Status, true
	}
	var sc statusCoder
	if errors.As(err, &sc) {
		return sc.StatusCode(), true
	}
	var sg statusGetter
	if errors.As(err, &sg) {
		return sg.Status(), true
	}
	return 0, false
}

// writeCatalogueError maps a catalogue client error to the API error
// envelope. notFoundMessage is the 404 message for the resource the
// caller asked about (e.g. "lesson not found"). Mapping:
//
//	404           → 404 NOT_FOUND with notFoundMessage
//	401           → 401 UNAUTHENTICATED
//	403           → 403 FORBIDDEN
//	503           → 503 INTERNAL ("catalogue unavailable") —
//	                the client's status for "could not be reached"
//	other status  → 502 INTERNAL ("catalogue request failed")
//	no status     → 503 INTERNAL ("catalogue unavailable")
func (s *Server) writeCatalogueError(w http.ResponseWriter, err error, notFoundMessage string) {
	status, ok := catalogueStatus(err)
	if !ok {
		s.Log.Error("catalogue unavailable", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "catalogue unavailable", http.StatusServiceUnavailable, nil)
		return
	}
	switch status {
	case http.StatusNotFound:
		apierr.WriteError(w, apierr.CodeNotFound, notFoundMessage, http.StatusNotFound, nil)
	case http.StatusUnauthorized:
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
	case http.StatusForbidden:
		apierr.WriteError(w, apierr.CodeForbidden, "catalogue request forbidden", http.StatusForbidden, nil)
	case http.StatusServiceUnavailable:
		// The client's status for "could not be reached".
		s.Log.Error("catalogue unavailable", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "catalogue unavailable", http.StatusServiceUnavailable, nil)
	default:
		s.Log.Error("catalogue request failed", "error", err, "status", status)
		apierr.WriteError(w, apierr.CodeInternal, "catalogue request failed", http.StatusBadGateway, nil)
	}
}

// --- caller identity ---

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

// hasProgrammeAccess reports whether the caller may act on a
// programme: ADMIN always passes; otherwise an enrolment row for
// (userID, programmeID) must exist. ErrNotFound from the store means
// "not enrolled" (false, nil); any other store error is returned.
//
// The platform override (User.access in identity) is NOT checked
// here: the Phase 6 migrator builds enrolment rows for access=true
// users (schema doc §3), so the enrolment row is the single source
// of truth and no second override path exists.
func (s *Server) hasProgrammeAccess(ctx context.Context, claims *auth.Claims, userID, programmeID uuid.UUID) (bool, error) {
	if claims.Role == "ADMIN" {
		return true, nil
	}
	_, err := s.Store.GetEnrolment(ctx, userID, programmeID)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return false, err
}

// hasAnyEnrolment reports whether the caller holds at least one
// enrolment row. ADMIN always passes. This is the learning-service
// equivalent of the current app's userHasAccess (any completed
// order, or the platform override) — post-migration the enrolment
// rows carry both.
func (s *Server) hasAnyEnrolment(ctx context.Context, claims *auth.Claims, userID uuid.UUID) (bool, error) {
	if claims.Role == "ADMIN" {
		return true, nil
	}
	enrolments, err := s.Store.ListEnrolmentsByUser(ctx, userID)
	if err != nil {
		return false, err
	}
	return len(enrolments) > 0, nil
}

// --- pagination ---

// parsePagination reads ?cursor= and ?limit= from the request. limit
// defaults to 20 and clamps to 1..100; a non-integer limit is a 400.
// (Same rule as the identity service's ListUsers.)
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
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	return cursor, limit, true
}

// encodeCursor renders an opaque page cursor from a resume key.
func encodeCursor(key string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(key))
}

// decodeCursor reverses encodeCursor.
func decodeCursor(s string) (string, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
