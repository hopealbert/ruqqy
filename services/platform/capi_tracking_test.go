package main

// Tests for the Go-way tracking rebuild (2026-11-14): the CAPI
// dedup contract — deterministic event_id, browser + server
// event_name parity, user-data hashing rules, fbp/fbc forwarding,
// event_time from occurred_at, one retry reusing the event_id, and
// test_event_code gated to non-production — plus the admin-save
// validation for pixel / publisher / slot IDs and the AdSense slot
// plumbing on the public endpoint.
import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// --- buildCapiPayload: the hashing and forwarding rules ----------

func TestBuildCapiPayloadTrackingContext(t *testing.T) {
	eventTime := time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC).Unix()
	payload := buildCapiPayload(capiEventInput{
		EventName:      "Purchase",
		EventID:        tracking.EventID("order.completed", "11111111-1111-1111-1111-111111111111"),
		EventSourceURL: "https://ruqqy.com/checkout/go-backend-development",
		Email:          "  Learner@Example.com ",
		Phone:          "+1 (555) 123-4567",
		Tracking: tracking.Context{
			FBP:      "fb.1.1700000000000.123456789",
			FBC:      "fb.1.1700000000000.AbCdEf",
			ClientIP: "203.0.113.7",
			ClientUA: "Mozilla/5.0 (test)",
		},
		EventTimeUnix: eventTime,
		CustomData:    map[string]any{"value": float64(0), "currency": "USD"},
		TestEventCode: "TEST-1",
	})
	data, ok := payload["data"].([]any)
	if !ok || len(data) != 1 {
		t.Fatalf("payload data = %v, want one event", payload["data"])
	}
	ev, _ := data[0].(map[string]any)
	if ev["event_name"] != "Purchase" || ev["action_source"] != "website" {
		t.Fatalf("event = %v, want Purchase / website", ev)
	}
	if ev["event_time"] != eventTime {
		t.Fatalf("event_time = %v, want the action time %d (not now)", ev["event_time"], eventTime)
	}
	wantID := tracking.EventID("order.completed", "11111111-1111-1111-1111-111111111111")
	if ev["event_id"] != wantID {
		t.Fatalf("event_id = %v, want the deterministic %s", ev["event_id"], wantID)
	}
	if payload["test_event_code"] != "TEST-1" {
		t.Fatalf("test_event_code = %v, want TEST-1", payload["test_event_code"])
	}
	userData, _ := ev["user_data"].(map[string]any)
	// em: SHA-256 of the NORMALISED email (trim + lowercase).
	// (A []string here — buildCapiPayload returns Go values, not
	// JSON-decoded ones; after a JSON round-trip it would be []any.)
	em, _ := userData["em"].([]string)
	if len(em) != 1 || em[0] != tracking.HashEmail("learner@example.com") {
		t.Fatalf("em = %v, want SHA-256 of learner@example.com", userData["em"])
	}
	// ph: SHA-256 of the digits-only phone.
	ph, _ := userData["ph"].([]string)
	if len(ph) != 1 || ph[0] != tracking.HashPhone("15551234567") {
		t.Fatalf("ph = %v, want SHA-256 of the digits-only phone", userData["ph"])
	}
	// fbp / fbc / IP / UA: RAW, never hashed.
	if userData["fbp"] != "fb.1.1700000000000.123456789" {
		t.Fatalf("fbp = %v, want the raw cookie value", userData["fbp"])
	}
	if userData["fbc"] != "fb.1.1700000000000.AbCdEf" {
		t.Fatalf("fbc = %v, want the raw cookie value", userData["fbc"])
	}
	if userData["client_ip_address"] != "203.0.113.7" {
		t.Fatalf("client_ip_address = %v, want the raw IP", userData["client_ip_address"])
	}
	if userData["client_user_agent"] != "Mozilla/5.0 (test)" {
		t.Fatalf("client_user_agent = %v, want the raw UA", userData["client_user_agent"])
	}
}

