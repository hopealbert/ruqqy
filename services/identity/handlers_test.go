// Handler tests for the identity service. They run against an
// in-memory fake Store and the real HTTP stack (Server.Handler), so no
// database is needed. Store behaviour itself is covered by
// pgstore_test.go against local Postgres.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hopealbert/ruqqy/shared/auth"
	"github.com/hopealbert/ruqqy/shared/tracking"
)

// --- Fake store -------------------------------------------------------

type fakeVerifToken struct {
	raw        string
	identifier string
	kind       string
	expiresAt  time.Time
	usedAt     *time.Time
}

type fakeRefreshToken struct {
	userID      string
	familyID    string
	deviceLabel *string
	expiresAt   time.Time
	revokedAt   *time.Time
}

type fakeStore struct {
	mu       sync.Mutex
	users    map[string]*User
	emailIdx map[string]string
	userIdx  map[string]string
	verif    map[string]*fakeVerifToken // keyed by token hash
	refresh  map[string]*fakeRefreshToken
	perms    map[string][]*StaffPermission
	oauth    map[string]string // provider|providerAccountID -> userID
	outbox   []*OutboxEvent
	lastRaw  map[string]string // identifier|kind -> raw token (tests only)
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:    make(map[string]*User),
		emailIdx: make(map[string]string),
		userIdx:  make(map[string]string),
		verif:    make(map[string]*fakeVerifToken),
		refresh:  make(map[string]*fakeRefreshToken),
		perms:    make(map[string][]*StaffPermission),
		oauth:    make(map[string]string),
		lastRaw:  make(map[string]string),
	}
}

func (f *fakeStore) newID() string {
	id, err := NewTokenFamily()
	if err != nil {
		panic(err)
	}
	return id
}

func (f *fakeStore) pushOutbox(aggregate, aggregateID, typ string, payload map[string]any) {
	b, _ := json.Marshal(payload)
	f.outbox = append([]*OutboxEvent{{
		ID:          f.newID(),
		EventID:     f.newID(),
		Aggregate:   aggregate,
		AggregateID: aggregateID,
		Type:        typ,
		Payload:     b,
		CreatedAt:   time.Now(),
	}}, f.outbox...)
}

func (f *fakeStore) CreateUser(ctx context.Context, in CreateUserInput) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, dup := f.emailIdx[strings.ToLower(in.Email)]; dup {
		return nil, ErrConflict
	}
	if in.Username != nil {
		if _, dup := f.userIdx[strings.ToLower(*in.Username)]; dup {
			return nil, ErrConflict
		}
	}
	now := time.Now()
	user := &User{
		ID:           f.newID(),
		Email:        in.Email,
		Username:     in.Username,
		Name:         in.Name,
		PasswordHash: in.PasswordHash,
		Role:         "USER",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	f.users[user.ID] = user
	f.emailIdx[strings.ToLower(user.Email)] = user.ID
	if user.Username != nil {
		f.userIdx[strings.ToLower(*user.Username)] = user.ID
	}
	f.pushOutbox("user", user.ID, "user.created", map[string]any{
		"user_id": user.ID, "email": user.Email,
	})
	return user, nil
}

func (f *fakeStore) GetUserByID(ctx context.Context, id string) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) GetUserByIdentifier(ctx context.Context, identifier string) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := strings.ToLower(identifier)
	if id, ok := f.emailIdx[key]; ok {
		return f.users[id], nil
	}
	if id, ok := f.userIdx[key]; ok {
		return f.users[id], nil
	}
	return nil, ErrNotFound
}

func (f *fakeStore) UpdateUserProfile(ctx context.Context, userID string, name *string) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	u.Name = name
	u.UpdatedAt = time.Now()
	return u, nil
}

func (f *fakeStore) ChangePassword(ctx context.Context, userID, newHash string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[userID]
	if !ok {
		return ErrNotFound
	}
	u.PasswordHash = &newHash
	u.UpdatedAt = time.Now()
	now := time.Now()
	for _, t := range f.refresh {
		if t.userID == userID && t.revokedAt == nil {
			t.revokedAt = &now
		}
	}
	return nil
}

func (f *fakeStore) UpdateUserAdmin(ctx context.Context, userID string, role *string, access *bool, name *string) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	if role != nil {
		if *role != "USER" && *role != "ADMIN" {
			return nil, ErrNotFound
		}
		u.Role = *role
	}
	if access != nil {
		u.Access = *access
	}
	if name != nil {
		u.Name = name
	}
	u.UpdatedAt = time.Now()
	return u, nil
}

