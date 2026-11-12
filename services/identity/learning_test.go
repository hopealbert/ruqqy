// Tests for the learning enrolment lookup behind the enrolled[]
// claim (Phase 4). Handler tests use the in-memory fake store and a
// scripted fake learning client; the HTTP client itself is tested
// against httptest servers. No database is needed.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// fakeLearning is a scripted EnrolmentsClient: it returns slugs for
// any user, or err when set, and counts calls.
type fakeLearning struct {
	slugs []string
	err   error
	calls int
}

func (f *fakeLearning) ListEnrolledSlugs(ctx context.Context, userID string) ([]string, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.slugs, nil
}

// enrolledOf decodes the enrolled[] claim of an access token.
func enrolledOf(t *testing.T, access string) []string {
	t.Helper()
	verified, err := auth.VerifyHS256(access, "test-secret")
	if err != nil {
		t.Fatalf("verify access token: %v", err)
	}
	return verified.Enrolled
}

// TestSigninLoadsEnrolledClaim covers signin issuing a token whose
// enrolled[] contains the programme slug learning returns.
func TestSigninLoadsEnrolledClaim(t *testing.T) {
	srv, store := newTestServer()
	srv.Learning = &fakeLearning{slugs: []string{"go-backend-development"}}
	_ = signupVerified(t, srv, store, "alice@example.com", "secret123")
	access, _ := signin(t, srv, "alice@example.com", "secret123")
	enrolled := enrolledOf(t, access)
	if len(enrolled) != 1 || enrolled[0] != "go-backend-development" {
		t.Fatalf("enrolled = %v, want [go-backend-development]", enrolled)
	}
}

// TestSigninSucceedsWhenLearningFails covers the degrade path:
// learning errors, signin still succeeds with enrolled=[].
func TestSigninSucceedsWhenLearningFails(t *testing.T) {
	srv, store := newTestServer()
	srv.Learning = &fakeLearning{err: errors.New("learning down")}
	_ = signupVerified(t, srv, store, "bob@example.com", "secret123")
	access, _ := signin(t, srv, "bob@example.com", "secret123")
	enrolled := enrolledOf(t, access)
	if len(enrolled) != 0 {
		t.Fatalf("enrolled = %v, want []", enrolled)
	}
}

// TestRefreshReloadsEnrolledClaim covers the frontend contract: a
// refresh after enrolment picks the new slug up into enrolled[].
func TestRefreshReloadsEnrolledClaim(t *testing.T) {
	srv, store := newTestServer()
	fake := &fakeLearning{slugs: []string{}}
	srv.Learning = fake
	_ = signupVerified(t, srv, store, "carol@example.com", "secret123")
	_, refresh := signin(t, srv, "carol@example.com", "secret123")

	// The user enrols (out of band); the next refresh must see it.
	fake.slugs = []string{"go-backend-development"}
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/refresh", map[string]any{"refresh_token": refresh}, nil)
	env := mustStatus(t, rec, http.StatusOK)
	var tokens authTokens
	if err := json.Unmarshal(env.Data, &tokens); err != nil {
		t.Fatalf("decode tokens: %v", err)
	}
	enrolled := enrolledOf(t, tokens.AccessToken)
	if len(enrolled) != 1 || enrolled[0] != "go-backend-development" {
		t.Fatalf("refreshed enrolled = %v, want [go-backend-development]", enrolled)
	}
}

// TestSignupDoesNotCallLearning covers the signup skip: signup issues
// no tokens and must not call learning at all.
func TestSignupDoesNotCallLearning(t *testing.T) {
	srv, _ := newTestServer()
	fake := &fakeLearning{slugs: []string{"go-backend-development"}}
	srv.Learning = fake
	rec := doReq(t, srv, "POST", "/api/v1/identity/auth/signup", map[string]any{
		"email": "dave@example.com", "password": "secret123",
	}, nil)
	mustStatus(t, rec, http.StatusCreated)
	if fake.calls != 0 {
		t.Fatalf("signup called learning %d times, want 0", fake.calls)
	}
}

// TestMeReturnsEnrolledFromClaim covers /me returning the token's
// enrolled[] claim (no second lookup).
func TestMeReturnsEnrolledFromClaim(t *testing.T) {
	srv, store := newTestServer()
	srv.Learning = &fakeLearning{slugs: []string{"go-backend-development"}}
	_ = signupVerified(t, srv, store, "erin@example.com", "secret123")
	access, _ := signin(t, srv, "erin@example.com", "secret123")
	rec := doReq(t, srv, "GET", "/api/v1/identity/me", nil, authHeader(access))
	env := mustStatus(t, rec, http.StatusOK)
	var me meResponse
	if err := json.Unmarshal(env.Data, &me); err != nil {
		t.Fatalf("decode /me: %v", err)
	}
	if len(me.EnrolledProgrammeSlugs) != 1 || me.EnrolledProgrammeSlugs[0] != "go-backend-development" {
		t.Fatalf("enrolled_programme_slugs = %v, want [go-backend-development]", me.EnrolledProgrammeSlugs)
	}
}

// TestLearningHTTPClient covers the real HTTP client against httptest
// servers: slugs on 200, an error on non-200, on a bad payload and
// when learning is unreachable; and the Authorization header.
func TestLearningHTTPClient(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer internal-token" {
			t.Errorf("Authorization = %q, want Bearer internal-token", r.Header.Get("Authorization"))
		}
		if r.URL.Query().Get("user_id") != "user-1" {
			t.Errorf("user_id = %q, want user-1", r.URL.Query().Get("user_id"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"programme_id":"11111111-1111-1111-1111-111111111111","programme_slug":"go-backend-development"}]}`))
	}))
	defer okSrv.Close()
	client := NewLearningClient(okSrv.URL, "internal-token")
	slugs, err := client.ListEnrolledSlugs(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListEnrolledSlugs: %v", err)
	}
	if len(slugs) != 1 || slugs[0] != "go-backend-development" {
		t.Fatalf("slugs = %v, want [go-backend-development]", slugs)
	}

	// Non-200 is an error.
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":"INTERNAL","message":"boom"}}`))
	}))
	defer errSrv.Close()
	if _, err := NewLearningClient(errSrv.URL, "internal-token").ListEnrolledSlugs(context.Background(), "user-1"); err == nil {
		t.Fatal("non-200 must be an error")
	}

	// Bad payload is an error.
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer badSrv.Close()
	if _, err := NewLearningClient(badSrv.URL, "internal-token").ListEnrolledSlugs(context.Background(), "user-1"); err == nil {
		t.Fatal("bad payload must be an error")
	}

	// Unreachable learning is an error (the caller degrades to []).
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := closed.URL
	closed.Close()
	if _, err := NewLearningClient(closedURL, "internal-token").ListEnrolledSlugs(context.Background(), "user-1"); err == nil {
		t.Fatal("unreachable learning must be an error")
	}

	// No internal token configured is an error (the caller degrades).
	if _, err := NewLearningClient(okSrv.URL, "").ListEnrolledSlugs(context.Background(), "user-1"); err == nil {
		t.Fatal("empty internal token must be an error")
	}
}
