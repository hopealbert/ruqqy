// Integration tests for the outbox relay against a real local
// PostgreSQL and an httptest stub of the platform's POST /events
// endpoint. They need TEST_DATABASE_URL (a scratch database on
// localhost) and skip when it is unset. The setup creates only the
// outbox table (the platform DDL) in that database.
// NEVER point TEST_DATABASE_URL at Neon or any shared database.
package relay

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqiacademy/shared/migrate"
)

// outboxDDL is the outbox table definition (docs/REBUILD-DATABASE-
// SCHEMA.md §6), copied so the relay tests run without a service's
// migrations directory.
const outboxDDL = `CREATE TABLE IF NOT EXISTS outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,
  aggregate    TEXT NOT NULL,
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL`

// setupTestPool returns a pool on the TEST_DATABASE_URL database with
// a clean outbox table. It refuses non-localhost URLs so a test run
// can never touch a remote database.
func setupTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping relay integration tests")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	host := u.Hostname()
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		t.Fatalf("refusing non-localhost TEST_DATABASE_URL host %q", host)
	}
	ctx := context.Background()
	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		t.Fatal("TEST_DATABASE_URL has no database name")
	}
	admin := *u
	admin.Path = "/postgres"
	adminPool, err := pgxpool.New(ctx, admin.String())
	if err != nil {
		t.Fatalf("admin connect: %v", err)
	}
	defer adminPool.Close()
	if err := migrate.EnsureDatabase(ctx, admin.String(), dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP TABLE IF EXISTS outbox`); err != nil {
		t.Fatalf("drop outbox: %v", err)
	}
	if _, err := pool.Exec(ctx, outboxDDL); err != nil {
		t.Fatalf("create outbox: %v", err)
	}
	return pool
}

// insertUnpublished inserts one unpublished outbox row and returns
// its event_id.
func insertUnpublished(t *testing.T, pool *pgxpool.Pool, aggregate, aggregateID, typ, payload string) string {
	t.Helper()
	var eventID string
	err := pool.QueryRow(context.Background(),
		`INSERT INTO outbox (event_id, aggregate, aggregate_id, type, payload)
		 VALUES (gen_random_uuid(), $1, $2, $3, $4::jsonb) RETURNING event_id`,
		aggregate, aggregateID, typ, payload).Scan(&eventID)
	if err != nil {
		t.Fatalf("insert outbox row: %v", err)
	}
	return eventID
}

// publishedAt returns whether the row with this event_id is marked
// published.
func publishedAt(t *testing.T, pool *pgxpool.Pool, eventID string) bool {
	t.Helper()
	var published bool
	err := pool.QueryRow(context.Background(),
		`SELECT published_at IS NOT NULL FROM outbox WHERE event_id = $1`, eventID).Scan(&published)
	if err != nil {
		t.Fatalf("read published_at: %v", err)
	}
	return published
}

// stubPlatform is a minimal stand-in for the platform service's
// POST /events endpoint: it checks the INTERNAL_SERVICE_TOKEN bearer
// token, records every envelope it accepts, and dedupes by event_id
// (a repeat POST of an already-seen event answers 200 with
// deduped=true, like the real platform). status controls the
// response for a first sighting (201 on success).
type stubPlatform struct {
	t        *testing.T
	token    string
	status   int
	mu       sync.Mutex
	seen     map[string]bool
	envelope []envelope
	calls    int
}

func newStubPlatform(t *testing.T, token string, status int) *stubPlatform {
	return &stubPlatform{t: t, token: token, status: status, seen: map[string]bool{}}
}

func (s *stubPlatform) handler(w http.ResponseWriter, r *http.Request) {
	s.t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if r.Header.Get("Authorization") != "Bearer "+s.token {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.Path != "/api/v1/platform/events" || r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if s.seen[env.EventID] {
		// Duplicate delivery: accepted, deduped (at-least-once).
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":{"deduped":true}}`))
		return
	}
	s.seen[env.EventID] = true
	s.envelope = append(s.envelope, env)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(s.status)
	_, _ = w.Write([]byte(`{"data":{"deduped":false}}`))
}

