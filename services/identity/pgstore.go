// Package main — PostgreSQL Store implementation for the identity service.
//
// pgStore is the pgx-backed implementation of Store. Every method that
// emits a domain event writes its outbox row in the SAME transaction as
// the state change (plan §5), so an event is never published without its
// state change and vice versa.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// userColumns is the full users column list, in scan order for scanUser.
const userColumns = "id, email, username, name, password_hash, role, access, email_verified_at, image, created_at, updated_at"

// NewPool opens a pgx connection pool for databaseURL and verifies the
// database is reachable.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// pgStore is the PostgreSQL implementation of Store.
type pgStore struct {
	pool *pgxpool.Pool
}

// NewPGStore returns a Store backed by pool.
func NewPGStore(pool *pgxpool.Pool) Store {
	return &pgStore{pool: pool}
}

// db is the subset of pgxpool.Pool / pgx.Tx used by the helpers below, so
// the same code runs against the pool or inside a transaction.
type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func scanUser(row pgx.Row) (*User, error) {
	var u User
	err := row.Scan(
		&u.ID, &u.Email, &u.Username, &u.Name, &u.PasswordHash,
		&u.Role, &u.Access, &u.EmailVerifiedAt, &u.Image,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// isUniqueViolation reports whether err is a PostgreSQL unique-violation
// (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// insertOutbox writes one outbox row. event_id is a fresh UUIDv4 from
// NewTokenFamily; payload is marshalled to JSONB.
//
// insertOutboxWithEventID is the same write with a caller-chosen
// event_id. It is for events Meta must dedupe against a browser
// event: the event_id MUST be the deterministic
// tracking.EventID(domainType, aggregateID) (UUIDv5), so the server
// event and the browser event for the same conversion carry the
// SAME event_id. Use plain insertOutbox (random ID) for every other
// event.
func insertOutbox(ctx context.Context, q db, aggregate, aggregateID, typ string, payload map[string]any) error {
	eventID, err := NewTokenFamily()
	if err != nil {
		return err
	}
	return insertOutboxWithEventID(ctx, q, eventID, aggregate, aggregateID, typ, payload)
}

func insertOutboxWithEventID(ctx context.Context, q db, eventID, aggregate, aggregateID, typ string, payload map[string]any) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx,
		`INSERT INTO outbox (event_id, aggregate, aggregate_id, type, payload)
		 VALUES ($1, $2, $3, $4, $5)`,
		eventID, aggregate, aggregateID, typ, payloadJSON)
	return err
}

// withTx runs fn inside a transaction, rolling back on error.
func (s *pgStore) withTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// --- Users ---

