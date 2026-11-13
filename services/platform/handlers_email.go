// POST /email — internal email dispatch (Phase 5).
//
// Internal, service-to-service only: INTERNAL_SERVICE_TOKEN bearer
// (see withInternal), registered outside the JWT group and NOT
// proxied by the gateway — direct calls from identity/commerce/
// content only, like the learning service's /internal/* routes.
// (No gateway route was added: internal calls go direct, so the
// gateway does not need one.)
//
// Body: {"to", "subject", "text", "html"?}. When a Resend key is
// configured (settings resend_api_key or RESEND_API_KEY env) the
// email is sent via the Resend HTTP API and the provider id is
// returned; when NOT configured the endpoint answers 501
// NOT_CONFIGURED — never a fake send (see email.go).
package main

import (
	"net/http"
	"strings"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// SendEmail handles POST /api/v1/platform/email.
func (s *Server) SendEmail(w http.ResponseWriter, r *http.Request) {
	var body EmailRequest
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	if !validEmail(strings.TrimSpace(body.To)) {
		details = append(details, fieldError{Field: "to", Message: "to must be a valid email address"})
	}
	if strings.TrimSpace(body.Subject) == "" {
		details = append(details, fieldError{Field: "subject", Message: "subject is required"})
	}
	if strings.TrimSpace(body.Text) == "" && strings.TrimSpace(body.HTML) == "" {
		details = append(details, fieldError{Field: "text", Message: "text or html is required"})
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}
	cfg := s.resolveResendConfig(r.Context())
	if !cfg.configured() {
		apierr.WriteError(w, apierr.Code("NOT_CONFIGURED"), "email is not configured", http.StatusNotImplemented, nil)
		return
	}
	id, err := s.sendResendEmail(r.Context(), cfg, strings.TrimSpace(body.To), body.Subject, body.Text, body.HTML)
	if err != nil {
		s.Log.Error("resend send failed", "to", body.To, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "email send failed", http.StatusInternalServerError, nil)
		return
	}
	apierr.WriteData(w, http.StatusOK, EmailResponse{ID: id, Sent: true})
}
