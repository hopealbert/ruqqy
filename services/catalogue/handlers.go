package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// Handlers (Phase 2 stubs).
//
// Every business handler currently returns 501 NOT_IMPLEMENTED. The
// handler workers implement them against the Store interface
// (store.go) and the helpers below. The route table and auth wiring in
// server.go are final; only the bodies are stubs.
//
// Handler contract (from docs/api/catalogue.yaml + plan §4.3, §6, §7):
//   - Success envelope: {"data": ...}; errors use the shared envelope
//     with stable codes (UNAUTHENTICATED, FORBIDDEN, NOT_FOUND,
//     VALIDATION_FAILED, CONFLICT, INTERNAL).
//   - Public reads filter published rows in the store already.
//   - Gated reads (GetProgrammeDocument, GetCourse, GetLesson): the
//     caller must be enrolled (token's enrolled[] claim holds programme
//     slugs) or an admin override; GetLesson additionally allows
//     preview lessons n ∈ {1,2} of the first module without enrolment,
//     and GetPreviewLesson serves those publicly. Unenrolled access to
//     a gated lesson is 403 FORBIDDEN, not 404.
//   - Writes: load the resource, then requireGrant(claims,
//     "MANAGE_COURSES", programmeID) — 403 when it returns false.
//     Creating a programme needs an all-programmes grant:
//     requireGrant(claims, "MANAGE_COURSES", "").
//   - DELETEs unpublish (store.Delete*), they never hard-delete; the
//     response is the row with published=false, HTTP 200.
//   - PublishToggleRequest body is {"published": bool}.
//   - GET /search requires ?q= (min length 1); results are grouped,
//     articles always [].

// notImplemented answers 501 for a stub handler.
func (s *Server) notImplemented(w http.ResponseWriter, r *http.Request) {
	apierr.WriteError(w, apierr.CodeNotImplemented, "not implemented", http.StatusNotImplemented, nil)
}

// writeStoreError maps a store error to the API error envelope:
// ErrNotFound → 404 NOT_FOUND, ErrConflict → 409 CONFLICT, anything
// else → 500 INTERNAL (no internals leaked).
func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
	case errors.Is(err, ErrConflict):
		apierr.WriteError(w, apierr.CodeConflict, "conflicting resource", http.StatusConflict, nil)
	default:
		s.Log.Error("store error", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
	}
}

// parsePagination reads ?cursor= and ?limit= from the request.
// limit defaults to 20 and clamps to 1..100 (the store clamps again).
func parsePagination(r *http.Request) (cursor string, limit int) {
	cursor = r.URL.Query().Get("cursor")
	limit = 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	return cursor, limit
}

// --- Public reads ---

// --- Gated reads ---