func TestBuildCapiPayloadSynthesisesFBC(t *testing.T) {
	// _fbc absent, fbclid present: fbc is synthesised from the
	// event time (milliseconds) and the fbclid.
	eventTime := int64(1790000000)
	payload := buildCapiPayload(capiEventInput{
		EventName:     "Lead",
		EventID:       tracking.EventID("waitlist.signed_up", "22222222-2222-2222-2222-222222222222"),
		Tracking:      tracking.Context{FBCLID: "AbCdEf123"},
		EventTimeUnix: eventTime,
	})
	data, _ := payload["data"].([]any)
	ev, _ := data[0].(map[string]any)
	userData, _ := ev["user_data"].(map[string]any)
	want := "fb.1.1790000000000.AbCdEf123"
	if userData["fbc"] != want {
		t.Fatalf("fbc = %v, want the synthesised %s", userData["fbc"], want)
	}
	if _, hasFBP := userData["fbp"]; hasFBP {
		t.Fatalf("fbp present = %v, want it absent when the browser had no _fbp", userData["fbp"])
	}
}

func TestBuildCapiPayloadNoTrackingNoTestCode(t *testing.T) {
	// No tracking context and no test code: user_data carries only
	// the email, and there is no test_event_code key at all.
	payload := buildCapiPayload(capiEventInput{
		EventName: "CompleteRegistration",
		EventID:   tracking.EventID("user.verified", "33333333-3333-3333-3333-333333333333"),
		Email:     "a@example.com",
	})
	data, _ := payload["data"].([]any)
	ev, _ := data[0].(map[string]any)
	userData, _ := ev["user_data"].(map[string]any)
	if len(userData) != 1 {
		t.Fatalf("user_data = %v, want only em", userData)
	}
	if _, ok := payload["test_event_code"]; ok {
		t.Fatalf("test_event_code present = %v, want it absent", payload["test_event_code"])
	}
}

// --- Ingest end to end: the envelope's deterministic event_id, the
// action's event_time, and the tracking context all reach Meta. ---