func (s *pgStore) CreateUser(ctx context.Context, in CreateUserInput) (*User, error) {
	var user *User
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		u, err := scanUser(tx.QueryRow(ctx,
			`INSERT INTO users (email, username, name, password_hash)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+userColumns,
			in.Email, in.Username, in.Name, in.PasswordHash))
		if err != nil {
			return err
		}
		user = u
		return insertOutbox(ctx, tx, "user", u.ID, "user.created", map[string]any{
			"user_id": u.ID,
			"email":   u.Email,
		})
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return user, nil
}

func (s *pgStore) GetUserByID(ctx context.Context, id string) (*User, error) {
	u, err := scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (s *pgStore) GetUserByIdentifier(ctx context.Context, identifier string) (*User, error) {
	u, err := scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE email = $1 OR username = $1`, identifier))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (s *pgStore) UpdateUserProfile(ctx context.Context, userID string, name *string) (*User, error) {
	u, err := scanUser(s.pool.QueryRow(ctx,
		`UPDATE users SET name = $1 WHERE id = $2 RETURNING `+userColumns,
		name, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (s *pgStore) ChangePassword(ctx context.Context, userID, newHash string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE users SET password_hash = $1 WHERE id = $2`, newHash, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		_, err = tx.Exec(ctx,
			`UPDATE refresh_tokens SET revoked_at = now()
			 WHERE user_id = $1 AND revoked_at IS NULL`, userID)
		return err
	})
}

// UpdateUserAdmin changes role/access/name. Nil role/access/name leaves
// that field unchanged. An invalid role value is an error.
func (s *pgStore) UpdateUserAdmin(ctx context.Context, userID string, role *string, access *bool, name *string) (*User, error) {
	if role != nil && *role != "USER" && *role != "ADMIN" {
		return nil, fmt.Errorf("identity: invalid role %q", *role)
	}
	if role == nil && access == nil && name == nil {
		return s.GetUserByID(ctx, userID)
	}

	setClauses := make([]string, 0, 3)
	args := make([]any, 0, 4)
	if role != nil {
		args = append(args, *role)
		setClauses = append(setClauses, fmt.Sprintf("role = $%d", len(args)))
	}
	if access != nil {
		args = append(args, *access)
		setClauses = append(setClauses, fmt.Sprintf("access = $%d", len(args)))
	}
	if name != nil {
		args = append(args, *name)
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", len(args)))
	}
	args = append(args, userID)
	query := fmt.Sprintf(`UPDATE users SET %s WHERE id = $%d RETURNING %s`,
		strings.Join(setClauses, ", "), len(args), userColumns)

	u, err := scanUser(s.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

// ListUsers pages users newest-first. The cursor codec lives in
// pagination.go (EncodeCursor/DecodeCursor); a malformed cursor is
// treated as the first page.
func (s *pgStore) ListUsers(ctx context.Context, cursor string, limit int) ([]*User, string, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var rows pgx.Rows
	var err error
	if cursorTime, cursorID, cerr := DecodeCursor(cursor); cerr == nil {
		rows, err = s.pool.Query(ctx,
			`SELECT `+userColumns+` FROM users
			 WHERE (created_at, id) < ($1, $2)
			 ORDER BY created_at DESC, id DESC
			 LIMIT $3`,
			cursorTime, cursorID, limit+1)
	} else {
		rows, err = s.pool.Query(ctx,
			`SELECT `+userColumns+` FROM users
			 ORDER BY created_at DESC, id DESC
			 LIMIT $1`,
			limit+1)
	}
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	users := make([]*User, 0, limit+1)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, "", err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}

	var next string
	if len(users) > limit {
		users = users[:limit]
		last := users[len(users)-1]
		next = EncodeCursor(last.CreatedAt, last.ID)
	}
	return users, next, nil
}

// --- Verification tokens ---

func (s *pgStore) IssueVerificationToken(ctx context.Context, identifier, kind string, ttl time.Duration) (string, error) {
	raw, err := NewVerificationToken()
	if err != nil {
		return "", err
	}
	_, err = s.pool.Exec(ctx,
		`DELETE FROM verification_tokens WHERE identifier = $1 AND kind = $2`,
		identifier, kind)
	if err != nil {
		return "", err
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO verification_tokens (identifier, token_hash, kind, expires_at)
		 VALUES ($1, $2, $3, $4)`,
		identifier, HashToken(raw), kind, time.Now().Add(ttl))
	if err != nil {
		return "", err
	}
	return raw, nil
}

// verificationTokenRow is one row of verification_tokens.
type verificationTokenRow struct {
	id         string
	identifier string
	expiresAt  time.Time
}

func lookupVerificationToken(ctx context.Context, q db, raw, kind string) (*verificationTokenRow, error) {
	var tok verificationTokenRow
	err := q.QueryRow(ctx,
		`SELECT id, identifier, expires_at FROM verification_tokens
		 WHERE token_hash = $1 AND kind = $2 AND used_at IS NULL`,
		HashToken(raw), kind).Scan(&tok.id, &tok.identifier, &tok.expiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	if tok.expiresAt.Before(time.Now()) {
		return nil, ErrInvalidToken
	}
	return &tok, nil
}

// userIDFromTokenIdentifier strips the "verify:" / "reset:" prefix and
// returns the user id, or false when the prefix is absent.
func userIDFromTokenIdentifier(identifier, prefix string) (string, bool) {
	if !strings.HasPrefix(identifier, prefix) {
		return "", false
	}
	return strings.TrimPrefix(identifier, prefix), true
}

func (s *pgStore) VerifyEmail(ctx context.Context, raw string, trackCtx tracking.Context) (*User, error) {
	tok, err := lookupVerificationToken(ctx, s.pool, raw, "email_verification")
	if err != nil {
		return nil, err
	}
	userID, ok := userIDFromTokenIdentifier(tok.identifier, "verify:")
	if !ok {
		return nil, ErrInvalidToken
	}

	var user *User
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE verification_tokens SET used_at = now() WHERE id = $1`, tok.id); err != nil {
			return err
		}
		u, err := scanUser(tx.QueryRow(ctx,
			`UPDATE users SET email_verified_at = now() WHERE id = $1 RETURNING `+userColumns,
			userID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		user = u
		// user.verified, in the same transaction as the verification.
		// The event_id is the DETERMINISTIC tracking.EventID for
		// this user (UUIDv5) — the same event_id the browser fires
		// for the same verification, so Meta deduplicates the pair.
		// The payload carries the email (em) and the browser
		// tracking context (fbp/fbc/fbclid/IP/UA) when the BFF
		// forwarded it.
		payload := map[string]any{
			"user_id": u.ID,
			"email":   u.Email,
		}
		if !trackCtx.IsZero() {
			payload["tracking"] = trackCtx
		}
		return insertOutboxWithEventID(ctx, tx, tracking.EventID("user.verified", u.ID), "user", u.ID, "user.verified", payload)
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *pgStore) ResetPassword(ctx context.Context, raw, newHash string) (*User, error) {
	tok, err := lookupVerificationToken(ctx, s.pool, raw, "password_reset")
	if err != nil {
		return nil, err
	}
	userID, ok := userIDFromTokenIdentifier(tok.identifier, "reset:")
	if !ok {
		return nil, ErrInvalidToken
	}

	var user *User
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE verification_tokens SET used_at = now() WHERE id = $1`, tok.id); err != nil {
			return err
		}
		u, err := scanUser(tx.QueryRow(ctx,
			`UPDATE users SET password_hash = $1 WHERE id = $2 RETURNING `+userColumns,
			newHash, userID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		user = u
		if _, err := tx.Exec(ctx,
			`UPDATE refresh_tokens SET revoked_at = now()
			 WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
			return err
		}
		return insertOutbox(ctx, tx, "user", u.ID, "password.reset", map[string]any{
			"user_id": u.ID,
		})
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

// --- Refresh tokens ---

// refreshTokenRow is the subset of refresh_tokens columns needed for rotation.
type refreshTokenRow struct {
	id          string
	userID      string
	familyID    string
	deviceLabel *string
	expiresAt   time.Time
	revokedAt   *time.Time
}

func lookupRefreshToken(ctx context.Context, q db, raw string) (*refreshTokenRow, error) {
	var tok refreshTokenRow
	err := q.QueryRow(ctx,
		`SELECT id, user_id, family_id, device_label, expires_at, revoked_at
		 FROM refresh_tokens WHERE token_hash = $1`,
		HashToken(raw)).Scan(
		&tok.id, &tok.userID, &tok.familyID, &tok.deviceLabel, &tok.expiresAt, &tok.revokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	return &tok, nil
}

func (s *pgStore) CreateRefreshToken(ctx context.Context, userID, familyID, deviceLabel string, ttl time.Duration) (string, error) {
	raw, err := NewRefreshToken()
	if err != nil {
		return "", err
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, family_id, device_label, expires_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		userID, HashToken(raw), familyID, deviceLabel, time.Now().Add(ttl))
	if err != nil {
		return "", err
	}
	return raw, nil
}

func (s *pgStore) RotateRefreshToken(ctx context.Context, raw string) (string, string, error) {
	tok, err := lookupRefreshToken(ctx, s.pool, raw)
	if err != nil {
		return "", "", err
	}
	if tok.revokedAt != nil {
		// Reuse of an already-revoked token: revoke the whole family.
		if _, err := s.pool.Exec(ctx,
			`UPDATE refresh_tokens SET revoked_at = now()
			 WHERE family_id = $1 AND revoked_at IS NULL`, tok.familyID); err != nil {
			return "", "", err
		}
		return "", "", ErrTokenReuse
	}
	if tok.expiresAt.Before(time.Now()) {
		return "", "", ErrInvalidToken
	}

	newRaw, err := NewRefreshToken()
	if err != nil {
		return "", "", err
	}
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1`, tok.id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO refresh_tokens (user_id, token_hash, family_id, device_label, expires_at)
			 VALUES ($1, $2, $3, $4, $5)`,
			tok.userID, HashToken(newRaw), tok.familyID, tok.deviceLabel,
			time.Now().Add(RefreshTokenTTL))
		return err
	})
	if err != nil {
		return "", "", err
	}
	return newRaw, tok.userID, nil
}

func (s *pgStore) RevokeRefreshToken(ctx context.Context, raw string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now()
		 WHERE token_hash = $1 AND revoked_at IS NULL`, HashToken(raw))
	return err
}

func (s *pgStore) RevokeAllRefreshTokens(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now()
		 WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

// --- OAuth accounts ---

func (s *pgStore) LinkOAuthAccount(ctx context.Context, userID, provider, providerAccountID string, accessToken, refreshToken *string, expiresAt *time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO oauth_accounts (user_id, provider, provider_account_id, access_token, refresh_token, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (provider, provider_account_id) DO UPDATE SET
		   access_token = EXCLUDED.access_token,
		   refresh_token = EXCLUDED.refresh_token,
		   expires_at = EXCLUDED.expires_at`,
		userID, provider, providerAccountID, accessToken, refreshToken, expiresAt)
	return err
}

func (s *pgStore) GetUserByOAuthAccount(ctx context.Context, provider, providerAccountID string) (*User, error) {
	u, err := scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users
		 JOIN oauth_accounts ON oauth_accounts.user_id = users.id
		 WHERE oauth_accounts.provider = $1 AND oauth_accounts.provider_account_id = $2`,
		provider, providerAccountID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

// --- Staff permissions ---

func scanPermission(row pgx.Row) (*StaffPermission, error) {
	var p StaffPermission
	err := row.Scan(&p.ID, &p.UserID, &p.Permission, &p.ProgrammeID, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

const permissionColumns = "id, user_id, permission, programme_id, created_at"

func (s *pgStore) GetPermissions(ctx context.Context, userID string) ([]*StaffPermission, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+permissionColumns+` FROM staff_permissions
		 WHERE user_id = $1 ORDER BY permission, created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	perms := make([]*StaffPermission, 0)
	for rows.Next() {
		p, err := scanPermission(rows)
		if err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

func (s *pgStore) SetPermissions(ctx context.Context, userID string, perms []StaffPermissionInput) ([]*StaffPermission, error) {
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`DELETE FROM staff_permissions WHERE user_id = $1`, userID); err != nil {
			return err
		}
		for _, p := range perms {
			if _, err := tx.Exec(ctx,
				`INSERT INTO staff_permissions (user_id, permission, programme_id)
				 VALUES ($1, $2, $3)`,
				userID, p.Permission, p.ProgrammeID); err != nil {
				return err
			}
		}
		names := make([]string, 0, len(perms))
		for _, p := range perms {
			names = append(names, p.Permission)
		}
		return insertOutbox(ctx, tx, "permission", userID, "permissions.changed", map[string]any{
			"user_id":     userID,
			"permissions": names,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.GetPermissions(ctx, userID)
}

func (s *pgStore) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM staff_permissions WHERE user_id = $1 AND permission = $2)`,
		userID, permission).Scan(&exists)
	return exists, err
}

func (s *pgStore) UserIsStaff(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM staff_permissions WHERE user_id = $1)`,
		userID).Scan(&exists)
	return exists, err
}

// --- Outbox / health ---

func (s *pgStore) ListOutbox(ctx context.Context, limit int) ([]*OutboxEvent, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id, event_id, aggregate, aggregate_id, type, payload, created_at, published_at
		 FROM outbox ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]*OutboxEvent, 0, limit)
	for rows.Next() {
		var e OutboxEvent
		if err := rows.Scan(
			&e.ID, &e.EventID, &e.Aggregate, &e.AggregateID, &e.Type,
			&e.Payload, &e.CreatedAt, &e.PublishedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, rows.Err()
}

func (s *pgStore) Ping(ctx context.Context) error {
	var one int
	return s.pool.QueryRow(ctx, `SELECT 1`).Scan(&one)
}
