// Shared handler helpers for the content service (Phase 5).
//
// Handler contract (from docs/api/content.yaml + plan §4.6, §6, §7):
//   - Success envelope: {"data": ...}; paginated lists answer
//     {"data": [...], "next_cursor": <string|null>}; errors use the
//     shared envelope with stable codes (UNAUTHENTICATED, FORBIDDEN,
//     NOT_FOUND, VALIDATION_FAILED, CONFLICT, INTERNAL).
//   - Public reads filter published rows in the store already.
//   - Blog and site-page writes are ADMIN-only (withAdmin); the
//     gateway also gates those routes. Announcement writes are
//     ADMIN-or-staff: the handler re-checks the exact grant per
//     resource (plan §6) — general board: ADMIN or MANAGE_SETTINGS;
//     programme board: MANAGE_COURSES scoped to that programme (or
//     all programmes) or ADMIN.
//   - Programme-board reads: the caller must be enrolled (token's
//     enrolled[] claim holds programme slugs) or staff with a
//     MANAGE_COURSES grant for that programme (or ADMIN). Everyone
//     else gets 403 FORBIDDEN, including anonymous callers (the route
//     uses withOptionalAuth, so no claims means "not enrolled, not
//     staff").
//   - DELETE /announcements/:id unpublishes (store.DeleteAnnouncement),
//     never hard-deletes; the response is the row with published=false,
//     HTTP 200.
//   - Unknown JSON fields are rejected on writes (strict decoding).
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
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

// decodeJSONBody decodes a JSON request body with unknown fields rejected.
// On failure it writes a 400 VALIDATION_FAILED and returns false.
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

// writeCatalogueError maps a catalogue-client failure to the API
// error envelope: catalogue 404 → 404 NOT_FOUND, catalogue
// unreachable → 503 (as INTERNAL with a plain message — the gateway
// and clients treat a 503 from a dependency as retryable; the code
// stays INTERNAL because the envelope has no 503 code).
func (s *Server) writeCatalogueError(w http.ResponseWriter, err error) {
	var ce *CatalogueError
	if errors.As(err, &ce) {
		switch ce.Status {
		case http.StatusNotFound:
			apierr.WriteError(w, apierr.CodeNotFound, "programme not found", http.StatusNotFound, nil)
			return
		case http.StatusServiceUnavailable:
			s.Log.Error("catalogue unreachable", "error", err)
			apierr.WriteError(w, apierr.CodeInternal, "catalogue service unavailable", http.StatusServiceUnavailable, nil)
			return
		}
	}
	s.Log.Error("catalogue error", "error", err)
	apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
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

// pagedEnvelope is the success envelope for paginated lists: the spec
// puts next_cursor at the top level next to data (null when there is
// no further page). apierr.WriteData only writes {"data": ...}, so
// list handlers use this shape via apierr.WriteJSON instead.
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

// slugRE is the slug shape used across the rebuild: the waitlist
// route's SLUG_RE (src/app/api/waitlist/route.ts) and the blog
// slugs in content/blog/. Programme slugs, blog slugs and
// announcement programme slugs all match it.
var slugRE = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

// validSlug reports whether s is a well-formed slug.
func validSlug(s string) bool {
	return slugRE.MatchString(s)
}

// validCategory reports whether c is one of the blog categories
// (spec: Engineering | Creator | Marketing | Business).
func validCategory(c string) bool {
	switch c {
	case "Engineering", "Creator", "Marketing", "Business":
		return true
	}
	return false
}

// validSitePageSlug reports whether s is one of the four marketing
// pages the content service owns.
func validSitePageSlug(s string) bool {
	switch s {
	case "faq", "why-ruqqi", "about", "contact":
		return true
	}
	return false
}
