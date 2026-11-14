// Integration tests for pgStore against a real local PostgreSQL.
// They need TEST_DATABASE_URL (a scratch database on localhost) and
// skip when it is unset. The setup drops and recreates the database
// and applies migrations 000001+000002, so each run starts clean.
// NEVER point TEST_DATABASE_URL at Neon or any shared database.
package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/hopealbert/ruqqy/shared/migrate"
	"github.com/hopealbert/ruqqy/shared/tracking"
)

// setupTestDB drops and recreates the TEST_DATABASE_URL database,
// applies migrations and returns a pgStore. It refuses non-localhost
// URLs so a test run can never wipe a remote database.
func setupTestDB(t *testing.T) *pgStore {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping Postgres integration tests")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	host := u.Hostname()
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		t.Fatalf("refusing non-localhost TEST_DATABASE_URL host %q", host)
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		t.Fatal("TEST_DATABASE_URL has no database name")
	}

	ctx := context.Background()
	admin := *u
	admin.Path = "/postgres"
	adminPool, err := pgxpool.New(ctx, admin.String())
	if err != nil {
		t.Fatalf("admin connect: %v", err)
	}
	defer adminPool.Close()
	if _, err := adminPool.Exec(ctx, `DROP DATABASE IF EXISTS "`+strings.ReplaceAll(dbName, `"`, `""`)+`"`); err != nil {
		t.Fatalf("drop database: %v", err)
	}
	if err := migrate.EnsureDatabase(ctx, admin.String(), dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	applied, err := migrate.Apply(ctx, pool, "migrations")
	if err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if len(applied) != 2 {
		t.Fatalf("applied versions = %v, want [1 2] on a fresh database", applied)
	}
	return NewPGStore(pool).(*pgStore)
}

func mustHash(t *testing.T, password string) *string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	s := string(hash)
	return &s
}

func mustCreateUser(t *testing.T, s Store, email string) *User {
	t.Helper()
	u, err := s.CreateUser(context.Background(), CreateUserInput{
		Email:        email,
		PasswordHash: mustHash(t, "secret123"),
	})
	if err != nil {
		t.Fatalf("CreateUser(%s): %v", email, err)
	}
	return u
}

