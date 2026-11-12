// Internal enrolment endpoints for service-to-service use (Phase 4).
//
// The commerce service calls these when an order completes, and the
// identity service calls GET when it issues access tokens, so the
// JWT `enrolled[]` claim carries the user's programme slugs.
//
//   - GET  /api/v1/learning/internal/enrolments?user_id=<uuid>
//   - POST /api/v1/learning/internal/enrolments
//
// Auth: a shared internal bearer <redacted> (INTERNAL_SERVICE_TOKEN env var,
// no default), checked by withInternal — NOT the user JWT. These routes
// are registered outside the JWT-authenticated group in server.go and
// are deliberately NOT proxied by the gateway: they are direct
// service-to-service calls only. When the token is unset in config,
// every /internal/* request answers 401 (no token can match).
//
// POST is IDEMPOTENT — a deliberate divergence from the admin endpoint
// (POST /admin/enrolments, 409 on duplicate): commerce retries an
// order completion after a crash or timeout, and a retry must be safe.
// A duplicate POST returns the existing enrolment with 200 (same id,
// no second row); a fresh enrolment is 201, like the admin endpoint.
// A concurrent duplicate that races past the pre-check still fails
// safe: the store's unique (user_id, programme_id) constraint returns
// ErrConflict, which is mapped to the existing row with 200.
package main

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// withInternal verifies the shared service-to-service bearer <redacted>
// (Authorization: Bearer <INTERNAL_SERVICE_TOKEN>). Missing, malformed
// or mismatched tokens are 401 UNAUTHENTICATED. The comparison is
// constant-time. When no token is configured, nothing matches and
// every call is 401.
func (s *Server) withInternal(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := auth.ParseBearer(r)
		if !ok || s.Cfg.InternalServiceToken == "" ||
			subtle.ConstantTimeCompare([]byte(token), []byte(s.Cfg.InternalServiceToken)) != 1 {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			return
		}
		next(w, r)
	}
}

// serviceAuthHeader mints a short-lived (60s) service JWT for the
// catalogue calls the internal handlers make. The catalogue verifies
// it with the same shared JWTSecret and only checks the claims are
// present, so the subject is the service name, not a user. When no
// secret is configured (tests), the literal "test" token is returned,
// which the catalogue accepts in its own test mode.
func (s *Server) serviceAuthHeader() string {
	if s.Cfg.JWTSecret == "" {
		return "Bearer test"
	}
	token, err := auth.SignHS256(auth.Claims{
		Sub: "learning-service",
		Exp: time.Now().Add(60 * time.Second).Unix(),
	}, s.Cfg.JWTSecret)
	if err != nil {
		s.Log.Error("service token signing failed", "error", err)
		return ""
	}
	return "Bearer " + token
}

// internalEnrolment is one entry of the GET /internal/enrolments
// response: the enrolment's programme id plus the slug resolved from
// the catalogue.
type internalEnrolment struct {
	ProgrammeID   uuid.UUID `json:"programme_id"`
	ProgrammeSlug string    `json:"programme_slug"`
}

// ListInternalEnrolments handles GET
// /api/v1/learning/internal/enrolments?user_id=<uuid>.
//
// Returns the user's enrolments with programme slugs, oldest first.
// A missing or malformed user_id is 400. If the catalogue lookup
// fails for one programme, that enrolment is omitted and a warning
// is logged — one bad slug never fails the whole call. The list is
// always an array, never null.
func (s *Server) ListInternalEnrolments(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("user_id")
	userID, err := uuid.Parse(raw)
	if err != nil {
		writeValidationError(w, []fieldError{{Field: "user_id", Message: "user_id must be a uuid"}})
		return
	}
	enrolments, err := s.Store.ListEnrolmentsByUser(r.Context(), userID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	authHeader := s.serviceAuthHeader()
	out := make([]internalEnrolment, 0, len(enrolments))
	for _, e := range enrolments {
		prog, err := s.Catalogue.GetProgrammeByID(r.Context(), e.ProgrammeID, authHeader)
		if err != nil || prog == nil {
			s.Log.Warn("internal enrolments: catalogue lookup failed; omitting enrolment",
				"user_id", userID, "programme_id", e.ProgrammeID, "error", err)
			continue
		}
		out = append(out, internalEnrolment{ProgrammeID: e.ProgrammeID, ProgrammeSlug: prog.Slug})
	}
	apierr.WriteData(w, http.StatusOK, out)
}

// CreateInternalEnrolment handles POST
// /api/v1/learning/internal/enrolments.
//
// Body: {"user_id": "<uuid>", "programme_id": "<uuid>",
// "order_id": "<uuid>", optional}. Both ids must parse as UUIDs
// (400 otherwise). A fresh enrolment is 201; an enrolment that
// already exists returns the existing row with 200 (idempotent —
// see the package comment). granted_by is nil: order enrolments
// are not admin grants.
func (s *Server) CreateInternalEnrolment(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID      string  `json:"user_id"`
		ProgrammeID string  `json:"programme_id"`
		OrderID     *string `json:"order_id"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	userID, err := uuid.Parse(body.UserID)
	if err != nil {
		details = append(details, fieldError{Field: "user_id", Message: "user_id must be a uuid"})
	}
	programmeID, err := uuid.Parse(body.ProgrammeID)
	if err != nil {
		details = append(details, fieldError{Field: "programme_id", Message: "programme_id must be a uuid"})
	}
	var orderID *uuid.UUID
	if body.OrderID != nil && *body.OrderID != "" {
		parsed, err := uuid.Parse(*body.OrderID)
		if err != nil {
			details = append(details, fieldError{Field: "order_id", Message: "order_id must be a uuid"})
		} else {
			orderID = &parsed
		}
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	if existing, err := s.Store.GetEnrolment(r.Context(), userID, programmeID); err == nil {
		apierr.WriteData(w, http.StatusOK, existing)
		return
	} else if !errors.Is(err, ErrNotFound) {
		s.writeStoreError(w, err)
		return
	}

	enrolment, err := s.Store.CreateEnrolment(r.Context(), userID, programmeID, orderID, nil)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			// Lost a race with a concurrent duplicate: return the
			// row that won, still 200.
			if existing, getErr := s.Store.GetEnrolment(r.Context(), userID, programmeID); getErr == nil {
				apierr.WriteData(w, http.StatusOK, existing)
				return
			}
		}
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, enrolment)
}
