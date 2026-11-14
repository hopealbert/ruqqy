// Waitlist handlers for the content service (Phase 5).
//
// Validation matches the current Next.js route
// (src/app/api/waitlist/route.ts) exactly: email is trimmed and
// lowercased, max 254 chars, and must match
// /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/; programme must match
// /^[a-z0-9-]{1,64}$/ (a programme slug OR a pathway slug — the
// pathway interest form submits to this endpoint).
//
// A duplicate (same email+programme) returns the existing signup
// with HTTP 200, never an error. A new signup is 201 and writes a
// waitlist.signed_up outbox row in the same transaction.
package main

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/hopealbert/ruqqy/shared/apierr"
)

// emailRE is the current route's EMAIL_RE, verbatim.
var emailRE = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)

// JoinWaitlist handles POST /api/v1/content/waitlist.
func (s *Server) JoinWaitlist(w http.ResponseWriter, r *http.Request) {
	var in WaitlistRequest
	if !decodeJSONBody(w, r, &in) {
		return
	}
	email := strings.TrimSpace(strings.ToLower(in.Email))
	programme := strings.TrimSpace(in.Programme)
	var errs []fieldError
	if email == "" || len(email) > 254 || !emailRE.MatchString(email) {
		errs = append(errs, fieldError{Field: "email", Message: "please enter a valid email address"})
	}
	if !validSlug(programme) {
		errs = append(errs, fieldError{Field: "programme", Message: "unknown programme"})
	}
	if len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}
	signup, created, err := s.Store.CreateWaitlistSignup(r.Context(), email, programme, in.Tracking)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if created {
		apierr.WriteData(w, http.StatusCreated, signup)
		return
	}
	apierr.WriteData(w, http.StatusOK, signup)
}

// ListWaitlist handles GET /api/v1/content/waitlist (ADMIN).
func (s *Server) ListWaitlist(w http.ResponseWriter, r *http.Request) {
	cursor, limit := parsePagination(r)
	signups, nextCursor, err := s.Store.ListWaitlistSignups(r.Context(), cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if signups == nil {
		signups = []*WaitlistSignup{}
	}
	writePaged(w, signups, nextCursor)
}
