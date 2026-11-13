// POST /contact — public contact-form submission (Phase 5).
//
// Validates name/email/message, stores the row in
// contact_submissions and returns 201. No email is sent from this
// endpoint in this phase: the spec's "routed to email dispatch"
// needs a decision about the notification recipient (support_email)
// and is noted as a Phase 6 gap in the README — the submission
// itself is never lost, it is in the table.
package main

import (
	"net/http"
	"strings"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// SubmitContact handles POST /api/v1/platform/contact (public).
// Name and message must be non-empty (after trimming); email must
// have a minimal valid shape. Message is capped at 10,000
// characters.
func (s *Server) SubmitContact(w http.ResponseWriter, r *http.Request) {
	var body ContactRequest
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	if strings.TrimSpace(body.Name) == "" {
		details = append(details, fieldError{Field: "name", Message: "name is required"})
	}
	if !validEmail(strings.TrimSpace(body.Email)) {
		details = append(details, fieldError{Field: "email", Message: "email must be a valid email address"})
	}
	if strings.TrimSpace(body.Message) == "" {
		details = append(details, fieldError{Field: "message", Message: "message is required"})
	} else if len(body.Message) > 10000 {
		details = append(details, fieldError{Field: "message", Message: "message must be at most 10000 characters"})
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}
	sub, err := s.Store.CreateContactSubmission(r.Context(), strings.TrimSpace(body.Name), strings.TrimSpace(body.Email), strings.TrimSpace(body.Message))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, sub)
}