func (f *fakeStore) ListUsers(ctx context.Context, cursor string, limit int) ([]*User, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	all := make([]*User, 0, len(f.users))
	for _, u := range f.users {
		all = append(all, u)
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].CreatedAt.Equal(all[j].CreatedAt) {
			return all[i].CreatedAt.After(all[j].CreatedAt)
		}
		return all[i].ID > all[j].ID
	})
	if cursor != "" {
		if ct, cid, err := DecodeCursor(cursor); err == nil {
			kept := make([]*User, 0, len(all))
			for _, u := range all {
				if u.CreatedAt.Before(ct) || (u.CreatedAt.Equal(ct) && u.ID < cid) {
					kept = append(kept, u)
				}
			}
			all = kept
		}
	}
	var next string
	if len(all) > limit {
		last := all[limit-1]
		next = EncodeCursor(last.CreatedAt, last.ID)
		all = all[:limit]
	}
	return all, next, nil
}

func (f *fakeStore) IssueVerificationToken(ctx context.Context, identifier, kind string, ttl time.Duration) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, err := NewVerificationToken()
	if err != nil {
		return "", err
	}
	for h, t := range f.verif {
		if t.identifier == identifier && t.kind == kind {
			delete(f.verif, h)
		}
	}
	f.verif[HashToken(raw)] = &fakeVerifToken{
		raw: raw, identifier: identifier, kind: kind, expiresAt: time.Now().Add(ttl),
	}
	f.lastRaw[identifier+"|"+kind] = raw
	return raw, nil
}

func (f *fakeStore) lookupVerif(raw, kind string) (*fakeVerifToken, error) {
	t, ok := f.verif[HashToken(raw)]
	if !ok || t.kind != kind || t.usedAt != nil || t.expiresAt.Before(time.Now()) {
		return nil, ErrInvalidToken
	}
	return t, nil
}

func (f *fakeStore) VerifyEmail(ctx context.Context, raw string, trackCtx tracking.Context) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, err := f.lookupVerif(raw, "email_verification")
	if err != nil {
		return nil, err
	}
	userID, ok := userIDFromTokenIdentifier(t.identifier, "verify:")
	if !ok {
		return nil, ErrInvalidToken
	}
	u, ok := f.users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now()
	t.usedAt = &now
	u.EmailVerifiedAt = &now
	u.UpdatedAt = now
	payload := map[string]any{
		"user_id": u.ID, "email": u.Email,
	}
	if !trackCtx.IsZero() {
		payload["tracking"] = trackCtx
	}
	f.pushOutbox("user", u.ID, "user.verified", payload)
	return u, nil
}

func (f *fakeStore) ResetPassword(ctx context.Context, raw, newHash string) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, err := f.lookupVerif(raw, "password_reset")
	if err != nil {
		return nil, err
	}
	userID, ok := userIDFromTokenIdentifier(t.identifier, "reset:")
	if !ok {
		return nil, ErrInvalidToken
	}
	u, ok := f.users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now()
	t.usedAt = &now
	u.PasswordHash = &newHash
	u.UpdatedAt = now
	for _, rt := range f.refresh {
		if rt.userID == userID && rt.revokedAt == nil {
			rt.revokedAt = &now
		}
	}
	f.pushOutbox("user", u.ID, "password.reset", map[string]any{"user_id": u.ID})
	return u, nil
}

func (f *fakeStore) CreateRefreshToken(ctx context.Context, userID, familyID, deviceLabel string, ttl time.Duration) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, err := NewRefreshToken()
	if err != nil {
		return "", err
	}
	label := deviceLabel
	f.refresh[HashToken(raw)] = &fakeRefreshToken{
		userID: userID, familyID: familyID, deviceLabel: &label,
		expiresAt: time.Now().Add(ttl),
	}
	return raw, nil
}

