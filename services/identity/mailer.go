package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// resendMailer sends transactional email through the Resend API.
type resendMailer struct {
	apiURL       string
	apiKey       string
	from         string
	supportEmail string
	client       *http.Client
	log          *slog.Logger
}

// devMailer logs the email instead of sending it. Used when Resend is
// not configured. It logs the full link (which contains the verification
// or reset token) — intentional in dev only, and never done by the
// Resend mailer or in any HTTP response.
type devMailer struct {
	log *slog.Logger
}

// NewMailer returns a Resend mailer when both the Resend API key and the
// sender address are configured; otherwise it returns a dev mailer that
// logs emails instead of sending them.
func NewMailer(cfg Config, log *slog.Logger) Mailer {
	if log == nil {
		log = slog.Default()
	}
	if cfg.ResendAPIKey != "" && cfg.EmailFrom != "" {
		return &resendMailer{
			apiURL:       strings.TrimSuffix(cfg.ResendAPIURL, "/"),
			apiKey:       cfg.ResendAPIKey,
			from:         cfg.EmailFrom,
			supportEmail: cfg.SupportEmail,
			client:       &http.Client{Timeout: 5 * time.Second},
			log:          log,
		}
	}
	return &devMailer{log: log}
}

func displayName(name, email string) string {
	if name == "" {
		return email
	}
	return name
}

// SendVerificationEmail sends the email-verification message.
func (m *resendMailer) SendVerificationEmail(ctx context.Context, to, name, link string) error {
	subject := "Verify your Ruqqi Academy email"
	body := fmt.Sprintf("Hello %s,\n\nWelcome to Ruqqi Academy. Verify your email address by opening this link (valid for 24 hours):\n\n%s\n\nIf you did not create this account, you can ignore this email.\n", displayName(name, to), link)
	return m.send(ctx, to, subject, body)
}

// SendPasswordResetEmail sends the password-reset message.
func (m *resendMailer) SendPasswordResetEmail(ctx context.Context, to, name, link string) error {
	subject := "Reset your Ruqqi Academy password"
	body := fmt.Sprintf("Hello %s,\n\nReset your Ruqqi Academy password by opening this link (valid for 1 hour):\n\n%s\n\nIf you did not request this, you can ignore this email — your password will not change.\n", displayName(name, to), link)
	return m.send(ctx, to, subject, body)
}

type resendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
	ReplyTo string   `json:"reply_to,omitempty"`
}

func (m *resendMailer) send(ctx context.Context, to, subject, text string) error {
	payload, err := json.Marshal(resendRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		Text:    text,
		ReplyTo: m.supportEmail,
	})
	if err != nil {
		return fmt.Errorf("resend: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.apiURL+"/emails", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("resend: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("resend: send email: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Log at most the first 200 chars of the body for diagnosis;
		// never include the body in the returned error.
		limited, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		m.log.Error("resend: email rejected", "status", resp.Status, "to", to, "subject", subject, "body_prefix", string(limited))
		return fmt.Errorf("resend: unexpected status %s", resp.Status)
	}
	return nil
}

// SendVerificationEmail logs the verification email instead of sending it.
func (m *devMailer) SendVerificationEmail(ctx context.Context, to, name, link string) error {
	m.log.Info("dev email (not sent)",
		"to", to,
		"subject", "Verify your Ruqqi Academy email",
		"link", link)
	return nil
}

// SendPasswordResetEmail logs the password-reset email instead of sending it.
func (m *devMailer) SendPasswordResetEmail(ctx context.Context, to, name, link string) error {
	m.log.Info("dev email (not sent)",
		"to", to,
		"subject", "Reset your Ruqqi Academy password",
		"link", link)
	return nil
}
