// POST /contact — public contact-form submission (Phase 5, wired
// 2026-11-13).
//
// Validates name/email/message, stores the row in
// contact_submissions and returns 201. The submission is then
// notified to the support address (settings key support_email,
// else SUPPORT_EMAIL env — currently the owner's Yahoo address,
// megaman9237@yahoo.com, until a domain email is settled) via the
// Resend dispatch in email.go. Notification is best-effort: when
// email is unconfigured or the send fails, the failure is logged
// and the 201 still stands — the submission itself is never lost,
// it is in the table.
package main

import (
	"context"
	"fmt"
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
	// Best-effort notification to the support address. Never fails
	// the request: the submission is stored and the 201 stands
	// whether or not the email went out.
	s.notifyContactSubmission(r.Context(), sub)
	apierr.WriteData(w, http.StatusCreated, sub)
}

// notifyContactSubmission sends the submission to the support
// address (support_email setting, else SUPPORT_EMAIL env). It
// returns nothing: unconfigured email and send failures are
// logged, never surfaced — the submission is already stored.
func (s *Server) notifyContactSubmission(ctx context.Context, sub *ContactSubmission) {
	cfg := s.resolveResendConfig(ctx)
	if cfg.SupportEmail == "" {
		s.Log.Warn("contact notification skipped: no support_email configured")
		return
	}
	if !cfg.configured() {
		s.Log.Warn("contact notification skipped: email not configured (no Resend key)", "submission_id", sub.ID)
		return
	}
	subject := fmt.Sprintf("New contact message from %s", sub.Name)
	text := fmt.Sprintf("Name: %s\nEmail: %s\n\n%s\n", sub.Name, sub.Email, sub.Message)
	if _, err := s.sendResendEmail(ctx, cfg, cfg.SupportEmail, subject, text, ""); err != nil {
		s.Log.Error("contact notification failed", "submission_id", sub.ID, "error", err)
		return
	}
	s.Log.Info("contact notification sent", "submission_id", sub.ID)
}