func (f *fakeStore) RotateRefreshToken(ctx context.Context, raw string) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.refresh[HashToken(raw)]
	if !ok {
		return "", "", ErrInvalidToken
	}
	if t.revokedAt != nil {
		now := time.Now()
		for _, other := range f.refresh {
			if other.familyID == t.familyID && other.revokedAt == nil {
				other.revokedAt = &now
			}
		}
		return "", "", ErrTokenReuse
	}
	if t.expiresAt.Before(time.Now()) {
		return "", "", ErrInvalidToken
	}
	newRaw, err := NewRefreshToken()
	if err != nil {
		return "", "", err
	}
	now := time.Now()
	t.revokedAt = &now
	label := ""
	if t.deviceLabel != nil {
		label = *t.deviceLabel
	}
	f.refresh[HashToken(newRaw)] = &fakeRefreshToken{
		userID: t.userID, familyID: t.familyID, deviceLabel: &label,
		expiresAt: now.Add(RefreshTokenTTL),
	}
	return newRaw, t.userID, nil
}

func (f *fakeStore) RevokeRefreshToken(ctx context.Context, raw string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.refresh[HashToken(raw)]; ok && t.revokedAt == nil {
		now := time.Now()
		t.revokedAt = &now
	}
	return nil
}

func (f *fakeStore) RevokeAllRefreshTokens(ctx context.Context, userID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	for _, t := range f.refresh {
		if t.userID == userID && t.revokedAt == nil {
			t.revokedAt = &now
		}
	}
	return nil
}

func (f *fakeStore) LinkOAuthAccount(ctx context.Context, userID, provider, providerAccountID string, accessToken, refreshToken *string, expiresAt *time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.oauth[provider+"|"+providerAccountID] = userID
	return nil
}

func (f *fakeStore) GetUserByOAuthAccount(ctx context.Context, provider, providerAccountID string) (*User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	userID, ok := f.oauth[provider+"|"+providerAccountID]
	if !ok {
		return nil, ErrNotFound
	}
	user, ok := f.users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	return user, nil
}

func (f *fakeStore) GetPermissions(ctx context.Context, userID string) ([]*StaffPermission, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.perms[userID]
	if out == nil {
		return []*StaffPermission{}, nil
	}
	return out, nil
}

func (f *fakeStore) SetPermissions(ctx context.Context, userID string, perms []StaffPermissionInput) ([]*StaffPermission, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.users[userID]; !ok {
		return nil, ErrNotFound
	}
	now := time.Now()
	replaced := make([]*StaffPermission, 0, len(perms))
	names := make([]string, 0, len(perms))
	for _, p := range perms {
		replaced = append(replaced, &StaffPermission{
			ID:          f.newID(),
			UserID:      userID,
			Permission:  p.Permission,
			ProgrammeID: p.ProgrammeID,
			CreatedAt:   now,
		})
		names = append(names, p.Permission)
	}
	f.perms[userID] = replaced
	f.pushOutbox("permission", userID, "permissions.changed", map[string]any{
		"user_id": userID, "permissions": names,
	})
	return replaced, nil
}

func (f *fakeStore) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.perms[userID] {
		if p.Permission == permission {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeStore) UserIsStaff(ctx context.Context, userID string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.perms[userID]) > 0, nil
}

func (f *fakeStore) ListOutbox(ctx context.Context, limit int) ([]*OutboxEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if limit <= 0 {
		limit = 20
	}
	if len(f.outbox) > limit {
		return f.outbox[:limit], nil
	}
	return f.outbox, nil
}

func (f *fakeStore) Ping(ctx context.Context) error { return nil }

// lastToken returns the raw token most recently issued for an
// identifier/kind pair (test helper — the real store never reveals it).
func (f *fakeStore) lastToken(identifier, kind string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastRaw[identifier+"|"+kind]
}

// --- HTTP test helpers ------------------------------------------------

func newTestServer() (*Server, *fakeStore) {
	store := newFakeStore()
	srv := &Server{
		Store:  store,
		Mailer: nil, // verification links are not sent in tests
		Google: nil, // Google disabled in tests
		Cfg:    Config{JWTSecret: "test-secret", FrontendURL: "http://localhost:3000"},
		Log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return srv, store
}

// doReq performs one request against the service handler and returns
// the recorder. body is marshalled as JSON when non-nil.
func doReq(t *testing.T, srv *Server, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
}

type envelope struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func mustStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) envelope {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, want, rec.Body.String())
	}
	var env envelope
	decodeBody(t, rec, &env)
	return env
}

