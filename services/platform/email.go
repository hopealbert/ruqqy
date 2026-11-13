// Email dispatch via Resend's HTTP API — a port of src/lib/email.ts
// (sendEmail, emailConfigured, supportEmail).
//
// Behaviour carried over:
//   - POST {RESEND_API_URL}/emails with Authorization: Bearer
//     <key>, body {from, to: [to], subject, text, html?, reply_to?}.
//     reply_to is support_email when set. 5s timeout.
//   - From address comes from EMAIL_FROM (env only — there is no
//     settings key for it); support_email comes from the settings row
//     when set, else SUPPORT_EMAIL env.
//   - When no Resend key is configured, the endpoint answers 501
//     NOT_CONFIGURED (same pattern as Google OAuth in Phase 1) —
//     never a fake send. The Next.js layer degrades to a logged
//     no-op instead; this service is explicit, because a caller
//     asking the dispatch endpoint for a send must know it did not
//     happen. A failed provider call is a 500 INTERNAL with the
//     provider status in the log, never in the client response.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// resendConfig is the resolved email configuration for one send:
// settings row resend_api_key wins, else RESEND_API_KEY env.
type resendConfig struct {
	APIKey       string
	From         string
	SupportEmail string
	BaseURL      string
}

func (c resendConfig) configured() bool { return c.APIKey != "" && c.From != "" }

// resolveResendConfig reads the resend_api_key / support_email
// settings rows (a present, non-empty row wins) and falls back to
// the env values in Config. EMAIL_FROM stays env-only.
func (s *Server) resolveResendConfig(ctx context.Context) resendConfig {
	cfg := resendConfig{
		APIKey:       s.Cfg.ResendAPIKey,
		From:         s.Cfg.EmailFrom,
		SupportEmail: s.Cfg.SupportEmail,
		BaseURL:      s.Cfg.ResendBaseURL,
	}
	if s.Store == nil {
		return cfg
	}
	if v, ok, err := s.Store.GetSetting(ctx, "resend_api_key"); err == nil && ok && v != "" {
		cfg.APIKey = v
	}
	if v, ok, err := s.Store.GetSetting(ctx, "support_email"); err == nil && ok && v != "" {
		cfg.SupportEmail = v
	}
	return cfg
}

// sendResendEmail POSTs one email to the Resend API and returns the
// provider id. A non-2xx response or transport error is an error;
// the caller maps it to 500 INTERNAL. No fake success is ever
// returned: without a provider id, the send did not happen.
func (s *Server) sendResendEmail(ctx context.Context, cfg resendConfig, to, subject, text, html string) (string, error) {
	body := map[string]any{
		"from":    cfg.From,
		"to":      []string{to},
		"subject": subject,
		"text":    text,
	}
	if html != "" {
		body["html"] = html
	}
	if cfg.SupportEmail != "" {
		body["reply_to"] = cfg.SupportEmail
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	url := strings.TrimRight(cfg.BaseURL, "/") + "/emails"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(encoded))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req = req.WithContext(ctxTimeout)
	res, err := s.httpClient().Do(req)
	if err != nil {
		return "", fmt.Errorf("resend request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("resend responded %d", res.StatusCode)
	}
	var decoded struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(res.Body).Decode(&decoded)
	return decoded.ID, nil
}
