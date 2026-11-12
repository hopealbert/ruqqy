package main

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// CreateEnrolment handles POST /admin/enrolments.
//
// ADMIN-only: the route runs behind withAdmin, and the handler
// re-checks claims.Role == "ADMIN" as defence in depth (same pattern
// as the identity service's admin handlers).
//
// Body: {"user_id": "<uuid>", "programme_id": "<uuid>",
// "order_id": "<uuid>", optional}. Both ids must parse as UUIDs
// (400 otherwise); an enrolment that already exists is 409 CONFLICT.
// Success is 201 with the Enrolment.
//
// Phase 4 note: commerce will call this endpoint when an order
// completes, passing order_id so the enrolment is traceable to the
// order. This endpoint returns the enrolment and does not touch
// identity's tables: the JWT `enrolled[]` claim refreshes at the
// user's next sign-in/refresh, which identity owns.
func (s *Server) CreateEnrolment(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentUser(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	if claims.Role != "ADMIN" {
		apierr.WriteError(w, apierr.CodeForbidden, "admin access required", http.StatusForbidden, nil)
		return
	}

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

	adminID, err := uuid.Parse(claims.Sub)
	if err != nil {
		s.Log.Error("jwt sub is not a uuid", "sub", claims.Sub)
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}

	// 409 when the enrolment already exists. The pre-check is the
	// 409 path; a concurrent duplicate still fails safe in the store
	// (unique (user_id, programme_id) constraint) as a 500, not a
	// second row.
	if _, err := s.Store.GetEnrolment(r.Context(), userID, programmeID); err == nil {
		apierr.WriteError(w, apierr.CodeConflict, "enrolment already exists", http.StatusConflict, nil)
		return
	} else if !errors.Is(err, ErrNotFound) {
		s.writeStoreError(w, err)
		return
	}

	enrolment, err := s.Store.CreateEnrolment(r.Context(), userID, programmeID, orderID, &adminID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, enrolment)
}