func ingestWithTracking(t *testing.T, srv *Server, meta *stubMeta, eventType, aggregateID string, payload map[string]any, occurredAt string) {
	t.Helper()
	eventID := tracking.EventID(eventType, aggregateID)
	body := map[string]any{
		"event_id":     eventID,
		"type":         eventType,
		"aggregate":    "order",
		"aggregate_id": aggregateID,
		"user_id":      uuid.New().String(),
		"payload":      payload,
		"occurred_at":  occurredAt,
		"consent":      true,
	}
	rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("ingest: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	meta.mu.Lock()
	defer meta.mu.Unlock()
	if meta.hits != 1 {
		t.Fatalf("meta hits = %d, want 1", meta.hits)
	}
	data, ok := meta.bodies[0]["data"].([]any)
	if !ok || len(data) != 1 {
		t.Fatalf("meta body data = %v, want one event", meta.bodies[0]["data"])
	}
	ev, _ := data[0].(map[string]any)
	if ev["event_id"] != eventID {
		t.Fatalf("event_id = %v, want the deterministic envelope event_id %s", ev["event_id"], eventID)
	}
}

func TestIngestCAPIUsesEnvelopeEventIDAndTime(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	srv.Cfg.Environment = "development"
	meta := &stubMeta{t: t}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	srv.Cfg.MetaPixelID = "666666666666666"
	srv.Cfg.MetaCAPIToken = "tok123"

	// The action happened at a fixed time; the CAPI event_time must
	// be that time, not the send time.
	occurredAt := "2026-11-14T09:30:00Z"
	aggregateID := "44444444-4444-4444-4444-444444444444"
	ingestWithTracking(t, srv, meta, "order.completed", aggregateID,
		map[string]any{
			"total": 0, "currency": "USD", "programme_slug": "go-backend-development",
			"email": "Learner@Example.com",
			"tracking": map[string]any{
				"fbp": "fb.1.1790000000000.111", "fbc": "fb.1.1790000000000.xyz",
				"client_ip_address": "203.0.113.7", "client_user_agent": "TestAgent/1.0",
			},
		}, occurredAt)
	meta.mu.Lock()
	defer meta.mu.Unlock()
	data, _ := meta.bodies[0]["data"].([]any)
	ev, _ := data[0].(map[string]any)
	if ev["event_name"] != "Purchase" {
		t.Fatalf("event_name = %v, want Purchase", ev["event_name"])
	}
	wantTime := time.Date(2026, 11, 14, 9, 30, 0, 0, time.UTC).Unix()
	if got, ok := ev["event_time"].(float64); !ok || int64(got) != wantTime {
		t.Fatalf("event_time = %v, want the action time %d", ev["event_time"], wantTime)
	}
	userData, _ := ev["user_data"].(map[string]any)
	if userData["fbp"] != "fb.1.1790000000000.111" || userData["fbc"] != "fb.1.1790000000000.xyz" {
		t.Fatalf("user_data fbp/fbc = %v, want the raw forwarded values", userData)
	}
	if userData["client_ip_address"] != "203.0.113.7" || userData["client_user_agent"] != "TestAgent/1.0" {
		t.Fatalf("user_data ip/ua = %v, want the raw forwarded values", userData)
	}
}

// --- Retry: one retry, same event_id, 4xx never retried. ----------

// flakyMeta fails the first failFirst requests with 500, then
// answers 200. It records every body it receives.
type flakyMeta struct {
	t         *testing.T
	mu        sync.Mutex
	hits      int
	failFirst int
	bodies    []map[string]any
}

func (m *flakyMeta) handler(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hits++
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	m.bodies = append(m.bodies, body)
	if m.hits <= m.failFirst {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": "boom"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"id": "123"}`))
}

func TestSendCAPIEventRetriesOnceWithSameEventID(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	srv.Cfg.Environment = "development"
	meta := &flakyMeta{t: t, failFirst: 1}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	srv.Cfg.MetaPixelID = "666666666666666"
	srv.Cfg.MetaCAPIToken = "tok123"

	aggregateID := "55555555-5555-5555-5555-555555555555"
	eventID := tracking.EventID("order.completed", aggregateID)
	body := map[string]any{
		"event_id": eventID, "type": "order.completed", "aggregate": "order",
		"aggregate_id": aggregateID, "user_id": uuid.New().String(),
		"payload":     map[string]any{"total": 0, "currency": "USD"},
		"occurred_at": time.Now().UTC().Format(time.RFC3339), "consent": true,
	}
	rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("ingest: status %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	meta.mu.Lock()
	defer meta.mu.Unlock()
	if meta.hits != 2 {
		t.Fatalf("meta hits = %d, want 2 (one retry after the 500)", meta.hits)
	}
	// Both attempts carry the SAME event_id — the retry cannot
	// double-count (Meta dedupes identical event_id + event_name).
	for i, b := range meta.bodies {
		data, _ := b["data"].([]any)
		ev, _ := data[0].(map[string]any)
		if ev["event_id"] != eventID {
			t.Fatalf("attempt %d event_id = %v, want %s", i, ev["event_id"], eventID)
		}
	}
	rows, _ := store.ListActivity(context.Background(), ActivityFilter{})
	capi := capiOutcome(t, rows[0])
	if capi["status"] != "sent" {
		t.Fatalf("metadata capi = %v, want status sent after the retry", rows[0].Metadata["capi"])
	}
}

func TestSendCAPIEventNeverRetries4xx(t *testing.T) {
	// A 400 is a payload problem, not a network problem — it must
	// not be retried.
	srv := newTestServer(newFakeStore())
	srv.Cfg.Environment = "development"
	mux := http.NewServeMux()
	var hits int
	var mu sync.Mutex
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": {"message": "Invalid parameter"}}`))
	})
	metaSrv := httptest.NewServer(mux)
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	cfg := metaConfig{PixelID: "666666666666666", AccessToken: "tok123"}
	payload := buildCapiPayload(capiEventInput{
		EventName: "Purchase", EventID: tracking.EventID("order.completed", "66666666-6666-6666-6666-666666666666"),
		EventTimeUnix: time.Now().Unix(),
	})
	status, err := srv.sendCAPIEvent(context.Background(), cfg, payload)
	if err == nil || status != http.StatusBadRequest {
		t.Fatalf("sendCAPIEvent = (%d, %v), want (400, error)", status, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Fatalf("meta hits = %d, want 1 (no retry on a 4xx)", hits)
	}
}

// --- test_event_code gating -----------------------------------------

func TestTestEventCodeOnlyNonProduction(t *testing.T) {
	// Production: the configured test code must NOT be sent.
	store := newFakeStore()
	srv := newTestServer(store) // Environment defaults to production
	meta := &stubMeta{t: t}
	metaSrv := httptest.NewServer(http.HandlerFunc(meta.handler))
	defer metaSrv.Close()
	srv.Cfg.MetaGraphBaseURL = metaSrv.URL
	srv.Cfg.MetaPixelID = "666666666666666"
	srv.Cfg.MetaCAPIToken = "tok123"
	srv.Cfg.MetaTestEventCode = "TEST-PROD"
	body := map[string]any{
		"event_id": uuid.New().String(), "type": "order.completed", "aggregate": "order",
		"aggregate_id": uuid.New().String(), "user_id": uuid.New().String(),
		"payload":     map[string]any{"total": 0, "currency": "USD"},
		"occurred_at": time.Now().UTC().Format(time.RFC3339), "consent": true,
	}
	rec := doReq(t, srv, "POST", "/api/v1/platform/events", body, internalHeaders())
	if rec.Code != http.StatusCreated {
		t.Fatalf("ingest: status %d, want 201", rec.Code)
	}
	meta.mu.Lock()
	defer meta.mu.Unlock()
	if _, ok := meta.bodies[0]["test_event_code"]; ok {
		t.Fatalf("test_event_code present in production = %v, want it absent", meta.bodies[0]["test_event_code"])
	}
}

// --- Admin-save validation ------------------------------------------

func TestSettingsRejectsInvalidTrackingValues(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	put := func(settings []map[string]any) int {
		body := map[string]any{"settings": settings}
		return doReq(t, srv, "PUT", "/api/v1/platform/admin/settings", body, authHeaders(adminToken(t))).Code
	}
	// A short pixel ID in the list.
	if code := put([]map[string]any{{"key": "meta_pixels", "value": `[{"pixel_id":"123","capi_access_token":"tok","label":"Main","enabled":true}]`}}); code != http.StatusBadRequest {
		t.Fatalf("short pixel_id in meta_pixels: status %d, want 400", code)
	}
	// A malformed meta_pixels value.
	if code := put([]map[string]any{{"key": "meta_pixels", "value": `{not json`}}); code != http.StatusBadRequest {
		t.Fatalf("malformed meta_pixels: status %d, want 400", code)
	}
	// A short legacy pixel ID.
	if code := put([]map[string]any{{"key": "meta_pixel_id", "value": "pix123"}}); code != http.StatusBadRequest {
		t.Fatalf("short meta_pixel_id: status %d, want 400", code)
	}
	// A malformed publisher ID.
	if code := put([]map[string]any{{"key": "adsense_publisher_id", "value": "pub-123"}}); code != http.StatusBadRequest {
		t.Fatalf("malformed publisher id: status %d, want 400", code)
	}
	// A placeholder slot ID.
	if code := put([]map[string]any{{"key": "adsense_slot_blog_list", "value": "0000000000"}}); code != http.StatusBadRequest {
		t.Fatalf("placeholder slot id: status %d, want 400", code)
	}
	// A malformed slot ID.
	if code := put([]map[string]any{{"key": "adsense_slot_blog_post", "value": "abc123"}}); code != http.StatusBadRequest {
		t.Fatalf("malformed slot id: status %d, want 400", code)
	}
	// The valid values are all accepted.
	if code := put([]map[string]any{
		{"key": "meta_pixels", "value": `[{"pixel_id":"123456789012345","capi_access_token":"tok","label":"Main","enabled":true}]`},
		{"key": "adsense_publisher_id", "value": "ca-pub-1234567890123456"},
		{"key": "adsense_slot_blog_list", "value": "9876543210"},
		{"key": "adsense_slot_blog_post", "value": "8765432109"},
	}); code != http.StatusOK {
		t.Fatalf("valid tracking values: status %d, want 200", code)
	}
	// Clearing a key (empty value) is still accepted.
	if code := put([]map[string]any{{"key": "meta_pixel_id", "value": ""}}); code != http.StatusOK {
		t.Fatalf("clearing meta_pixel_id: status %d, want 200", code)
	}
}

// --- Public AdSense slots -------------------------------------------

func TestPublicAdSenseSlots(t *testing.T) {
	store := newFakeStore()
	srv := newTestServer(store)
	// Valid slots are returned; a placeholder slot is never returned.
	if _, err := store.UpsertSettings(context.Background(), []SettingInput{
		{Key: "adsense_publisher_id", Value: "ca-pub-1234567890123456"},
		{Key: "adsense_enabled", Value: "true"},
		{Key: "adsense_slot_blog_list", Value: "9876543210"},
		{Key: "adsense_slot_blog_post", Value: "0000000000"},
	}); err != nil {
		t.Fatalf("seed adsense settings: %v", err)
	}
	_, out, _ := getPublicAdSense(t, srv)
	if out.PublisherID != "ca-pub-1234567890123456" || !out.Enabled {
		t.Fatalf("public adsense = %+v, want the id + enabled true", out)
	}
	if out.SlotBlogList != "9876543210" {
		t.Fatalf("slot_blog_list = %q, want 9876543210", out.SlotBlogList)
	}
	if out.SlotBlogPost != "" {
		t.Fatalf("slot_blog_post = %q, want \"\" (a placeholder is never returned)", out.SlotBlogPost)
	}
	// Neither slot set: both are empty.
	store2 := newFakeStore()
	srv2 := newTestServer(store2)
	if _, err := store2.UpsertSettings(context.Background(), []SettingInput{
		{Key: "adsense_publisher_id", Value: "ca-pub-1234567890123456"},
		{Key: "adsense_enabled", Value: "true"},
	}); err != nil {
		t.Fatalf("seed adsense settings: %v", err)
	}
	_, out2, _ := getPublicAdSense(t, srv2)
	if out2.SlotBlogList != "" || out2.SlotBlogPost != "" {
		t.Fatalf("public adsense slots = %+v, want both empty", out2)
	}
}

// --- Invalid pixel IDs never reach the browser (public list) --------

func TestPublicPixelIDsDropsInvalidIDs(t *testing.T) {
	store := newFakeStore()
	// A list with one valid and one invalid ID: only the valid one
	// is served.
	setMetaPixels(t, store, `[{"pixel_id":"123456789012345","capi_access_token":"tokA","label":"A","enabled":true},{"pixel_id":"123","capi_access_token":"tokB","label":"B","enabled":true}]`)
	srv := newTestServer(store)
	_, out, _ := getPublicPixels(t, srv)
	if len(out.PixelIDs) != 1 || out.PixelIDs[0] != "123456789012345" {
		t.Fatalf("public pixel_ids = %v, want only the valid ID [123456789012345]", out.PixelIDs)
	}
	// The invalid-ID entry does not make the list fall back to the
	// legacy key (the saved list is authoritative).
}