func authHeader(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

// signupVerified creates a user via the API, verifies the email and
// returns the user id. It fails the test on any unexpected step.
func signupVerified(t *testing.T, srv *Server, store *fakeStore, email, password string) string {
	t.Helper()
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": email, "password": password,
	}, nil)
	env := mustStatus(t, rec, http.StatusCreated)
	var user User
	if err := json.Unmarshal(env.Data, &user); err != nil {
		t.Fatalf("decode user: %v", err)
	}
	token := store.lastToken("verify:"+user.ID, "email_verification")
	if token == "" {
		t.Fatal("no verification token issued")
	}
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/verify-email", map[string]any{"token": token}, nil)
	mustStatus(t, rec, http.StatusOK)
	return user.ID
}

// signin returns the access + refresh tokens for a verified user.
func signin(t *testing.T, srv *Server, identifier, password string) (access, refresh string) {
	t.Helper()
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signin", map[string]any{
		"identifier": identifier, "password": password,
	}, nil)
	env := mustStatus(t, rec, http.StatusOK)
	var tokens authTokens
	if err := json.Unmarshal(env.Data, &tokens); err != nil {
		t.Fatalf("decode tokens: %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatalf("empty token pair: %+v", tokens)
	}
	return tokens.AccessToken, tokens.RefreshToken
}

// --- Tests ------------------------------------------------------------

func TestSignupVerifySigninRefreshSignout(t *testing.T) {
	srv, store := newTestServer()

	// Signup.
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": "alice@example.com", "username": "alice", "password": "secret123",
	}, nil)
	env := mustStatus(t, rec, http.StatusCreated)
	var user User
	if err := json.Unmarshal(env.Data, &user); err != nil {
		t.Fatalf("decode user: %v", err)
	}
	if user.EmailVerifiedAt != nil {
		t.Fatal("new user must be unverified")
	}

	// Signin before verification is forbidden.
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/signin", map[string]any{
		"identifier": "alice@example.com", "password": "secret123",
	}, nil)
	env = mustStatus(t, rec, http.StatusForbidden)
	if env.Error.Code != "FORBIDDEN" {
		t.Fatalf("code = %q, want FORBIDDEN", env.Error.Code)
	}

	// Verify, then sign in by username.
	token := store.lastToken("verify:"+user.ID, "email_verification")
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/verify-email", map[string]any{"token": token}, nil)
	env = mustStatus(t, rec, http.StatusOK)
	var verifiedResp VerifyEmailResponse
	if err := json.Unmarshal(env.Data, &verifiedResp); err != nil {
		t.Fatalf("decode verify response: %v", err)
	}
	// The response carries the deterministic CAPI event_id for this
	// verification — the SAME event_id the browser must fire for the
	// CompleteRegistration, so Meta deduplicates the pair.
	if want := tracking.EventID("user.verified", user.ID); verifiedResp.EventID != want {
		t.Fatalf("verify event_id = %q, want the deterministic %s", verifiedResp.EventID, want)
	}
	access, refresh := signin(t, srv, "alice", "secret123")

	// /me works with the access token.
	rec = doReq(t, srv, "GET", "/api/v1/identity/me", nil, authHeader(access))
	env = mustStatus(t, rec, http.StatusOK)
	var me meResponse
	if err := json.Unmarshal(env.Data, &me); err != nil {
		t.Fatalf("decode me: %v", err)
	}
	if me.Email != "alice@example.com" || me.ID != user.ID {
		t.Fatalf("me = %+v, want alice", me)
	}

	// Refresh rotates the refresh token. (The access token is a
	// stateless JWT: two tokens minted in the same second carry the
	// same claims and are identical — rotation applies to the refresh
	// token, not the access token.)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": refresh}, nil)
	env = mustStatus(t, rec, http.StatusOK)
	var rotated authTokens
	if err := json.Unmarshal(env.Data, &rotated); err != nil {
		t.Fatalf("decode rotated tokens: %v", err)
	}
	if rotated.RefreshToken == refresh {
		t.Fatal("refresh must rotate the refresh token")
	}
	verified, err := auth.VerifyHS256(rotated.AccessToken, "test-secret")
	if err != nil {
		t.Fatalf("rotated access token does not verify: %v", err)
	}
	if verified.Sub != user.ID {
		t.Fatalf("rotated access token sub = %q, want %q", verified.Sub, user.ID)
	}

	// The old refresh token is dead.
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": refresh}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)

	// Sign out with the current refresh token, then it is dead too.
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/signout", map[string]any{"refresh_token": rotated.RefreshToken}, nil)
	mustStatus(t, rec, http.StatusOK)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": rotated.RefreshToken}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)

	// Outbox holds the user.created + user.verified events.
	events, err := store.ListOutbox(context.Background(), 10)
	if err != nil {
		t.Fatalf("ListOutbox: %v", err)
	}
	seen := map[string]bool{}
	for _, e := range events {
		seen[e.Type] = true
	}
	if !seen["user.created"] || !seen["user.verified"] {
		t.Fatalf("outbox types = %v, want user.created + user.verified", seen)
	}
}