func (s *stubPlatform) callsSeen() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *stubPlatform) envelopes() []envelope {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]envelope, len(s.envelope))
	copy(out, s.envelope)
	return out
}

func testConfig(t *testing.T, stub *stubPlatform, srv *httptest.Server) Config {
	t.Helper()
	return Config{
		PlatformURL: srv.URL,
		Token:       stub.token,
		Tick:        time.Second,
		BatchSize:   50,
	}
}

func TestDeliverOnceSuccess(t *testing.T) {
	pool := setupTestPool(t)
	stub := newStubPlatform(t, "test-internal-token", http.StatusCreated)
	srv := httptest.NewServer(http.HandlerFunc(stub.handler))
	defer srv.Close()

	eventID := insertUnpublished(t, pool, "order", "11111111-1111-1111-1111-111111111111",
		"order.completed", `{"user_id":"22222222-2222-2222-2222-222222222222","order_id":"33333333-3333-3333-3333-333333333333","total":0}`)
	consentEventID := insertUnpublished(t, pool, "user", "22222222-2222-2222-2222-222222222222",
		"user.created", `{"user_id":"22222222-2222-2222-2222-222222222222","consent":true}`)

	delivered, failed := DeliverOnce(context.Background(), pool, testConfig(t, stub, srv))
	if delivered != 2 || failed != 0 {
		t.Fatalf("DeliverOnce = (%d, %d), want (2, 0)", delivered, failed)
	}
	if !publishedAt(t, pool, eventID) || !publishedAt(t, pool, consentEventID) {
		t.Fatal("delivered rows are not marked published")
	}
	envs := stub.envelopes()
	if len(envs) != 2 {
		t.Fatalf("platform received %d envelopes, want 2", len(envs))
	}
	// Oldest first: the order.completed row was inserted first.
	first := envs[0]
	if first.EventID != eventID || first.Type != "order.completed" || first.Aggregate != "order" ||
		first.AggregateID != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("first envelope = %+v, want the order.completed row", first)
	}
	if first.UserID == nil || *first.UserID != "22222222-2222-2222-2222-222222222222" {
		t.Fatalf("first envelope user_id = %v, want the payload user_id", first.UserID)
	}
	if first.Consent {
		t.Fatal("first envelope consent = true, want false (payload carries no consent)")
	}
	if first.Payload == nil || !strings.Contains(string(first.Payload), "order_id") {
		t.Fatalf("first envelope payload = %s, want the stored payload", string(first.Payload))
	}
	if _, err := time.Parse(time.RFC3339, first.OccurredAt); err != nil {
		t.Fatalf("first envelope occurred_at = %q, not RFC3339: %v", first.OccurredAt, err)
	}
	if envs[1].EventID != consentEventID || !envs[1].Consent {
		t.Fatalf("second envelope = %+v, want consent=true", envs[1])
	}

	// A second pass finds nothing unpublished.
	delivered, failed = DeliverOnce(context.Background(), pool, testConfig(t, stub, srv))
	if delivered != 0 || failed != 0 {
		t.Fatalf("second DeliverOnce = (%d, %d), want (0, 0)", delivered, failed)
	}
	if stub.callsSeen() != 2 {
		t.Fatalf("platform calls = %d, want 2 (no redelivery of published rows)", stub.callsSeen())
	}
}

func TestDeliverOnceFailureLeavesUnpublished(t *testing.T) {
	pool := setupTestPool(t)
	stub := newStubPlatform(t, "test-internal-token", http.StatusInternalServerError)
	srv := httptest.NewServer(http.HandlerFunc(stub.handler))
	defer srv.Close()

	eventID := insertUnpublished(t, pool, "order", "11111111-1111-1111-1111-111111111111",
		"order.completed", `{"user_id":"22222222-2222-2222-2222-222222222222"}`)

	delivered, failed := DeliverOnce(context.Background(), pool, testConfig(t, stub, srv))
	if delivered != 0 || failed != 1 {
		t.Fatalf("DeliverOnce = (%d, %d), want (0, 1)", delivered, failed)
	}
	if publishedAt(t, pool, eventID) {
		t.Fatal("failed row is marked published; it must stay unpublished for retry")
	}
}

