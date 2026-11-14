package main

import (
	"context"
	"time"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// CreateUserInput is the validated input to Store.CreateUser.
type CreateUserInput struct {
	Email        string
	Username     *string
	Name         *string
	PasswordHash *string // nil for OAuth-only users
}

// StaffPermissionInput is one grant in a SetPermissions replacement set.
type StaffPermissionInput struct {
	Permission  string
	ProgrammeID *string
}

// Store is the identity service's data layer. Implementations must keep
// each method's writes atomic: a method that emits an event writes the
// outbox row in the SAME transaction as the state change (plan §5).
//
//   - CreateUser inserts the user and an outbox row of type user.created.
//   - VerifyEmail consumes the token, marks the user verified and inserts
//     an outbox row of type user.verified, all in one transaction.
//   - ResetPassword consumes the token, sets the new hash, revokes all of
//     the user's refresh tokens and inserts an outbox row of type
//     password.reset, all in one transaction.
//   - SetPermissions replaces the grant set and inserts an outbox row of
//     type permissions.changed, all in one transaction.
//   - RotateRefreshToken revokes the presented token and issues a new one
//     in the same family in one transaction; presenting an already-revoked
//     token revokes the whole family and returns ErrTokenReuse.
//   - ChangePassword sets the new hash and revokes all refresh tokens.
type Store interface {
	// Users.
	CreateUser(ctx context.Context, in CreateUserInput) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
	// GetUserByIdentifier finds a user by email or username (CITEXT).
	GetUserByIdentifier(ctx context.Context, identifier string) (*User, error)
	UpdateUserProfile(ctx context.Context, userID string, name *string) (*User, error)
	ChangePassword(ctx context.Context, userID, newHash string) error
	// UpdateUserAdmin changes role/access/name. Nil role/access/name
	// leaves that field unchanged. Only callers that already enforced
	// ADMIN may call this.
	UpdateUserAdmin(ctx context.Context, userID string, role *string, access *bool, name *string) (*User, error)
	// ListUsers returns one page (newest first) and the next cursor,
	// or "" when there is no further page. cursor is opaque ("" = first
	// page); limit is clamped to 1..100 by the implementation.
	ListUsers(ctx context.Context, cursor string, limit int) ([]*User, string, error)

	// Verification tokens.
	// IssueVerificationToken stores a hashed token and returns the raw
	// token (hex, 32 random bytes). Any previous token of the same kind
	// for the same identifier is replaced.
	IssueVerificationToken(ctx context.Context, identifier, kind string, ttl time.Duration) (string, error)
	// VerifyEmail consumes an email_verification token and marks the
	// user verified. identifier is the "verify:<userID>" value the token
	// was issued under; the returned user is the verified user.
	// Tracking is the browser's tracking context (_fbp/_fbc cookies,
	// fbclid, IP, UA) for the user.verified outbox event, so the
	// server CompleteRegistration matches the browser's; an empty
	// context (Google sign-in, where there is no browser
	// verification) is fine.
	VerifyEmail(ctx context.Context, raw string, trackCtx tracking.Context) (*User, error)
	// ResetPassword consumes a password_reset token and sets the new
	// password hash. Returns the user whose password was reset.
	ResetPassword(ctx context.Context, raw, newHash string) (*User, error)

	// Refresh tokens.
	// CreateRefreshToken stores a hashed token and returns the raw token.
	CreateRefreshToken(ctx context.Context, userID, familyID, deviceLabel string, ttl time.Duration) (string, error)
	// RotateRefreshToken validates the presented token, revokes it and
	// issues a new raw token in the same family. Returns the new raw
	// token and the owning user ID.
	RotateRefreshToken(ctx context.Context, raw string) (newRaw string, userID string, err error)
	// RevokeRefreshToken revokes one token. Unknown tokens are a no-op
	// (sign-out is idempotent).
	RevokeRefreshToken(ctx context.Context, raw string) error
	// RevokeAllRefreshTokens revokes every live token for the user.
	RevokeAllRefreshTokens(ctx context.Context, userID string) error

	// OAuth accounts.
	// LinkOAuthAccount upserts an oauth_accounts row for the user.
	LinkOAuthAccount(ctx context.Context, userID, provider, providerAccountID string, accessToken, refreshToken *string, expiresAt *time.Time) error
	// GetUserByOAuthAccount finds the user linked to a provider account.
	GetUserByOAuthAccount(ctx context.Context, provider, providerAccountID string) (*User, error)

	// Staff permissions.
	GetPermissions(ctx context.Context, userID string) ([]*StaffPermission, error)
	SetPermissions(ctx context.Context, userID string, perms []StaffPermissionInput) ([]*StaffPermission, error)
	HasPermission(ctx context.Context, userID, permission string) (bool, error)
	UserIsStaff(ctx context.Context, userID string) (bool, error)

	// Outbox, for tests and debugging. Production writes go through the
	// transactional methods above; this only reads.
	ListOutbox(ctx context.Context, limit int) ([]*OutboxEvent, error)

	// Ping checks database reachability (used by /ready).
	Ping(ctx context.Context) error
}