func TestPGStoreSchemaTables(t *testing.T) {
	s := setupTestDB(t)
	var count int
	err := s.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM information_schema.tables
		 WHERE table_schema = 'public' AND table_name IN
		 ('users','oauth_accounts','refresh_tokens','verification_tokens',
		  'staff_permissions','outbox','schema_migrations')`).Scan(&count)
	if err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if count != 7 {
		t.Fatalf("tables present = %d, want 7", count)
	}
}

func TestPGStoreCreateUserConflict(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	mustCreateUser(t, s, "pg1@example.com")
	username := "pguser"
	if _, err := s.CreateUser(ctx, CreateUserInput{
		Email: "pg2@example.com", Username: &username, PasswordHash: mustHash(t, "secret123"),
	}); err != nil {
		t.Fatalf("CreateUser with username: %v", err)
	}
	// Duplicate email (CITEXT: case-insensitive).
	if _, err := s.CreateUser(ctx, CreateUserInput{
		Email: "PG1@EXAMPLE.COM", PasswordHash: mustHash(t, "secret123"),
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate email err = %v, want ErrConflict", err)
	}
	// Duplicate username (case-insensitive).
	if _, err := s.CreateUser(ctx, CreateUserInput{
		Email: "pg3@example.com", Username: &username, PasswordHash: mustHash(t, "secret123"),
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate username err = %v, want ErrConflict", err)
	}
}

func TestPGStoreVerifyEmailFlow(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	u := mustCreateUser(t, s, "pgverify@example.com")
	raw, err := s.IssueVerificationToken(ctx, "verify:"+u.ID, "email_verification", VerifyTokenTTL)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	verified, err := s.VerifyEmail(ctx, raw, tracking.Context{})
	if err != nil {
		t.Fatalf("VerifyEmail: %v", err)
	}
	if verified.EmailVerifiedAt == nil {
		t.Fatal("user must be verified after VerifyEmail")
	}
	// Second use is rejected.
	if _, err := s.VerifyEmail(ctx, raw, tracking.Context{}); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("second VerifyEmail err = %v, want ErrInvalidToken", err)
	}
	// Outbox holds user.created and user.verified, in order.
	events, err := s.ListOutbox(ctx, 10)
	if err != nil {
		t.Fatalf("ListOutbox: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("outbox rows = %d, want 2", len(events))
	}
	types := map[string]bool{events[0].Type: true, events[1].Type: true}
	if !types["user.created"] || !types["user.verified"] {
		t.Fatalf("outbox types = %v, want user.created + user.verified", types)
	}
}

func TestPGStoreRefreshRotationAndReuse(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	u := mustCreateUser(t, s, "pgrefresh@example.com")
	family, err := NewTokenFamily()
	if err != nil {
		t.Fatalf("NewTokenFamily: %v", err)
	}
	raw, err := s.CreateRefreshToken(ctx, u.ID, family, "test-agent", RefreshTokenTTL)
	if err != nil {
		t.Fatalf("CreateRefreshToken: %v", err)
	}
	rotated, userID, err := s.RotateRefreshToken(ctx, raw)
	if err != nil {
		t.Fatalf("RotateRefreshToken: %v", err)
	}
	if userID != u.ID || rotated == raw {
		t.Fatalf("rotated = %q user = %q, want new token for %s", rotated, userID, u.ID)
	}
	// Replaying the revoked token is reuse.
	if _, _, err := s.RotateRefreshToken(ctx, raw); !errors.Is(err, ErrTokenReuse) {
		t.Fatalf("replay err = %v, want ErrTokenReuse", err)
	}
	// The family is revoked: the rotated token is dead too.
	if _, _, err := s.RotateRefreshToken(ctx, rotated); !errors.Is(err, ErrTokenReuse) {
		t.Fatalf("rotated-after-reuse err = %v, want ErrTokenReuse", err)
	}
}

func TestPGStorePermissions(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	u := mustCreateUser(t, s, "pgperms@example.com")
	staff, err := s.UserIsStaff(ctx, u.ID)
	if err != nil || staff {
		t.Fatalf("UserIsStaff = %v, %v; want false, nil", staff, err)
	}
	perms, err := s.SetPermissions(ctx, u.ID, []StaffPermissionInput{
		{Permission: "MANAGE_USERS"},
		{Permission: "MANAGE_COURSES"},
	})
	if err != nil {
		t.Fatalf("SetPermissions: %v", err)
	}
	if len(perms) != 2 {
		t.Fatalf("perms = %d, want 2", len(perms))
	}
	has, err := s.HasPermission(ctx, u.ID, "MANAGE_USERS")
	if err != nil || !has {
		t.Fatalf("HasPermission(MANAGE_USERS) = %v, %v; want true, nil", has, err)
	}
	staff, _ = s.UserIsStaff(ctx, u.ID)
	if !staff {
		t.Fatal("UserIsStaff must be true after grants")
	}
	// Replace with an empty set: revoked.
	perms, err = s.SetPermissions(ctx, u.ID, []StaffPermissionInput{})
	if err != nil {
		t.Fatalf("SetPermissions empty: %v", err)
	}
	if len(perms) != 0 {
		t.Fatalf("perms after revoke = %d, want 0", len(perms))
	}
	// Outbox holds the two permissions.changed events.
	events, err := s.ListOutbox(ctx, 10)
	if err != nil {
		t.Fatalf("ListOutbox: %v", err)
	}
	changed := 0
	for _, e := range events {
		if e.Type == "permissions.changed" {
			changed++
		}
	}
	if changed != 2 {
		t.Fatalf("permissions.changed rows = %d, want 2", changed)
	}
}

func TestPGStoreResetPassword(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	u := mustCreateUser(t, s, "pgreset@example.com")
	family, _ := NewTokenFamily()
	raw, err := s.CreateRefreshToken(ctx, u.ID, family, "test-agent", RefreshTokenTTL)
	if err != nil {
		t.Fatalf("CreateRefreshToken: %v", err)
	}
	token, err := s.IssueVerificationToken(ctx, "reset:"+u.ID, "password_reset", ResetTokenTTL)
	if err != nil {
		t.Fatalf("issue reset token: %v", err)
	}
	updated, err := s.ResetPassword(ctx, token, *mustHash(t, "newpass456"))
	if err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*updated.PasswordHash), []byte("newpass456")); err != nil {
		t.Fatal("new password hash does not verify")
	}
	// Refresh tokens were revoked with the reset.
	if _, _, err := s.RotateRefreshToken(ctx, raw); !errors.Is(err, ErrTokenReuse) {
		t.Fatalf("rotate after reset err = %v, want ErrTokenReuse", err)
	}
	// Token is single-use.
	if _, err := s.ResetPassword(ctx, token, *mustHash(t, "another789")); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("second reset err = %v, want ErrInvalidToken", err)
	}
}

func TestPGStoreListUsersPagination(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	for _, email := range []string{"pg-a@example.com", "pg-b@example.com", "pg-c@example.com"} {
		mustCreateUser(t, s, email)
		// Distinct created_at values keep the ordering deterministic.
		time.Sleep(2 * time.Millisecond)
	}
	page1, next, err := s.ListUsers(ctx, "", 2)
	if err != nil {
		t.Fatalf("ListUsers page 1: %v", err)
	}
	if len(page1) != 2 || next == "" {
		t.Fatalf("page 1 = %d users, next = %q; want 2 + cursor", len(page1), next)
	}
	page2, next2, err := s.ListUsers(ctx, next, 2)
	if err != nil {
		t.Fatalf("ListUsers page 2: %v", err)
	}
	if len(page2) != 1 || next2 != "" {
		t.Fatalf("page 2 = %d users, next = %q; want 1 + empty", len(page2), next2)
	}
	seen := map[string]bool{}
	for _, u := range append(page1, page2...) {
		seen[u.Email] = true
	}
	if len(seen) != 3 {
		t.Fatalf("paged users = %v, want 3 distinct", seen)
	}
}
