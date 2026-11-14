// Handler tests for the platform service (Phase 5).
//
// Handlers run against an in-memory fake Store and the real HTTP
// stack (Server.Handler), so no database is needed. Meta CAPI and
// Resend are stubbed with local httptest servers standing in for
// graph.facebook.com and api.resend.com — no real credentials are
// used or invented. Store behaviour itself is covered by
// pgstore_test.go against local Postgres.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/auth"
)

const (
	platformTestSecret   = "test-secret"
	platformInternalTest = "internal-test-token"
)

// --- Fake store -------------------------------------------------------
// Implements Store with the same observable rules as pgStore:
// settings upsert, event ingest deduped by event_id, activity newest
// first with cursor pagination, the at-risk heuristic over its rows.

type fakeStore struct {
	mu       sync.Mutex
	seq      int
	settings map[string]*Setting
	events   []*ActivityEvent
	contacts []*ContactSubmission
	audit    []*AuditLogEntry
}

func newFakeStore() *fakeStore {
	return &fakeStore{settings: map[string]*Setting{}}
}

func (f *fakeStore) nextTime() time.Time {
	f.seq++
	return time.Now().Add(time.Duration(f.seq) * time.Second)
}

func (f *fakeStore) Ping(ctx context.Context) error { return nil }

func (f *fakeStore) ListSettings(ctx context.Context) ([]*Setting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*Setting{}
	for _, s := range f.settings {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (f *fakeStore) GetSetting(ctx context.Context, key string) (string, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.settings[key]
	if !ok {
		return "", false, nil
	}
	return s.Value, true, nil
}

func (f *fakeStore) UpsertSettings(ctx context.Context, settings []SettingInput) ([]*Setting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, in := range settings {
		f.settings[in.Key] = &Setting{Key: in.Key, Value: in.Value, UpdatedAt: time.Now()}
	}
	out := []*Setting{}
	for _, s := range f.settings {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (f *fakeStore) IngestEvent(ctx context.Context, eventID uuid.UUID, userID *uuid.UUID, eventType string, metadata map[string]any) (*ActivityEvent, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, e := range f.events {
		if e.EventID != nil && *e.EventID == eventID {
			return e, true, nil
		}
	}
	ev := &ActivityEvent{ID: uuid.New(), EventID: &eventID, UserID: userID, Type: eventType, Metadata: metadata, CreatedAt: f.nextTime()}
	f.events = append(f.events, ev)
	return ev, false, nil
}

func (f *fakeStore) UpdateActivityMetadata(ctx context.Context, id uuid.UUID, patch map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, e := range f.events {
		if e.ID == id {
			if e.Metadata == nil {
				e.Metadata = map[string]any{}
			}
			for k, v := range patch {
				e.Metadata[k] = v
			}
			return nil
		}
	}
	return ErrNotFound
}

// addEvent seeds an activity row directly with a chosen created_at
// (for overview/at-risk tests). It bypasses the HTTP ingest path.
func (f *fakeStore) addEvent(eventID uuid.UUID, userID *uuid.UUID, eventType string, createdAt time.Time) *ActivityEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev := &ActivityEvent{ID: uuid.New(), EventID: &eventID, UserID: userID, Type: eventType, Metadata: map[string]any{}, CreatedAt: createdAt}
	f.events = append(f.events, ev)
	return ev
}

func (f *fakeStore) ListActivity(ctx context.Context, flt ActivityFilter) ([]*ActivityEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rows := []*ActivityEvent{}
	for _, e := range f.events {
		if flt.Type != "" && e.Type != flt.Type {
			continue
		}
		if flt.UserID != nil && (e.UserID == nil || *e.UserID != *flt.UserID) {
			continue
		}
		rows = append(rows, e)
	}
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].CreatedAt.Equal(rows[j].CreatedAt) {
			return rows[i].CreatedAt.After(rows[j].CreatedAt)
		}
		return rows[i].ID.String() > rows[j].ID.String()
	})
	if flt.Cursor != "" {
		if t, id, err := DecodeCursor(flt.Cursor); err == nil {
			kept := rows[:0]
			for _, e := range rows {
				if e.CreatedAt.Before(t) || (e.CreatedAt.Equal(t) && e.ID.String() < id) {
					kept = append(kept, e)
				}
			}
			rows = kept
		}
	}
	limit := clampLimit(flt.Limit)
	if len(rows) > limit+1 {
		rows = rows[:limit+1]
	}
	return rows, nil
}

func (f *fakeStore) CountActivityByType(ctx context.Context) (map[string]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]int{}
	for _, e := range f.events {
		out[e.Type]++
	}
	return out, nil
}

func (f *fakeStore) CountActivityTotal(ctx context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events), nil
}

func (f *fakeStore) CountWaitlistSignups(ctx context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, e := range f.events {
		if e.Type == "waitlist.signed_up" || e.Type == "waitlist_signup" {
			n++
		}
	}
	return n, nil
}

func (f *fakeStore) CountContactSubmissions(ctx context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.contacts), nil
}

func (f *fakeStore) RecentActivity(ctx context.Context, limit int) ([]*ActivityEvent, error) {
	rows, err := f.ListActivity(ctx, ActivityFilter{Limit: limit})
	if err != nil {
		return nil, err
	}
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (f *fakeStore) AtRiskStudents(ctx context.Context, since time.Time) ([]*AtRiskStudent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	byUser := map[uuid.UUID]*AtRiskStudent{}
	for _, e := range f.events {
		if e.UserID == nil {
			continue
		}
		switch e.Type {
		case "order.completed", "CHECKOUT_COMPLETED":
			st, ok := byUser[*e.UserID]
			if !ok {
				st = &AtRiskStudent{UserID: *e.UserID}
				byUser[*e.UserID] = st
			}
			if e.CreatedAt.After(st.LastOrderCompletedAt) {
				st.LastOrderCompletedAt = e.CreatedAt
			}
		}
	}
	for _, e := range f.events {
		if e.UserID == nil {
			continue
		}
		if e.Type != "lesson.completed" && e.Type != "SESSION_COMPLETED" {
			continue
		}
		if st, ok := byUser[*e.UserID]; ok {
			t := e.CreatedAt
			if st.LastLessonCompletedAt == nil || t.After(*st.LastLessonCompletedAt) {
				st.LastLessonCompletedAt = &t
			}
		}
	}
	out := []*AtRiskStudent{}
	for _, st := range byUser {
		if st.LastLessonCompletedAt != nil && !st.LastLessonCompletedAt.Before(since) {
			continue
		}
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastOrderCompletedAt.After(out[j].LastOrderCompletedAt) })
	return out, nil
}

