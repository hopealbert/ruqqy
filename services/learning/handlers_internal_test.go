// Handler tests for the internal enrolment endpoints (Phase 4).
// They run against the in-memory fake store/catalogue and the real
// HTTP stack (Server.Handler), so no database is needed.
package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

const internalTestToken = "internal-test-token"

func newInternalTestServer() (*Server, *fakeStore, *fakeCatalogue) {
	srv, store, cat := newTestServer()
	srv.Cfg.InternalServiceToken = internalTestToken
	return srv, store, cat
}

func internalHeaders() map[string]string {
	return map[string]string{"Authorization": "Bearer " + internalTestToken}
}

// TestInternalEnrolmentsAuth covers the shared-bearer auth on
// /internal/*: missing token, wrong token and a user JWT are all 401.
// A request with no token configured server-side is 401 too.
func TestInternalEnrolmentsAuth(t *testing.T) {
	srv, _, _ := newInternalTestServer()
	userID := uuid.New()

	// Missing token.
	rec := doReq(t, srv, "GET", "/api/v1/learning/internal/enrolments?user_id="+userID.String(), nil, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
	rec = doReq(t, srv, "POST", "/api/v1/learning/internal/enrolments",
		map[string]any{"user_id": userID.String(), "programme_id": uuid.New().String()}, nil)
	mustStatus(t, rec, http.StatusUnauthorized)

	// Wrong token.
	wrong := map[string]string{"Authorization": "Bearer wrong-token"}
	rec = doReq(t, srv, "GET", "/api/v1/learning/internal/enrolments?user_id="+userID.String(), nil, wrong)
	mustStatus(t, rec, http.StatusUnauthorized)

	// A user JWT is not an internal token.
	rec = doReq(t, srv, "GET", "/api/v1/learning/internal/enrolments?user_id="+userID.String(), nil,
		map[string]string{"Authorization": "Bearer test"})
	mustStatus(t, rec, http.StatusUnauthorized)

	// No token configured at all: even the "right" token is rejected.
	unconfigured, _, _ := newTestServer()
	rec = doReq(t, unconfigured, "GET", "/api/v1/learning/internal/enrolments?user_id="+userID.String(), nil, internalHeaders())
	mustStatus(t, rec, http.StatusUnauthorized)
}

// TestInternalListEnrolments covers GET /internal/enrolments:
// 200 with the user's enrolments and their programme slugs, [] for a
// user with none, 400 for a malformed user_id, and omission (not
// failure) of an enrolment whose programme the catalogue cannot
// resolve.
func TestInternalListEnrolments(t *testing.T) {
	srv, store, cat := newInternalTestServer()
	userID := uuid.New()
	progID := uuid.New()
	prog := &ProgrammeRef{ID: progID, Slug: "go-backend-development", Title: "Go Backend Development"}
	cat.addProgramme(prog, nil)
	if _, err := store.CreateEnrolment(t.Context(), userID, progID, nil, nil); err != nil {
		t.Fatalf("seed enrolment: %v", err)
	}
	// An enrolment in a programme the catalogue does not know.
	unknownProgID := uuid.New()
	if _, err := store.CreateEnrolment(t.Context(), userID, unknownProgID, nil, nil); err != nil {
		t.Fatalf("seed unknown-programme enrolment: %v", err)
	}

	rec := doReq(t, srv, "GET", "/api/v1/learning/internal/enrolments?user_id="+userID.String(), nil, internalHeaders())
	env := mustStatus(t, rec, http.StatusOK)
	var got []internalEnrolment
	if err := json.Unmarshal(env.Data, &got); err != nil {
		t.Fatalf("decode enrolments: %v", err)
	}
	// Only the resolvable enrolment is returned; the unresolvable one
	// is omitted, not an error.
	if len(got) != 1 {
		t.Fatalf("got %d enrolments, want 1: %+v", len(got), got)
	}
	if got[0].ProgrammeID != progID || got[0].ProgrammeSlug != "go-backend-development" {
		t.Fatalf("unexpected enrolment: %+v", got[0])
	}

	// A user with no enrolments gets [] (never null).
	rec = doReq(t, srv, "GET", "/api/v1/learning/internal/enrolments?user_id="+uuid.New().String(), nil, internalHeaders())
	env = mustStatus(t, rec, http.StatusOK)
	if string(env.Data) != "[]" {
		t.Fatalf("empty enrolments = %s, want []", string(env.Data))
	}

	// Missing / malformed user_id is 400.
	rec = doReq(t, srv, "GET", "/api/v1/learning/internal/enrolments", nil, internalHeaders())
	mustStatus(t, rec, http.StatusBadRequest)
	rec = doReq(t, srv, "GET", "/api/v1/learning/internal/enrolments?user_id=not-a-uuid", nil, internalHeaders())
	mustStatus(t, rec, http.StatusBadRequest)
}

// TestInternalCreateEnrolmentIdempotent covers POST
// /internal/enrolments: 201 for a fresh enrolment, 200 with the SAME
// id (and no second row) for a duplicate, and 400 for bad ids. This
// is the deliberate divergence from the admin endpoint's 409.
func TestInternalCreateEnrolmentIdempotent(t *testing.T) {
	srv, store, _ := newInternalTestServer()
	userID := uuid.New()
	progID := uuid.New()
	orderID := uuid.New()
	body := map[string]any{
		"user_id":      userID.String(),
		"programme_id": progID.String(),
		"order_id":     orderID.String(),
	}

	rec := doReq(t, srv, "POST", "/api/v1/learning/internal/enrolments", body, internalHeaders())
	env := mustStatus(t, rec, http.StatusCreated)
	var first Enrolment
	if err := json.Unmarshal(env.Data, &first); err != nil {
		t.Fatalf("decode enrolment: %v", err)
	}
	if first.UserID != userID || first.ProgrammeID != progID || first.OrderID == nil || *first.OrderID != orderID {
		t.Fatalf("unexpected enrolment: %+v", first)
	}
	if first.GrantedBy != nil {
		t.Fatalf("internal enrolment must not record a granting admin: %+v", first)
	}

	// Duplicate (same body, as a commerce retry would send): 200,
	// same id, no second row.
	rec = doReq(t, srv, "POST", "/api/v1/learning/internal/enrolments", body, internalHeaders())
	env = mustStatus(t, rec, http.StatusOK)
	var second Enrolment
	if err := json.Unmarshal(env.Data, &second); err != nil {
		t.Fatalf("decode duplicate enrolment: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("duplicate enrolment id = %s, want %s", second.ID, first.ID)
	}
	list, err := store.ListEnrolmentsByUser(t.Context(), userID)
	if err != nil {
		t.Fatalf("list enrolments: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("got %d enrolment rows, want 1", len(list))
	}

	// Duplicate without order_id is the same row too.
	rec = doReq(t, srv, "POST", "/api/v1/learning/internal/enrolments",
		map[string]any{"user_id": userID.String(), "programme_id": progID.String()}, internalHeaders())
	env = mustStatus(t, rec, http.StatusOK)
	var third Enrolment
	if err := json.Unmarshal(env.Data, &third); err != nil {
		t.Fatalf("decode third enrolment: %v", err)
	}
	if third.ID != first.ID {
		t.Fatalf("duplicate enrolment id = %s, want %s", third.ID, first.ID)
	}

	// Bad ids are 400.
	rec = doReq(t, srv, "POST", "/api/v1/learning/internal/enrolments",
		map[string]any{"user_id": "not-a-uuid", "programme_id": progID.String()}, internalHeaders())
	mustStatus(t, rec, http.StatusBadRequest)
	rec = doReq(t, srv, "POST", "/api/v1/learning/internal/enrolments",
		map[string]any{"user_id": userID.String(), "programme_id": progID.String(), "order_id": "not-a-uuid"}, internalHeaders())
	mustStatus(t, rec, http.StatusBadRequest)
}