func TestDeliverOnceWrongTokenLeavesUnpublished(t *testing.T) {
	pool := setupTestPool(t)
	stub := newStubPlatform(t, "correct-token", http.StatusCreated)
	srv := httptest.NewServer(http.HandlerFunc(stub.handler))
	defer srv.Close()

	eventID := insertUnpublished(t, pool, "order", "11111111-1111-1111-1111-111111111111",
		"order.completed", `{}`)
	cfg := testConfig(t, stub, srv)
	cfg.Token = "wrong-token"

	delivered, failed := DeliverOnce(context.Background(), pool, cfg)
	if delivered != 0 || failed != 1 {
		t.Fatalf("DeliverOnce = (%d, %d), want (0, 1)", delivered, failed)
	}
	if publishedAt(t, pool, eventID) {
		t.Fatal("row delivered with a wrong token is marked published")
	}
}

func TestDeliverOnceDuplicateIsSafe(t *testing.T) {
	pool := setupTestPool(t)
	stub := newStubPlatform(t, "test-internal-token", http.StatusCreated)
	srv := httptest.NewServer(http.HandlerFunc(stub.handler))
	defer srv.Close()
	cfg := testConfig(t, stub, srv)

	eventID := insertUnpublished(t, pool, "lesson", "11111111-1111-1111-1111-111111111111",
		"lesson.completed", `{"user_id":"22222222-2222-2222-2222-222222222222"}`)

	delivered, failed := DeliverOnce(context.Background(), pool, cfg)
	if delivered != 1 || failed != 0 {
		t.Fatalf("first DeliverOnce = (%d, %d), want (1, 0)", delivered, failed)
	}
	// Simulate a crash between the platform POST and the
	// published_at mark: the row is unpublished again, so the next
	// pass redelivers the same event_id. The platform dedupes it
	// (200) and the relay still marks the row published.
	if _, err := pool.Exec(context.Background(),
		`UPDATE outbox SET published_at = NULL WHERE event_id = $1`, eventID); err != nil {
		t.Fatalf("reset published_at: %v", err)
	}
	delivered, failed = DeliverOnce(context.Background(), pool, cfg)
	if delivered != 1 || failed != 0 {
		t.Fatalf("redelivery DeliverOnce = (%d, %d), want (1, 0)", delivered, failed)
	}
	if !publishedAt(t, pool, eventID) {
		t.Fatal("redelivered row is not marked published")
	}
	if got := len(stub.envelopes()); got != 1 {
		t.Fatalf("platform stored %d distinct envelopes, want 1 (duplicate deduped)", got)
	}
}

func TestRunDeliversOnTick(t *testing.T) {
	pool := setupTestPool(t)
	stub := newStubPlatform(t, "test-internal-token", http.StatusCreated)
	srv := httptest.NewServer(http.HandlerFunc(stub.handler))
	defer srv.Close()
	cfg := testConfig(t, stub, srv)
	cfg.Tick = 50 * time.Millisecond

	eventID := insertUnpublished(t, pool, "order", "11111111-1111-1111-1111-111111111111",
		"order.completed", `{}`)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		Run(ctx, pool, cfg)
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if publishedAt(t, pool, eventID) {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("Run did not deliver the row within 5s")
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after context cancel")
	}
}

func TestRunDisabledWithoutConfig(t *testing.T) {
	pool := setupTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		// No PLATFORM_URL, no token: Run must return immediately
		// instead of polling forever.
		Run(ctx, pool, Config{Tick: time.Hour})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run with no platform config did not return promptly")
	}
}