func TestSigninWrongPassword401(t *testing.T) {
	srv, store := newTestServer()
	signupVerified(t, srv, store, "bob@example.com", "secret123")
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signin", map[string]any{
		"identifier": "bob@example.com", "password": "wrongpass1",
	}, nil)
	env := mustStatus(t, rec, http.StatusUnauthorized)
	if env.Error.Code != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.Error.Code)
	}
	// Unknown identifier is the same 401 (no existence leak).
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/signin", map[string]any{
		"identifier": "nobody@example.com", "password": "wrongpass1",
	}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
}

func TestVerifyExpiredAndUsedToken(t *testing.T) {
	srv, store := newTestServer()
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": "carol@example.com", "password": "secret123",
	}, nil)
	env := mustStatus(t, rec, http.StatusCreated)
	var user User
	if err := json.Unmarshal(env.Data, &user); err != nil {
		t.Fatalf("decode user: %v", err)
	}

	// Expired token: issued directly with a negative TTL.
	expired, err := store.IssueVerificationToken(context.Background(), "verify:"+user.ID, "email_verification", -time.Hour)
	if err != nil {
		t.Fatalf("issue expired token: %v", err)
	}
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/verify-email", map[string]any{"token": expired}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)

	// A fresh token works once, then is spent.
	fresh, err := store.IssueVerificationToken(context.Background(), "verify:"+user.ID, "email_verification", VerifyTokenTTL)
	if err != nil {
		t.Fatalf("issue fresh token: %v", err)
	}
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/verify-email", map[string]any{"token": fresh}, nil)
	mustStatus(t, rec, http.StatusOK)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/verify-email", map[string]any{"token": fresh}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)

	// A token for a different kind is rejected.
	reset, err := store.IssueVerificationToken(context.Background(), "reset:"+user.ID, "password_reset", time.Hour)
	if err != nil {
		t.Fatalf("issue reset token: %v", err)
	}
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/verify-email", map[string]any{"token": reset}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
}

func TestUnverifiedSigninForbidden(t *testing.T) {
	srv, _ := newTestServer()
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": "dave@example.com", "password": "secret123",
	}, nil)
	mustStatus(t, rec, http.StatusCreated)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/signin", map[string]any{
		"identifier": "dave@example.com", "password": "secret123",
	}, nil)
	env := mustStatus(t, rec, http.StatusForbidden)
	if env.Error.Code != "FORBIDDEN" {
		t.Fatalf("code = %q, want FORBIDDEN", env.Error.Code)
	}
}

func TestRefreshReuseRevokesFamily(t *testing.T) {
	srv, store := newTestServer()
	signupVerified(t, srv, store, "erin@example.com", "secret123")
	_, refresh1 := signin(t, srv, "erin@example.com", "secret123")

	// First rotation succeeds.
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": refresh1}, nil)
	env := mustStatus(t, rec, http.StatusOK)
	var rotated authTokens
	if err := json.Unmarshal(env.Data, &rotated); err != nil {
		t.Fatalf("decode rotated tokens: %v", err)
	}

	// Replaying the revoked token is reuse: 401, and the family dies.
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": refresh1}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
	// The token issued by the first rotation is revoked with the family.
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": rotated.RefreshToken}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
}