func (f *fakeStore) CreateContactSubmission(ctx context.Context, name, email, message string) (*ContactSubmission, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sub := &ContactSubmission{ID: uuid.New(), Name: name, Email: email, Message: message, CreatedAt: f.nextTime()}
	f.contacts = append(f.contacts, sub)
	return sub, nil
}

func (f *fakeStore) InsertAuditLog(ctx context.Context, actorID uuid.UUID, action, targetType string, targetID *uuid.UUID, details map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.audit = append(f.audit, &AuditLogEntry{ID: uuid.New(), ActorID: actorID, Action: action, TargetType: &targetType, TargetID: targetID, Details: details, CreatedAt: time.Now()})
	return nil
}

// --- Test server ------------------------------------------------------

func newTestServer(store Store) *Server {
	return &Server{
		Store: store,
		Cfg: Config{
			JWTSecret:            platformTestSecret,
			InternalServiceToken: platformInternalTest,
		},
		Log: slog.Default(),
	}
}

func signToken(t *testing.T, claims auth.Claims) string {
	t.Helper()
	claims.Exp = time.Now().Add(time.Hour).Unix()
	token, err := auth.SignHS256(claims, platformTestSecret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func adminToken(t *testing.T) string {
	return signToken(t, auth.Claims{Sub: uuid.New().String(), Role: "ADMIN", Staff: true})
}

func userToken(t *testing.T) string {
	return signToken(t, auth.Claims{Sub: uuid.New().String(), Role: "USER"})
}

func grantToken(t *testing.T, permission string) string {
	return signToken(t, auth.Claims{Sub: uuid.New().String(), Role: "USER", Staff: true, Grants: []auth.Grant{{Permission: permission}}})
}

func internalHeaders() map[string]string {
	return map[string]string{"Authorization": "Bearer " + platformInternalTest}
}

func authHeaders(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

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
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func decodeData(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v (body %s)", err, rec.Body.String())
	}
	if err := json.Unmarshal(env.Data, dst); err != nil {
		t.Fatalf("decode data: %v (body %s)", err, rec.Body.String())
	}
}

func decodeList(t *testing.T, rec *httptest.ResponseRecorder) (json.RawMessage, *string) {
	t.Helper()
	var env struct {
		Data       json.RawMessage `json:"data"`
		NextCursor *string         `json:"next_cursor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode list envelope: %v (body %s)", err, rec.Body.String())
	}
	return env.Data, env.NextCursor
}

// --- Event ingestion --------------------------------------------------

func ingestBody(eventID, eventType string, consent bool) map[string]any {
	return map[string]any{
		"event_id":     eventID,
		"type":         eventType,
		"aggregate":    "order",
		"aggregate_id": uuid.New().String(),
		"user_id":      uuid.New().String(),
		"payload":      map[string]any{"total": 0, "currency": "USD", "programme_slug": "go-backend-development"},
		"occurred_at":  time.Now().UTC().Format(time.RFC3339),
		"consent":      consent,
	}
}

func TestIngestUnknownType400(t *testing.T) {
	srv := newTestServer(newFakeStore())
	rec := doReq(t, srv, "POST", "/api/v1/platform/events", ingestBody(uuid.New().String(), "not.a.real.event", true), internalHeaders())
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown type: status %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
}

func TestIngestAuth(t *testing.T) {
	srv := newTestServer(newFakeStore())
	body := ingestBody(uuid.New().String(), "order.completed", true)
	// No token.
	if rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: status %d, want 401", rec.Code)
	}
	// Wrong token.
	if rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, map[string]string{"Authorization": "Bearer wrong"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token: status %d, want 401", rec.Code)
	}
	// A user JWT is not an internal token.
	if rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, authHeaders(userToken(t))); rec.Code != http.StatusUnauthorized {
		t.Fatalf("user JWT: status %d, want 401", rec.Code)
	}
	// Unconfigured internal token accepts nothing.
	unconfigured := newTestServer(newFakeStore())
	unconfigured.Cfg.InternalServiceToken = ""
	if rec := doReq(t, unconfigured, "POST", "/api/v1/platform/events", body, internalHeaders()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unconfigured token: status %d, want 401", rec.Code)
	}
}

// stubMeta records the requests a fake Graph API receives.
type stubMeta struct {
	t      *testing.T
	mu     sync.Mutex
	hits   int
	bodies []map[string]any
	urls   []string
	// failContains, when set, makes requests whose URL contains it
	// answer 500 (for partial-failure tests).
	failContains string
}

func (m *stubMeta) handler(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hits++
	m.urls = append(m.urls, r.URL.String())
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	m.bodies = append(m.bodies, body)
	if m.failContains != "" && strings.Contains(r.URL.String(), m.failContains) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": "boom"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"id": "123"}`))
}

func TestIngestDedupeAndCAPI(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	meta := &stubMeta{t: t}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	srv.Cfg.MetaPixelID = "666666666666666"
	srv.Cfg.MetaCAPIToken = "tok123"
	srv.Cfg.MetaTestEventCode = "TEST-1"
	// The test code is only sent in non-production (see
	// Config.isProduction) — the test server must be non-production
	// for this assertion to hold.
	srv.Cfg.Environment = "development"

	eventID := uuid.New().String()
	body := ingestBody(eventID, "order.completed", true)
	body["payload"] = map[string]any{"total": 0, "currency": "USD", "programme_slug": "go-backend-development", "email": "Learner@Example.com"}

	rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("first ingest: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	var first EventIngestResponse
	decodeData(t, rec, &first)
	if first.Deduped || !first.Accepted || first.EventID != eventID {
		t.Fatalf("first ingest response = %+v, want accepted=true deduped=false", first)
	}

	// Same event_id again: 200, deduped, no second row, no second send.
	rec = doReq(t, srv, "POST", "/api/v1/platform/events", body, internalHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("duplicate ingest: status %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var second EventIngestResponse
	decodeData(t, rec, &second)
	if !second.Deduped || !second.Accepted {
		t.Fatalf("duplicate ingest response = %+v, want accepted=true deduped=true", second)
	}
	if n, _ := store.CountActivityTotal(context.Background()); n != 1 {
		t.Fatalf("activity rows = %d, want 1 after a duplicate ingest", n)
	}
	meta.mu.Lock()
	defer meta.mu.Unlock()
	if meta.hits != 1 {
		t.Fatalf("meta hits = %d, want exactly 1 (no second send on dedupe)", meta.hits)
	}
	if len(meta.urls) != 1 || !strings.Contains(meta.urls[0], "/v19.0/666666666666666/events") {
		t.Fatalf("meta url = %v, want /v19.0/666666666666666/events", meta.urls)
	}
	if !strings.Contains(meta.urls[0], "access_token=tok123") {
		t.Fatalf("meta url = %v, want the access token as a query param", meta.urls)
	}
	// Payload shape: the buildCapiPayload port.
	data, ok := meta.bodies[0]["data"].([]any)
	if !ok || len(data) != 1 {
		t.Fatalf("meta body data = %v, want one event", meta.bodies[0]["data"])
	}
	ev, _ := data[0].(map[string]any)
	if ev["event_name"] != "Purchase" {
		t.Fatalf("event_name = %v, want Purchase", ev["event_name"])
	}
	if ev["event_id"] != eventID {
		t.Fatalf("event_id = %v, want the envelope event_id", ev["event_id"])
	}
	if ev["action_source"] != "website" {
		t.Fatalf("action_source = %v, want website", ev["action_source"])
	}
	userData, _ := ev["user_data"].(map[string]any)
	em, _ := userData["em"].([]any)
	if len(em) != 1 {
		t.Fatalf("user_data.em = %v, want one hashed email", userData["em"])
	}
	wantHash := sha256.Sum256([]byte("learner@example.com"))
	if em[0] != hex.EncodeToString(wantHash[:]) {
		t.Fatalf("em = %v, want SHA-256 of the trimmed lowercased email", em[0])
	}
	custom, _ := ev["custom_data"].(map[string]any)
	if custom["value"] != float64(0) || custom["currency"] != "USD" || custom["content_name"] != "go-backend-development" {
		t.Fatalf("custom_data = %v, want value/currency/content_name", custom)
	}
	if meta.bodies[0]["test_event_code"] != "TEST-1" {
		t.Fatalf("test_event_code = %v, want TEST-1", meta.bodies[0]["test_event_code"])
	}
	// The outcome is recorded on the activity row's metadata.
	rows, _ := store.ListActivity(context.Background(), ActivityFilter{})
	capi := capiOutcome(t, rows[0])
	if capi["status"] != "sent" {
		t.Fatalf("metadata capi = %v, want status sent", rows[0].Metadata["capi"])
	}
}

func TestIngestConsentFalseNotForwarded(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	meta := &stubMeta{t: t}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	srv.Cfg.MetaPixelID = "666666666666666"
	srv.Cfg.MetaCAPIToken = "tok123"

	rec := doReq(t, srv, "POST", "/api/v1/platform/events", ingestBody(uuid.New().String(), "order.completed", false), internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("consent=false ingest: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	meta.mu.Lock()
	hits := meta.hits
	meta.mu.Unlock()
	if hits != 0 {
		t.Fatalf("meta hits = %d, want 0 when consent is false", hits)
	}
	rows, _ := store.ListActivity(context.Background(), ActivityFilter{})
	capi := capiOutcome(t, rows[0])
	if capi["status"] != "skipped_no_consent" || capi["detail"] != "skipped: no consent" {
		t.Fatalf("metadata capi = %v, want skipped_no_consent / 'skipped: no consent'", rows[0].Metadata["capi"])
	}
}

func TestIngestCAPIUnconfigured(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store) // no pixel/token anywhere
	rec := doReq(t, srv, "POST", "/api/v1/platform/events", ingestBody(uuid.New().String(), "user.verified", true), internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("unconfigured ingest: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	var resp EventIngestResponse
	decodeData(t, rec, &resp)
	if !resp.Accepted {
		t.Fatalf("unconfigured ingest must still be accepted: %+v", resp)
	}
	rows, _ := store.ListActivity(context.Background(), ActivityFilter{})
	capi := capiOutcome(t, rows[0])
	if capi["status"] != "unconfigured" || capi["detail"] != "capi: unconfigured, event recorded only" {
		t.Fatalf("metadata capi = %v, want unconfigured / 'capi: unconfigured, event recorded only'", rows[0].Metadata["capi"])
	}
}

func TestIngestUnmappedEventLoggedOnly(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	meta := &stubMeta{t: t}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	srv.Cfg.MetaPixelID = "666666666666666"
	srv.Cfg.MetaCAPIToken = "tok123"

	rec := doReq(t, srv, "POST", "/api/v1/platform/events", ingestBody(uuid.New().String(), "lesson.completed", true), internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("lesson.completed ingest: status %d, want 201", rec.Code)
	}
	meta.mu.Lock()
	hits := meta.hits
	meta.mu.Unlock()
	if hits != 0 {
		t.Fatalf("meta hits = %d, want 0 for an unmapped domain event", hits)
	}
	rows, _ := store.ListActivity(context.Background(), ActivityFilter{})
	if _, hasCapi := rows[0].Metadata["capi"]; hasCapi {
		t.Fatalf("unmapped event must carry no capi outcome, got %v", rows[0].Metadata["capi"])
	}
}

// --- Email ------------------------------------------------------------

type stubResend struct {
	t      *testing.T
	mu     sync.Mutex
	hits   int
	auth   []string
	bodies []map[string]any
}

func (m *stubResend) handler(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hits++
	m.auth = append(m.auth, r.Header.Get("Authorization"))
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	m.bodies = append(m.bodies, body)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"id": "re_123"}`))
}

func TestEmail501WithoutKey(t *testing.T) {
	srv := newTestServer(newFakeStore()) // no Resend key anywhere
	body := map[string]any{"to": "a@example.com", "subject": "hi", "text": "hello"}
	rec := doReq(t, srv, "POST", "/api/v1/platform/email", body, internalHeaders())
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("email without key: status %d, want 501 (body %s)", rec.Code, rec.Body.String())
	}
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Error.Code != "NOT_CONFIGURED" {
		t.Fatalf("email without key: error code = %q, want NOT_CONFIGURED (body %s)", env.Error.Code, rec.Body.String())
	}
}

func TestEmailSuccessWithStub(t *testing.T) {
	srv := newTestServer(newFakeStore())
	resend := &stubResend{t: t}
	resendSrv := httptest.NewServer(http.HandlerFunc(resend.handler))
	defer resendSrv.Close()
	srv.Cfg.ResendAPIKey = "re_fake_key"
	srv.Cfg.ResendBaseURL = resendSrv.URL
	srv.Cfg.EmailFrom = "noreply@example.com"
	srv.Cfg.SupportEmail = "support@example.com"

	body := map[string]any{"to": "a@example.com", "subject": "hi", "text": "hello", "html": "<p>hello</p>"}
	rec := doReq(t, srv, "POST", "/api/v1/platform/email", body, internalHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("email with stub: status %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var resp EmailResponse
	decodeData(t, rec, &resp)
	if !resp.Sent || resp.ID != "re_123" {
		t.Fatalf("email response = %+v, want sent=true id=re_123", resp)
	}
	resend.mu.Lock()
	defer resend.mu.Unlock()
	if resend.hits != 1 {
		t.Fatalf("resend hits = %d, want 1", resend.hits)
	}
	if resend.auth[0] != "Bearer re_fake_key" {
		t.Fatalf("resend auth = %q, want the configured key", resend.auth[0])
	}
	sent := resend.bodies[0]
	if sent["from"] != "noreply@example.com" || sent["reply_to"] != "support@example.com" {
		t.Fatalf("resend body from/reply_to = %v, want EMAIL_FROM / support_email", sent)
	}
	to, _ := sent["to"].([]any)
	if len(to) != 1 || to[0] != "a@example.com" {
		t.Fatalf("resend body to = %v, want [a@example.com]", sent["to"])
	}
}

func TestEmailAuthAndValidation(t *testing.T) {
	srv := newTestServer(newFakeStore())
	body := map[string]any{"to": "a@example.com", "subject": "hi", "text": "hello"}
	if rec := doReq(t, srv, "POST", "/api/v1/platform/email", body, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("email no token: status %d, want 401", rec.Code)
	}
	bad := map[string]any{"to": "not-an-email", "subject": "hi", "text": "hello"}
	if rec := doReq(t, srv, "POST", "/api/v1/platform/email", bad, internalHeaders()); rec.Code != http.StatusBadRequest {
		t.Fatalf("email bad to: status %d, want 400", rec.Code)
	}
	empty := map[string]any{"to": "a@example.com", "subject": "hi", "text": "", "html": ""}
	if rec := doReq(t, srv, "POST", "/api/v1/platform/email", empty, internalHeaders()); rec.Code != http.StatusBadRequest {
		t.Fatalf("email empty body: status %d, want 400", rec.Code)
	}
}

// --- Settings ---------------------------------------------------------

func TestSettingsGrantEnforcement(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)

	// Plain user: 403 on both reads and writes.
	if rec := doReq(t, srv, "GET", "/api/v1/platform/admin/settings", nil, authHeaders(userToken(t))); rec.Code != http.StatusForbidden {
		t.Fatalf("settings GET as user: status %d, want 403", rec.Code)
	}
	put := map[string]any{"settings": []map[string]any{{"key": "support_email", "value": "s@example.com"}}}
	if rec := doReq(t, srv, "PUT", "/api/v1/platform/admin/settings", put, authHeaders(userToken(t))); rec.Code != http.StatusForbidden {
		t.Fatalf("settings PUT as user: status %d, want 403", rec.Code)
	}
	// DEV_BACKEND (read-only system area) may not write settings.
	if rec := doReq(t, srv, "PUT", "/api/v1/platform/admin/settings", put, authHeaders(grantToken(t, "DEV_BACKEND"))); rec.Code != http.StatusForbidden {
		t.Fatalf("settings PUT as DEV_BACKEND: status %d, want 403", rec.Code)
	}
	// MANAGE_SETTINGS staff (not ADMIN) may read and write.
	if rec := doReq(t, srv, "PUT", "/api/v1/platform/admin/settings", put, authHeaders(grantToken(t, "MANAGE_SETTINGS"))); rec.Code != http.StatusOK {
		t.Fatalf("settings PUT as MANAGE_SETTINGS: status %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if rec := doReq(t, srv, "GET", "/api/v1/platform/admin/settings", nil, authHeaders(grantToken(t, "MANAGE_SETTINGS"))); rec.Code != http.StatusOK {
		t.Fatalf("settings GET as MANAGE_SETTINGS: status %d, want 200", rec.Code)
	}
	// ADMIN round-trip: the written row is listed.
	var settings []*Setting
	rec := doReq(t, srv, "GET", "/api/v1/platform/admin/settings", nil, authHeaders(adminToken(t)))
	decodeData(t, rec, &settings)
	if len(settings) != 1 || settings[0].Key != "support_email" || settings[0].Value != "s@example.com" {
		t.Fatalf("settings list = %+v, want the one written row", settings)
	}
	// Audit: one row, key names only, never the value.
	if len(store.audit) != 1 || store.audit[0].Action != "settings.updated" {
		t.Fatalf("audit rows = %d, want 1 settings.updated row", len(store.audit))
	}
	if got := string(mustJSON(store.audit[0].Details)); strings.Contains(got, "s@example.com") {
		t.Fatalf("audit details must never carry a setting value: %s", got)
	}
	// Unknown key: 400.
	bad := map[string]any{"settings": []map[string]any{{"key": "not_a_setting", "value": "x"}}}
	if rec := doReq(t, srv, "PUT", "/api/v1/platform/admin/settings", bad, authHeaders(adminToken(t))); rec.Code != http.StatusBadRequest {
		t.Fatalf("settings PUT unknown key: status %d, want 400", rec.Code)
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// capiOutcome reads the "capi" outcome off an activity row's
// metadata, tolerating both the struct value the fake store holds
// and the map the JSON round-trip through Postgres produces.
func capiOutcome(t *testing.T, ev *ActivityEvent) map[string]any {
	t.Helper()
	raw, ok := ev.Metadata["capi"]
	if !ok {
		t.Fatalf("metadata has no capi outcome: %v", ev.Metadata)
	}
	var out map[string]any
	b, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("marshal capi outcome: %v", err)
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal capi outcome: %v", err)
	}
	return out
}

// --- Activity + overview ----------------------------------------------

func TestActivityFiltersAndPagination(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	userA, userB := uuid.New(), uuid.New()
	now := time.Now()
	store.addEvent(uuid.New(), &userA, "lesson.completed", now.Add(-3*time.Second))
	store.addEvent(uuid.New(), &userB, "order.completed", now.Add(-2*time.Second))
	store.addEvent(uuid.New(), &userA, "lesson.completed", now.Add(-time.Second))

	// Plain user may not read the log; DEV_BACKEND may.
	if rec := doReq(t, srv, "GET", "/api/v1/platform/admin/activity", nil, authHeaders(userToken(t))); rec.Code != http.StatusForbidden {
		t.Fatalf("activity as user: status %d, want 403", rec.Code)
	}
	// Filter by type.
	rec := doReq(t, srv, "GET", "/api/v1/platform/admin/activity?type=lesson.completed", nil, authHeaders(grantToken(t, "DEV_BACKEND")))
	if rec.Code != http.StatusOK {
		t.Fatalf("activity filtered: status %d, want 200", rec.Code)
	}
	raw, next := decodeList(t, rec)
	var rows []*ActivityEvent
	_ = json.Unmarshal(raw, &rows)
	if len(rows) != 2 || next != nil {
		t.Fatalf("type filter: %d rows next=%v, want 2 rows no next page", len(rows), next)
	}
	// Filter by user.
	rec = doReq(t, srv, "GET", "/api/v1/platform/admin/activity?user_id="+userB.String(), nil, authHeaders(adminToken(t)))
	raw, _ = decodeList(t, rec)
	_ = json.Unmarshal(raw, &rows)
	if len(rows) != 1 || rows[0].Type != "order.completed" {
		t.Fatalf("user filter: %+v, want the one order.completed row", rows)
	}
	// Pagination: limit=1 walks all three rows newest first.
	rec = doReq(t, srv, "GET", "/api/v1/platform/admin/activity?limit=1", nil, authHeaders(adminToken(t)))
	raw, next = decodeList(t, rec)
	_ = json.Unmarshal(raw, &rows)
	if len(rows) != 1 || next == nil {
		t.Fatalf("page 1: %d rows next=%v, want 1 row + cursor", len(rows), next)
	}
	seen := []string{rows[0].Type}
	for next != nil {
		rec = doReq(t, srv, "GET", "/api/v1/platform/admin/activity?limit=1&cursor="+*next, nil, authHeaders(adminToken(t)))
		raw, next = decodeList(t, rec)
		_ = json.Unmarshal(raw, &rows)
		seen = append(seen, rows[0].Type)
	}
	if len(seen) != 3 {
		t.Fatalf("paginated rows = %v, want all 3", seen)
	}
	// Bad user_id: 400.
	if rec := doReq(t, srv, "GET", "/api/v1/platform/admin/activity?user_id=nope", nil, authHeaders(adminToken(t))); rec.Code != http.StatusBadRequest {
		t.Fatalf("activity bad user_id: status %d, want 400", rec.Code)
	}
}

func TestOverviewAtRisk(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	now := time.Now()
	userA, userB, userC := uuid.New(), uuid.New(), uuid.New()
	// A: ordered 20 days ago, never completed a lesson → at risk.
	store.addEvent(uuid.New(), &userA, "order.completed", now.AddDate(0, 0, -20))
	// B: ordered 20 days ago, lesson 2 days ago → not at risk.
	store.addEvent(uuid.New(), &userB, "order.completed", now.AddDate(0, 0, -20))
	store.addEvent(uuid.New(), &userB, "lesson.completed", now.AddDate(0, 0, -2))
	// C: ordered 20 days ago, last lesson 20 days ago → at risk.
	store.addEvent(uuid.New(), &userC, "order.completed", now.AddDate(0, 0, -20))
	store.addEvent(uuid.New(), &userC, "lesson.completed", now.AddDate(0, 0, -20))
	// A waitlist event for the counts.
	store.addEvent(uuid.New(), nil, "waitlist.signed_up", now.Add(-time.Hour))
	_, _ = store.CreateContactSubmission(context.Background(), "N", "n@example.com", "hi")

	rec := doReq(t, srv, "GET", "/api/v1/platform/admin/overview", nil, authHeaders(adminToken(t)))
	if rec.Code != http.StatusOK {
		t.Fatalf("overview: status %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var out Overview
	decodeData(t, rec, &out)
	if out.Counts.ActivityEvents != 6 {
		t.Fatalf("overview activity_events = %d, want 6", out.Counts.ActivityEvents)
	}
	if out.Counts.WaitlistSignups != 1 {
		t.Fatalf("overview waitlist_signups = %d, want 1", out.Counts.WaitlistSignups)
	}
	if out.Counts.ContactSubmissions != 1 {
		t.Fatalf("overview contact_submissions = %d, want 1", out.Counts.ContactSubmissions)
	}
	if out.Counts.AtRiskStudents != 2 || len(out.AtRiskStudents) != 2 {
		t.Fatalf("overview at-risk = %d, want 2 (A and C)", out.Counts.AtRiskStudents)
	}
	for _, st := range out.AtRiskStudents {
		if st.UserID == userB {
			t.Fatalf("user B must not be at risk (lesson 2 days ago)")
		}
	}
	if len(out.RecentEvents) != 6 {
		t.Fatalf("overview recent_events = %d, want 6", len(out.RecentEvents))
	}
}

// --- Contact ----------------------------------------------------------

func TestContactValidation(t *testing.T) {
	srv := newTestServer(newFakeStore())
	bad := map[string]any{"name": "N", "email": "not-an-email", "message": "hi"}
	if rec := doReq(t, srv, "POST", "/api/v1/platform/contact", bad, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("contact bad email: status %d, want 400", rec.Code)
	}
	empty := map[string]any{"name": "N", "email": "n@example.com", "message": "  "}
	if rec := doReq(t, srv, "POST", "/api/v1/platform/contact", empty, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("contact empty message: status %d, want 400", rec.Code)
	}
	ok := map[string]any{"name": "N", "email": "n@example.com", "message": "hello"}
	rec := doReq(t, srv, "POST", "/api/v1/platform/contact", ok, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("contact ok: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	var sub ContactSubmission
	decodeData(t, rec, &sub)
	if sub.Name != "N" || sub.Email != "n@example.com" {
		t.Fatalf("contact submission = %+v, want the posted fields", sub)
	}
}

func TestContactNotifiesSupport(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	resend := &stubResend{t: t}
	resendSrv := httptest.NewServer(http.HandlerFunc(resend.handler))
	defer resendSrv.Close()
	srv.Cfg.ResendAPIKey = "re_fake_key"
	srv.Cfg.ResendBaseURL = resendSrv.URL
	srv.Cfg.EmailFrom = "noreply@example.com"
	srv.Cfg.SupportEmail = "support@example.com"

	body := map[string]any{"name": "N", "email": "n@example.com", "message": "hello there"}
	rec := doReq(t, srv, "POST", "/api/v1/platform/contact", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("contact notify: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	resend.mu.Lock()
	defer resend.mu.Unlock()
	if resend.hits != 1 {
		t.Fatalf("resend hits = %d, want 1", resend.hits)
	}
	sent := resend.bodies[0]
	to, _ := sent["to"].([]any)
	if len(to) != 1 || to[0] != "support@example.com" {
		t.Fatalf("resend body to = %v, want [support@example.com]", sent["to"])
	}
	text, _ := sent["text"].(string)
	if !strings.Contains(text, "n@example.com") || !strings.Contains(text, "hello there") {
		t.Fatalf("resend body text = %q, want sender email and message", text)
	}
	if len(store.contacts) != 1 {
		t.Fatalf("stored submissions = %d, want 1", len(store.contacts))
	}
}

func TestContactStoredWithoutEmailConfig(t *testing.T) {
	// Support address set but no Resend key: the submission is still
	// stored and the 201 stands; nothing is sent.
	store := newFakeStore()
	srv := newTestServer(store)
	resend := &stubResend{t: t}
	resendSrv := httptest.NewServer(http.HandlerFunc(resend.handler))
	defer resendSrv.Close()
	srv.Cfg.ResendBaseURL = resendSrv.URL
	srv.Cfg.EmailFrom = "noreply@example.com"
	srv.Cfg.SupportEmail = "support@example.com"

	body := map[string]any{"name": "N", "email": "n@example.com", "message": "hello there"}
	rec := doReq(t, srv, "POST", "/api/v1/platform/contact", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("contact unconfigured: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	resend.mu.Lock()
	defer resend.mu.Unlock()
	if resend.hits != 0 {
		t.Fatalf("resend hits = %d, want 0 (no key configured)", resend.hits)
	}
	if len(store.contacts) != 1 {
		t.Fatalf("stored submissions = %d, want 1", len(store.contacts))
	}
}

// --- Multi-pixel tracking ---------------------------------------------

func setMetaPixels(t *testing.T, store *fakeStore, value string) {
	t.Helper()
	if _, err := store.UpsertSettings(context.Background(), []SettingInput{{Key: "meta_pixels", Value: value}}); err != nil {
		t.Fatalf("seed meta_pixels: %v", err)
	}
}

func setLegacyMeta(t *testing.T, store *fakeStore) {
	t.Helper()
	if _, err := store.UpsertSettings(context.Background(), []SettingInput{
		{Key: "meta_pixel_id", Value: "444444444444444"},
		{Key: "meta_capi_token", Value: "tokLegacy"},
	}); err != nil {
		t.Fatalf("seed legacy meta keys: %v", err)
	}
}

func getPublicPixels(t *testing.T, srv *Server) (int, PublicPixelIDs, string) {
	t.Helper()
	rec := doReq(t, srv, "GET", "/api/v1/platform/public/meta-pixels", nil, nil)
	var out PublicPixelIDs
	if rec.Code == http.StatusOK {
		decodeData(t, rec, &out)
	}
	return rec.Code, out, rec.Body.String()
}

func setAdSensePublisherID(t *testing.T, store *fakeStore, value string) {
	t.Helper()
	if _, err := store.UpsertSettings(context.Background(), []SettingInput{{Key: "adsense_publisher_id", Value: value}}); err != nil {
		t.Fatalf("seed adsense_publisher_id: %v", err)
	}
}

func setAdSenseEnabled(t *testing.T, store *fakeStore, value string) {
	t.Helper()
	if _, err := store.UpsertSettings(context.Background(), []SettingInput{{Key: "adsense_enabled", Value: value}}); err != nil {
		t.Fatalf("seed adsense_enabled: %v", err)
	}
}

func getPublicAdSense(t *testing.T, srv *Server) (int, PublicAdSense, string) {
	t.Helper()
	rec := doReq(t, srv, "GET", "/api/v1/platform/public/adsense", nil, nil)
	var out PublicAdSense
	if rec.Code == http.StatusOK {
		decodeData(t, rec, &out)
	}
	return rec.Code, out, rec.Body.String()
}

func TestPublicAdSense(t *testing.T) {
	// Unconfigured: empty publisher ID, enabled false, no auth required.
	// AdSense is OFF by default — nothing may load without an explicit
	// opt-in plus an ID.
	srv := newTestServer(newFakeStore())
	code, out, _ := getPublicAdSense(t, srv)
	if code != http.StatusOK || out.PublisherID != "" || out.Enabled {
		t.Fatalf("unconfigured: status %d publisher_id %q enabled %v, want 200 + \"\" + false", code, out.PublisherID, out.Enabled)
	}

	// ID set but flag off: the ID is returned, enabled stays false —
	// an ID alone never turns ads on.
	store := newFakeStore()
	setAdSensePublisherID(t, store, "ca-pub-1234567890123456")
	srv = newTestServer(store)
	code, out, _ = getPublicAdSense(t, srv)
	if code != http.StatusOK || out.PublisherID != "ca-pub-1234567890123456" || out.Enabled {
		t.Fatalf("id-only: status %d publisher_id %q enabled %v, want 200 + id + false", code, out.PublisherID, out.Enabled)
	}

	// ID set and flag on: both fields live.
	store = newFakeStore()
	setAdSensePublisherID(t, store, "ca-pub-1234567890123456")
	setAdSenseEnabled(t, store, "true")
	srv = newTestServer(store)
	code, out, _ = getPublicAdSense(t, srv)
	if code != http.StatusOK || out.PublisherID != "ca-pub-1234567890123456" || !out.Enabled {
		t.Fatalf("enabled: status %d publisher_id %q enabled %v, want 200 + id + true", code, out.PublisherID, out.Enabled)
	}

	// Flag on but no ID: enabled true, empty ID — the frontend is
	// still inert (it needs both).
	store = newFakeStore()
	setAdSenseEnabled(t, store, "true")
	srv = newTestServer(store)
	_, out, _ = getPublicAdSense(t, srv)
	if out.PublisherID != "" || !out.Enabled {
		t.Fatalf("flag-only: publisher_id %q enabled %v, want \"\" + true", out.PublisherID, out.Enabled)
	}

	// The flag is case- and whitespace-insensitive; anything else is off.
	for _, v := range []string{"TRUE", " True "} {
		store = newFakeStore()
		setAdSenseEnabled(t, store, v)
		srv = newTestServer(store)
		_, out, _ = getPublicAdSense(t, srv)
		if !out.Enabled {
			t.Fatalf("flag %q: enabled %v, want true", v, out.Enabled)
		}
	}
	for _, v := range []string{"false", "yes", "1", ""} {
		store = newFakeStore()
		setAdSenseEnabled(t, store, v)
		srv = newTestServer(store)
		_, out, _ = getPublicAdSense(t, srv)
		if out.Enabled {
			t.Fatalf("flag %q: enabled %v, want false", v, out.Enabled)
		}
	}

	// A malformed ID is treated as unset even with the flag on.
	store = newFakeStore()
	setAdSensePublisherID(t, store, "ca-pub-abc")
	setAdSenseEnabled(t, store, "true")
	srv = newTestServer(store)
	_, out, _ = getPublicAdSense(t, srv)
	if out.PublisherID != "" || !out.Enabled {
		t.Fatalf("malformed id: publisher_id %q enabled %v, want \"\" + true", out.PublisherID, out.Enabled)
	}
}

func TestPublicMetaPixels(t *testing.T) {
	// Unconfigured: empty list, no auth required.
	srv := newTestServer(newFakeStore())
	code, out, _ := getPublicPixels(t, srv)
	if code != http.StatusOK || len(out.PixelIDs) != 0 {
		t.Fatalf("unconfigured: status %d pixel_ids %v, want 200 + []", code, out.PixelIDs)
	}

	// List: two enabled (one without a token — the browser Pixel needs
	// no token) plus one disabled -> only the enabled IDs, and no
	// token anywhere in the body.
	store := newFakeStore()
	setMetaPixels(t, store, `[{"pixel_id":"111111111111111","capi_access_token":"tokAAA","label":"A","enabled":true},{"pixel_id":"222222222222222","label":"B","enabled":true},{"pixel_id":"333333333333333","capi_access_token":"tokCCC","label":"C","enabled":false}]`)
	srv = newTestServer(store)
	code, out, body := getPublicPixels(t, srv)
	if code != http.StatusOK {
		t.Fatalf("list: status %d, want 200", code)
	}
	if len(out.PixelIDs) != 2 || out.PixelIDs[0] != "111111111111111" || out.PixelIDs[1] != "222222222222222" {
		t.Fatalf("list pixel_ids = %v, want [111111111111111 222222222222222]", out.PixelIDs)
	}
	if strings.Contains(body, "tokAAA") || strings.Contains(body, "tokCCC") {
		t.Fatalf("public body must never carry an access token: %s", body)
	}

	// Legacy fallback: no list, legacy keys set -> the one legacy ID.
	store = newFakeStore()
	setLegacyMeta(t, store)
	srv = newTestServer(store)
	_, out, _ = getPublicPixels(t, srv)
	if len(out.PixelIDs) != 1 || out.PixelIDs[0] != "444444444444444" {
		t.Fatalf("legacy fallback pixel_ids = %v, want [444444444444444]", out.PixelIDs)
	}

	// Invalid JSON in the list falls back to the legacy keys.
	store = newFakeStore()
	setMetaPixels(t, store, `{not json`)
	setLegacyMeta(t, store)
	srv = newTestServer(store)
	_, out, _ = getPublicPixels(t, srv)
	if len(out.PixelIDs) != 1 || out.PixelIDs[0] != "444444444444444" {
		t.Fatalf("invalid list pixel_ids = %v, want legacy [444444444444444]", out.PixelIDs)
	}

	// A saved list is authoritative: all disabled -> empty, even with
	// legacy keys set (disabling is the off switch).
	store = newFakeStore()
	setMetaPixels(t, store, `[{"pixel_id":"111111111111111","capi_access_token":"tokAAA","label":"A","enabled":false}]`)
	setLegacyMeta(t, store)
	srv = newTestServer(store)
	_, out, _ = getPublicPixels(t, srv)
	if len(out.PixelIDs) != 0 {
		t.Fatalf("all-disabled pixel_ids = %v, want []", out.PixelIDs)
	}

	// Env fallback: no store rows, env pixel ID set.
	srv = newTestServer(newFakeStore())
	srv.Cfg.MetaPixelID = "555555555555555"
	_, out, _ = getPublicPixels(t, srv)
	if len(out.PixelIDs) != 1 || out.PixelIDs[0] != "555555555555555" {
		t.Fatalf("env fallback pixel_ids = %v, want [555555555555555]", out.PixelIDs)
	}
}

func TestIngestMultiPixelCAPI(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	meta := &stubMeta{t: t}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	srv.Cfg.MetaTestEventCode = "TEST-9"
	// Non-production, so the test code is sent (see the note in
	// TestIngestDedupeAndCAPI).
	srv.Cfg.Environment = "development"
	setMetaPixels(t, store, `[{"pixel_id":"111111111111111","capi_access_token":"tokA","label":"A","enabled":true},{"pixel_id":"222222222222222","capi_access_token":"tokB","label":"B","enabled":true},{"pixel_id":"333333333333333","capi_access_token":"tokC","label":"C","enabled":false}]`)

	eventID := uuid.New().String()
	body := ingestBody(eventID, "order.completed", true)
	body["payload"] = map[string]any{"total": 0, "currency": "USD", "programme_slug": "go-backend-development", "email": "Learner@Example.com"}
	rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("multi-pixel ingest: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	meta.mu.Lock()
	defer meta.mu.Unlock()
	if meta.hits != 2 {
		t.Fatalf("meta hits = %d, want 2 (one per enabled pixel)", meta.hits)
	}
	joined := strings.Join(meta.urls, " ")
	if !strings.Contains(joined, "/v19.0/111111111111111/events") || !strings.Contains(joined, "/v19.0/222222222222222/events") {
		t.Fatalf("meta urls = %v, want one call per enabled pixel", meta.urls)
	}
	if strings.Contains(joined, "333333333333333") {
		t.Fatalf("meta urls = %v, the disabled pixel must not be called", meta.urls)
	}
	if !strings.Contains(joined, "access_token=tokA") || !strings.Contains(joined, "access_token=tokB") {
		t.Fatalf("meta urls = %v, want each pixel's own access token", meta.urls)
	}
	// Same shared event_id in both bodies (dedup per pixel).
	for i, b := range meta.bodies {
		data, ok := b["data"].([]any)
		if !ok || len(data) != 1 {
			t.Fatalf("body %d data = %v, want one event", i, b["data"])
		}
		ev, _ := data[0].(map[string]any)
		if ev["event_id"] != eventID || ev["event_name"] != "Purchase" {
			t.Fatalf("body %d event = %v, want the shared event_id + Purchase", i, ev)
		}
		if b["test_event_code"] != "TEST-9" {
			t.Fatalf("body %d test_event_code = %v, want TEST-9", i, b["test_event_code"])
		}
	}
	// Per-pixel outcomes in the activity metadata.
	rows, _ := store.ListActivity(context.Background(), ActivityFilter{})
	capi := capiOutcome(t, rows[0])
	if capi["status"] != "sent" || capi["detail"] != "capi: sent" {
		t.Fatalf("metadata capi = %v, want sent / 'capi: sent'", rows[0].Metadata["capi"])
	}
	pixels, ok := capi["pixels"].([]any)
	if !ok || len(pixels) != 2 {
		t.Fatalf("metadata capi.pixels = %v, want 2 per-pixel outcomes", capi["pixels"])
	}
	seen := map[string]string{}
	for _, raw := range pixels {
		p, _ := raw.(map[string]any)
		seen[p["pixel_id"].(string)] = p["status"].(string)
	}
	if seen["111111111111111"] != "sent" || seen["222222222222222"] != "sent" {
		t.Fatalf("per-pixel outcomes = %v, want 111111111111111 + 222222222222222 sent", seen)
	}
}

func TestIngestCAPIPartialAndAllFailed(t *testing.T) {
	// Partial: 222222222222222 answers 500, 111111111111111 answers 200.
	store := newFakeStore()
	srv := newTestServer(store)
	meta := &stubMeta{t: t, failContains: "222222222222222"}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	setMetaPixels(t, store, `[{"pixel_id":"111111111111111","capi_access_token":"tokA","label":"A","enabled":true},{"pixel_id":"222222222222222","capi_access_token":"tokB","label":"B","enabled":true}]`)
	rec := doReq(t, srv, "POST", "/api/v1/platform/events", ingestBody(uuid.New().String(), "order.completed", true), internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("partial ingest: status %d, want 201 (the ingest never fails)", rec.Code)
	}
	rows, _ := store.ListActivity(context.Background(), ActivityFilter{})
	capi := capiOutcome(t, rows[0])
	if capi["status"] != "partial" {
		t.Fatalf("partial metadata capi = %v, want status partial", rows[0].Metadata["capi"])
	}
	pixels, _ := capi["pixels"].([]any)
	seen := map[string]map[string]any{}
	for _, raw := range pixels {
		p, _ := raw.(map[string]any)
		seen[p["pixel_id"].(string)] = p
	}
	if seen["111111111111111"]["status"] != "sent" || seen["222222222222222"]["status"] != "failed" {
		t.Fatalf("partial per-pixel outcomes = %v, want 111111111111111 sent + 222222222222222 failed", seen)
	}
	if seen["222222222222222"]["http_status"] != float64(500) {
		t.Fatalf("222222222222222 http_status = %v, want 500", seen["222222222222222"]["http_status"])
	}

	// All failed: one pixel, 500 -> status failed, top-level HTTP status kept.
	store = newFakeStore()
	srv = newTestServer(store)
	meta = &stubMeta{t: t, failContains: "111111111111111"}
	metaSrv2 := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv2.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv2.URL
	srv.Cfg.MetaPixelID = "111111111111111"
	srv.Cfg.MetaCAPIToken = "tokA"
	rec = doReq(t, srv, "POST", "/api/v1/platform/events", ingestBody(uuid.New().String(), "user.verified", true), internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("all-failed ingest: status %d, want 201 (the ingest never fails)", rec.Code)
	}
	rows, _ = store.ListActivity(context.Background(), ActivityFilter{})
	capi = capiOutcome(t, rows[0])
	if capi["status"] != "failed" || capi["detail"] != "capi: send failed" || capi["http_status"] != float64(500) {
		t.Fatalf("all-failed metadata capi = %v, want failed / 'capi: send failed' / 500", rows[0].Metadata["capi"])
	}
}

func TestSettingsAcceptsMetaPixels(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	put := map[string]any{"settings": []map[string]any{{"key": "meta_pixels", "value": `[{"pixel_id":"123456789012345","capi_access_token":"tokSecret","label":"Main","enabled":true}]`}}}
	if rec := doReq(t, srv, "PUT", "/api/v1/platform/admin/settings", put, authHeaders(adminToken(t))); rec.Code != http.StatusOK {
		t.Fatalf("settings PUT meta_pixels: status %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var settings []*Setting
	rec := doReq(t, srv, "GET", "/api/v1/platform/admin/settings", nil, authHeaders(adminToken(t)))
	decodeData(t, rec, &settings)
	found := false
	for _, s := range settings {
		if s.Key == "meta_pixels" && strings.Contains(s.Value, `"pixel_id":"123456789012345"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("settings list = %+v, want the meta_pixels row back", settings)
	}
	// Audit details carry key names only — the token must not leak.
	if len(store.audit) != 1 || store.audit[0].Action != "settings.updated" {
		t.Fatalf("audit rows = %d, want 1 settings.updated row", len(store.audit))
	}
	if got := string(mustJSON(store.audit[0].Details)); strings.Contains(got, "tokSecret") {
		t.Fatalf("audit details must never carry a setting value: %s", got)
	}
	// The list is now live: the public endpoint returns the saved ID.
	code, out, _ := getPublicPixels(t, srv)
	if code != http.StatusOK || len(out.PixelIDs) != 1 || out.PixelIDs[0] != "123456789012345" {
		t.Fatalf("public pixels after PUT: status %d ids %v, want [123456789012345]", code, out.PixelIDs)
	}
}
