// Package main is the Ruqqy identity service (Phase 1).
//
// It owns users, credentials, OAuth links, refresh-token sessions,
// verification tokens and staff grants, per REBUILD-BACKEND-PLAN.md §4.2
// and docs/REBUILD-DATABASE-SCHEMA.md §1. The gateway forwards the full
// path (/api/v1/identity/...), so routes are registered with that prefix.
package main

import (
	"errors"
	"time"
)

// Token lifetimes and password rules (resolved from the identity.yaml
// TODOs in Phase 1; the spec records these values).
const (
	// AccessTokenTTL is the lifetime of an access JWT (plan §4.2: 15 min).
	AccessTokenTTL = 15 * time.Minute
	// RefreshTokenTTL is the lifetime of one refresh-token rotation (30 days).
	RefreshTokenTTL = 30 * 24 * time.Hour
	// VerifyTokenTTL is the lifetime of an email-verification token
	// (carried over from the old app: 24h).
	VerifyTokenTTL = 24 * time.Hour
	// ResetTokenTTL is the lifetime of a password-reset token
	// (carried over from the old app: 1h).
	ResetTokenTTL = time.Hour
	// BcryptCost is the bcrypt cost (plan §4.2: 12).
	BcryptCost = 12

	// RefreshCookieName is the httpOnly cookie carrying the refresh token.
	RefreshCookieName = "refresh_token"
	// AccessCookieName is the httpOnly cookie carrying the access token.
	AccessCookieName = "access_token"
	// OAuthStateCookieName is the short-lived cookie holding the OAuth state.
	OAuthStateCookieName = "oauth_state"
)

// Password rules (resolved from the identity.yaml TODO in Phase 1):
// at least 8 characters, at least one letter, at least one digit.
const (
	MinPasswordLength = 8
	MinUsernameLength = 3
	MaxUsernameLength = 30
)

// Sentinel errors. Handlers map these to the API error envelope; the
// store never writes HTTP responses.
var (
	ErrNotFound           = errors.New("identity: not found")
	ErrConflict           = errors.New("identity: conflict")
	ErrInvalidCredentials = errors.New("identity: invalid credentials")
	ErrUnverified         = errors.New("identity: email not verified")
	ErrInvalidToken       = errors.New("identity: invalid or expired token")
	ErrTokenReuse         = errors.New("identity: refresh token reuse detected")
)

// User is one row of the users table.
type User struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	Username        *string    `json:"username"`
	Name            *string    `json:"name"`
	PasswordHash    *string    `json:"-"`
	Role            string     `json:"role"`
	Access          bool       `json:"access"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Image           *string    `json:"image"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// VerifyEmailResponse is the POST /auth/verify-email response: the
// verified user, plus the deterministic CAPI event_id for the
// CompleteRegistration — tracking.EventID("user.verified", user.ID)
// — the SAME event_id the browser must fire, so Meta deduplicates
// the pair.
type VerifyEmailResponse struct {
	User
	EventID string `json:"event_id,omitempty"`
}

// RefreshToken is one row of the refresh_tokens table. The raw token is
// never stored; only its SHA-256 hash.
type RefreshToken struct {
	ID          string
	UserID      string
	TokenHash   string
	FamilyID    string
	DeviceLabel *string
	ExpiresAt   time.Time
	RevokedAt   *time.Time
	CreatedAt   time.Time
}

// VerificationToken is one row of the verification_tokens table.
type VerificationToken struct {
	ID         string
	Identifier string
	TokenHash  string
	Kind       string // email_verification | password_reset
	ExpiresAt  time.Time
	UsedAt     *time.Time
	CreatedAt  time.Time
}

// StaffPermission is one row of the staff_permissions table.
type StaffPermission struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Permission  string    `json:"permission"`
	ProgrammeID *string   `json:"programme_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// OutboxEvent is one row of the outbox table. Payload is JSON.
type OutboxEvent struct {
	ID          string
	EventID     string
	Aggregate   string
	AggregateID string
	Type        string
	Payload     []byte
	CreatedAt   time.Time
	PublishedAt *time.Time
}

// Permissions is the closed set of staff grant names (plan §6).
var Permissions = []string{
	"MANAGE_USERS",
	"MANAGE_COURSES",
	"MANAGE_PRICING",
	"MANAGE_SETTINGS",
	"DEV_BACKEND",
	"DEV_FRONTEND",
}

// ValidPermission reports whether name is a known grant.
func ValidPermission(name string) bool {
	for _, p := range Permissions {
		if p == name {
			return true
		}
	}
	return false
}