func TestAdminGrants(t *testing.T) {
	srv, store := newTestServer()
	adminID := signupVerified(t, srv, store, "admin@example.com", "adminpass1")
	adminRole := "ADMIN"
	if _, err := store.UpdateUserAdmin(context.Background(), adminID, &adminRole, nil, nil); err != nil {
		t.Fatalf("promote admin: %v", err)
	}
	userID := signupVerified(t, srv, store, "fran@example.com", "secret123")
	adminAccess, _ := signin(t, srv, "admin@example.com", "adminpass1")
	userAccess, _ := signin(t, srv, "fran@example.com", "secret123")

	// Non-admin cannot list users or set grants.
	rec := doReq(t, srv, "GET", "/api/v1/identity/admin/users", nil, authHeader(userAccess))
	mustStatus(t, rec, http.StatusForbidden)
	rec = doReq(t, srv, "PUT", "/api/v1/identity/admin/users/"+userID+"/permissions",
		map[string]any{"permissions": []any{map[string]any{"permission": "MANAGE_USERS"}}}, authHeader(userAccess))
	mustStatus(t, rec, http.StatusForbidden)

	// Admin grants MANAGE_USERS; the user can then list users.
	rec = doReq(t, srv, "PUT", "/api/v1/identity/admin/users/"+userID+"/permissions",
		map[string]any{"permissions": []any{map[string]any{"permission": "MANAGE_USERS"}}}, authHeader(adminAccess))
	env := mustStatus(t, rec, http.StatusOK)
	var perms []*StaffPermission
	if err := json.Unmarshal(env.Data, &perms); err != nil {
		t.Fatalf("decode perms: %v", err)
	}
	if len(perms) != 1 || perms[0].Permission != "MANAGE_USERS" {
		t.Fatalf("perms = %+v, want one MANAGE_USERS", perms)
	}
	rec = doReq(t, srv, "GET", "/api/v1/identity/admin/users", nil, authHeader(userAccess))
	mustStatus(t, rec, http.StatusOK)

	// Admin revokes by replacing with an empty set.
	rec = doReq(t, srv, "PUT", "/api/v1/identity/admin/users/"+userID+"/permissions",
		map[string]any{"permissions": []any{}}, authHeader(adminAccess))
	env = mustStatus(t, rec, http.StatusOK)
	if err := json.Unmarshal(env.Data, &perms); err != nil {
		t.Fatalf("decode perms: %v", err)
	}
	if len(perms) != 0 {
		t.Fatalf("perms = %+v, want empty after revoke", perms)
	}
	rec = doReq(t, srv, "GET", "/api/v1/identity/admin/users", nil, authHeader(userAccess))
	mustStatus(t, rec, http.StatusForbidden)

	// Admin cannot demote themself.
	rec = doReq(t, srv, "PATCH", "/api/v1/identity/admin/users/"+adminID,
		map[string]any{"role": "USER"}, authHeader(adminAccess))
	mustStatus(t, rec, http.StatusForbidden)

	// Unknown permission is a 400.
	rec = doReq(t, srv, "PUT", "/api/v1/identity/admin/users/"+userID+"/permissions",
		map[string]any{"permissions": []any{map[string]any{"permission": "MANAGE_EVERYTHING"}}}, authHeader(adminAccess))
	mustStatus(t, rec, http.StatusBadRequest)
}

func TestGoogleNotConfigured(t *testing.T) {
	srv, _ := newTestServer()
	rec := doReq(t, srv, "GET", "/api/v1/identity/auth/google", nil, nil)
	env := mustStatus(t, rec, http.StatusNotImplemented)
	if env.Error.Code != "NOT_IMPLEMENTED" {
		t.Fatalf("code = %q, want NOT_IMPLEMENTED", env.Error.Code)
	}
	// Callback without a state cookie is rejected before config matters.
	rec = doReq(t, srv, "GET", "/api/v1/identity/auth/google/callback?code=x&state=y", nil, nil)
	mustStatus(t, rec, http.StatusBadRequest)
}

// fakeGoogleClient stubs the Google OAuth2 code flow for callback tests.
type fakeGoogleClient struct {
	profile *GoogleUser
	err     error
}

func (f *fakeGoogleClient) AuthURL(state string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + state
}

func (f *fakeGoogleClient) ExchangeCode(ctx context.Context, code string) (*GoogleUser, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.profile, nil
}

func TestGoogleCallbackRedirectsToFrontend(t *testing.T) {
	srv, store := newTestServer()
	srv.Google = &fakeGoogleClient{profile: &GoogleUser{
		Sub: "google-123", Email: "guser@example.com", Name: "G User",
	}}
	rec := doReq(t, srv, "GET", "/api/v1/identity/auth/google/callback?code=code123&state=state123", nil,
		map[string]string{"Cookie": "oauth_state=state123"})
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusFound, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "http://localhost:3000/dashboard" {
		t.Fatalf("Location = %q, want %q", loc, "http://localhost:3000/dashboard")
	}
	var gotAccess, gotRefresh bool
	for _, c := range rec.Result().Cookies() {
		if c.Name == AccessCookieName && c.Value != "" {
			gotAccess = true
		}
		if c.Name == RefreshCookieName && c.Value != "" {
			gotRefresh = true
		}
	}
	if !gotAccess || !gotRefresh {
		t.Fatalf("token cookies set: access=%v refresh=%v", gotAccess, gotRefresh)
	}
	// The brand-new Google user exists, is verified (Google proves the
	// email) and has the Google account linked.
	user, err := store.GetUserByIdentifier(context.Background(), "guser@example.com")
	if err != nil {
		t.Fatalf("GetUserByIdentifier: %v", err)
	}
	if user.EmailVerifiedAt == nil {
		t.Fatal("google user is not verified")
	}
	if _, err := store.GetUserByOAuthAccount(context.Background(), "google", "google-123"); err != nil {
		t.Fatalf("GetUserByOAuthAccount: %v", err)
	}
}

func TestForgotAndResetPassword(t *testing.T) {
	srv, store := newTestServer()
	signupVerified(t, srv, store, "gina@example.com", "secret123")

	// Forgot-password never reveals existence.
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/forgot-password", map[string]any{"email": "ghost@example.com"}, nil)
	mustStatus(t, rec, http.StatusOK)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/forgot-password", map[string]any{"email": "gina@example.com"}, nil)
	mustStatus(t, rec, http.StatusOK)

	// Reset with the issued token, then old password fails, new works.
	user, err := store.GetUserByIdentifier(context.Background(), "gina@example.com")
	if err != nil {
		t.Fatalf("lookup user: %v", err)
	}
	token := store.lastToken("reset:"+user.ID, "password_reset")
	if token == "" {
		t.Fatal("no reset token issued")
	}
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/reset-password", map[string]any{
		"token": token, "password": "newpass456",
	}, nil)
	mustStatus(t, rec, http.StatusOK)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/signin", map[string]any{
		"identifier": "gina@example.com", "password": "secret123",
	}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
	_, _ = signin(t, srv, "gina@example.com", "newpass456")

	// The reset token is single-use.
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/reset-password", map[string]any{
		"token": token, "password": "another789",
	}, nil)
	mustStatus(t, rec, http.StatusBadRequest)
}

func TestChangePasswordRevokesSessions(t *testing.T) {
	srv, store := newTestServer()
	signupVerified(t, srv, store, "henry@example.com", "secret123")
	access, refresh := signin(t, srv, "henry@example.com", "secret123")

	// Wrong current password is 401.
	rec := doReq(t, srv, "POST", "/api/v1/identity/me/change-password", map[string]any{
		"current_password": "wrongpass1", "new_password": "newpass456",
	}, authHeader(access))
	mustStatus(t, rec, http.StatusUnauthorized)

	// Correct change works and revokes the old refresh token.
	rec = doReq(t, srv, "POST", "/api/v1/identity/me/change-password", map[string]any{
		"current_password": "secret123", "new_password": "newpass456",
	}, authHeader(access))
	mustStatus(t, rec, http.StatusOK)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": refresh}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
	_, _ = signin(t, srv, "henry@example.com", "newpass456")
}

func TestSignupValidation(t *testing.T) {
	srv, store := newTestServer()
	cases := []struct {
		name string
		body map[string]any
	}{
		{"bad email", map[string]any{"email": "not-an-email", "password": "secret123"}},
		{"short password", map[string]any{"email": "a@example.com", "password": "s1"}},
		{"password without digit", map[string]any{"email": "a@example.com", "password": "password"}},
		{"password without letter", map[string]any{"email": "a@example.com", "password": "12345678"}},
		{"bad username", map[string]any{"email": "a@example.com", "username": "a b", "password": "secret123"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signup", tc.body, nil)
			mustStatus(t, rec, http.StatusBadRequest)
		})
	}

	// Duplicate email (case-insensitive) and username are 409.
	signupVerified(t, srv, store, "iris@example.com", "secret123")
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": "IRIS@example.com", "password": "secret123",
	}, nil)
	mustStatus(t, rec, http.StatusConflict)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": "iris2@example.com", "username": "irisuser", "password": "secret123",
	}, nil)
	mustStatus(t, rec, http.StatusCreated)
	rec = doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": "iris3@example.com", "username": "IRISUSER", "password": "secret123",
	}, nil)
	mustStatus(t, rec, http.StatusConflict)
}
