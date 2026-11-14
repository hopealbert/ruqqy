// Handler tests for the commerce service (Phase 4).
//
// Checkout, pricing and admin handlers run against an in-memory fake
// Store, a fake CatalogueClient and a fake LearningClient and the
// real HTTP stack (Server.Handler), so no database is needed. Store
// behaviour itself is covered by pgstore_test.go against local
// Postgres.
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
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/auth"
	"github.com/hopealbert/ruqqy/shared/tracking"
)

const testJWTSecret = "test-secret"

// --- Fake store -------------------------------------------------------
// Implements Store with the same observable rules as pgStore:
// uppercased codes, guarded redemption increments, idempotency keys
// scoped per user, cursor pagination newest first.

type fakeStore struct {
	mu        sync.Mutex
	seq       int
	currency  string
	discounts map[string]*DiscountCode // by uppercased code
	byID      map[string]*DiscountCode // by id
	orders    []*Order
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		currency:  "USD",
		discounts: make(map[string]*DiscountCode),
		byID:      make(map[string]*DiscountCode),
		orders:    []*Order{},
	}
}

func (f *fakeStore) nextTime() time.Time {
	f.seq++
	return time.Now().Add(time.Duration(f.seq) * time.Second)
}

func (f *fakeStore) GetCurrency(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.currency, nil
}

func (f *fakeStore) ListActiveDiscounts(ctx context.Context, programmeID uuid.UUID) ([]*DiscountCode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*DiscountCode{}
	for _, d := range f.discounts {
		if !d.Active {
			continue
		}
		if d.ProgrammeID != nil && *d.ProgrammeID != programmeID {
			continue
		}
		if d.ExpiresAt != nil && d.ExpiresAt.Before(time.Now()) {
			continue
		}
		if d.MaxRedemptions != nil && d.RedeemedCount >= *d.MaxRedemptions {
			continue
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (f *fakeStore) GetDiscountByCode(ctx context.Context, code string) (*DiscountCode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.discounts[code]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (f *fakeStore) GetDiscountByID(ctx context.Context, id uuid.UUID) (*DiscountCode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.byID[id.String()]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (f *fakeStore) ListDiscounts(ctx context.Context, cursor string, limit int) ([]*DiscountCode, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	all := make([]*DiscountCode, 0, len(f.byID))
	for _, d := range f.byID {
		all = append(all, d)
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].CreatedAt.Equal(all[j].CreatedAt) {
			return all[i].CreatedAt.After(all[j].CreatedAt)
		}
		return all[i].ID.String() > all[j].ID.String()
	})
	return paginateDiscounts(all, cursor, limit), nextCursorDiscounts(all, cursor, limit), nil
}

func paginateDiscounts(all []*DiscountCode, cursor string, limit int) []*DiscountCode {
	page, _ := pageDiscounts(all, cursor, limit)
	return page
}

func nextCursorDiscounts(all []*DiscountCode, cursor string, limit int) string {
	_, next := pageDiscounts(all, cursor, limit)
	return next
}

func pageDiscounts(all []*DiscountCode, cursor string, limit int) ([]*DiscountCode, string) {
	start := 0
	if cursor != "" {
		if t, id, err := DecodeCursor(cursor); err == nil {
			for i, d := range all {
				if d.CreatedAt.Before(t) || (d.CreatedAt.Equal(t) && d.ID.String() < id) {
					start = i
					break
				}
				start = i + 1
			}
		}
	}
	end := start + limit
	next := ""
	if end < len(all) {
		last := all[end-1]
		next = EncodeCursor(last.CreatedAt, last.ID.String())
	}
	if end > len(all) {
		end = len(all)
	}
	if start > len(all) {
		start = len(all)
	}
	return all[start:end], next
}

func (f *fakeStore) CreateDiscount(ctx context.Context, in DiscountCreateRequest) (*DiscountCode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, dup := f.discounts[in.Code]; dup {
		return nil, ErrConflict
	}
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	d := &DiscountCode{
		ID: uuid.New(), Code: in.Code, Type: in.Type, Value: in.Value,
		ProgrammeID: in.ProgrammeID, Active: active, ExpiresAt: in.ExpiresAt,
		MaxRedemptions: in.MaxRedemptions, RedeemedCount: 0, CreatedAt: f.nextTime(),
	}
	f.discounts[d.Code] = d
	f.byID[d.ID.String()] = d
	return d, nil
}

func (f *fakeStore) UpdateDiscount(ctx context.Context, id uuid.UUID, in DiscountUpdateRequest) (*DiscountCode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.byID[id.String()]
	if !ok {
		return nil, ErrNotFound
	}
	if in.Code != nil {
		if other, dup := f.discounts[*in.Code]; dup && other.ID != id {
			return nil, ErrConflict
		}
		delete(f.discounts, d.Code)
		d.Code = *in.Code
		f.discounts[d.Code] = d
	}
	if in.Type != nil {
		d.Type = *in.Type
	}
	if in.Value != nil {
		d.Value = *in.Value
	}
	if in.ProgrammeID != nil {
		d.ProgrammeID = in.ProgrammeID
	}
	if in.Active != nil {
		d.Active = *in.Active
	}
	if in.ExpiresAt != nil {
		d.ExpiresAt = in.ExpiresAt
	}
	if in.MaxRedemptions != nil {
		d.MaxRedemptions = in.MaxRedemptions
	}
	return d, nil
}

func (f *fakeStore) DeactivateDiscount(ctx context.Context, id uuid.UUID) (*DiscountCode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.byID[id.String()]
	if !ok {
		return nil, ErrNotFound
	}
	d.Active = false
	return d, nil
}

func (f *fakeStore) CreateOrder(ctx context.Context, in CreateOrderInput) (*Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if in.IdempotencyKey != nil {
		for _, o := range f.orders {
			if o.UserID == in.UserID && o.IdempotencyKey != nil && *o.IdempotencyKey == *in.IdempotencyKey {
				return nil, ErrConflict
			}
		}
	}
	if in.DiscountCodeID != nil {
		d, ok := f.byID[in.DiscountCodeID.String()]
		if !ok {
			return nil, ErrNotFound
		}
		if d.MaxRedemptions != nil && d.RedeemedCount >= *d.MaxRedemptions {
			return nil, ErrDiscountExhausted
		}
		d.RedeemedCount++
	}
	o := &Order{
		ID:     in.UserID, // replaced below; ID must be unique per order
		UserID: in.UserID, ProgrammeID: in.ProgrammeID, Subtotal: in.Subtotal,
		DiscountCodeID: in.DiscountCodeID, DiscountAmount: in.DiscountAmount,
		Total: in.Total, Currency: in.Currency, Status: "COMPLETED",
		IdempotencyKey: in.IdempotencyKey, CreatedAt: f.nextTime(),
	}
	o.ID = uuid.New()
	f.orders = append(f.orders, o)
	return o, nil
}

func (f *fakeStore) GetOrderByIdempotencyKey(ctx context.Context, userID uuid.UUID, key string) (*Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.orders {
		if o.UserID == userID && o.IdempotencyKey != nil && *o.IdempotencyKey == key {
			return o, nil
		}
	}
	return nil, ErrNotFound
}

func (f *fakeStore) GetCompletedOrder(ctx context.Context, userID, programmeID uuid.UUID) (*Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var best *Order
	for _, o := range f.orders {
		if o.UserID == userID && o.ProgrammeID == programmeID && o.Status == "COMPLETED" {
			if best == nil || o.CreatedAt.After(best.CreatedAt) {
				best = o
			}
		}
	}
	if best == nil {
		return nil, ErrNotFound
	}
	return best, nil
}

func (f *fakeStore) ListOrders(ctx context.Context, cursor string, limit int) ([]*Order, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	all := make([]*Order, len(f.orders))
	copy(all, f.orders)
	sort.Slice(all, func(i, j int) bool {
		if !all[i].CreatedAt.Equal(all[j].CreatedAt) {
			return all[i].CreatedAt.After(all[j].CreatedAt)
		}
		return all[i].ID.String() > all[j].ID.String()
	})
	start := 0
	if cursor != "" {
		if t, id, err := DecodeCursor(cursor); err == nil {
			for i, o := range all {
				if o.CreatedAt.Before(t) || (o.CreatedAt.Equal(t) && o.ID.String() < id) {
					start = i
					break
				}
				start = i + 1
			}
		}
	}
	end := start + limit
	next := ""
	if end < len(all) {
		last := all[end-1]
		next = EncodeCursor(last.CreatedAt, last.ID.String())
	}
	if end > len(all) {
		end = len(all)
	}
	if start > len(all) {
		start = len(all)
	}
	return all[start:end], next, nil
}

func (f *fakeStore) Ping(ctx context.Context) error { return nil }

// --- Fake catalogue ---------------------------------------------------

type fakeCatalogue struct {
	mu         sync.Mutex
	programmes map[string]*ProgrammeRef // by slug
}

func newFakeCatalogue() *fakeCatalogue {
	return &fakeCatalogue{programmes: make(map[string]*ProgrammeRef)}
}

func (c *fakeCatalogue) add(slug string, price float64, published bool) *ProgrammeRef {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := &ProgrammeRef{ID: uuid.New(), Slug: slug, Title: slug, Price: price, Published: published}
	c.programmes[slug] = p
	return p
}

func (c *fakeCatalogue) GetProgramme(ctx context.Context, slug string) (*ProgrammeRef, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.programmes[slug]
	if !ok {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	return p, nil
}

// --- Fake learning ----------------------------------------------------

type fakeLearning struct {
	mu          sync.Mutex
	enrolments  map[string]map[string]bool // userID -> programmeID -> enrolled
	failList    bool
	failCreate  bool
	createCalls int
}

func newFakeLearning() *fakeLearning {
	return &fakeLearning{enrolments: make(map[string]map[string]bool)}
}

func (l *fakeLearning) enrol(userID, programmeID uuid.UUID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	m, ok := l.enrolments[userID.String()]
	if !ok {
		m = make(map[string]bool)
		l.enrolments[userID.String()] = m
	}
	m[programmeID.String()] = true
}

func (l *fakeLearning) ListEnrolments(ctx context.Context, userID uuid.UUID) ([]*LearningEnrolment, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failList {
		return nil, &LearningError{Status: http.StatusServiceUnavailable, Message: "learning unavailable"}
	}
	out := []*LearningEnrolment{}
	for progID := range l.enrolments[userID.String()] {
		pid, _ := uuid.Parse(progID)
		out = append(out, &LearningEnrolment{ID: uuid.New(), UserID: userID, ProgrammeID: pid, ProgrammeSlug: "slug", CreatedAt: time.Now()})
	}
	return out, nil
}

func (l *fakeLearning) CreateEnrolment(ctx context.Context, userID, programmeID, orderID uuid.UUID) (*LearningEnrolment, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.createCalls++
	if l.failCreate {
		return nil, &LearningError{Status: http.StatusServiceUnavailable, Message: "learning unavailable"}
	}
	m, ok := l.enrolments[userID.String()]
	if !ok {
		m = make(map[string]bool)
		l.enrolments[userID.String()] = m
	}
	m[programmeID.String()] = true
	return &LearningEnrolment{ID: uuid.New(), UserID: userID, ProgrammeID: programmeID, ProgrammeSlug: "slug", OrderID: &orderID, CreatedAt: time.Now()}, nil
}

// --- Test harness -----------------------------------------------------

type testServer struct {
	srv   *Server
	st    *fakeStore
	cat   *fakeCatalogue
	learn *fakeLearning
}

func newTestServer() *testServer {
	st := newFakeStore()
	cat := newFakeCatalogue()
	learn := newFakeLearning()
	srv := &Server{
		Store:     st,
		Catalogue: cat,
		Learning:  learn,
		Cfg:       Config{JWTSecret: testJWTSecret},
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return &testServer{srv: srv, st: st, cat: cat, learn: learn}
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

func tokenFor(t *testing.T, userID uuid.UUID, role string, grants []auth.Grant) string {
	t.Helper()
	tok, err := auth.SignHS256(auth.Claims{
		Sub: userID.String(), Role: role, Staff: len(grants) > 0 || role == "ADMIN",
		Grants: grants, Exp: time.Now().Add(time.Hour).Unix(),
	}, testJWTSecret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return tok
}

func authHeaders(t *testing.T, userID uuid.UUID, role string, grants []auth.Grant) map[string]string {
	return map[string]string{"Authorization": "Bearer " + tokenFor(t, userID, role, grants)}
}

type envelope struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Details json.RawMessage `json:"details"`
	} `json:"error"`
	NextCursor *string `json:"next_cursor"`
}

func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return env
}

func seedDiscount(t *testing.T, st *fakeStore, code, typ string, value float64, progID *uuid.UUID, active bool, expiresAt *time.Time, maxRed *int) *DiscountCode {
	t.Helper()
	d, err := st.CreateDiscount(context.Background(), DiscountCreateRequest{
		Code: code, Type: typ, Value: value, ProgrammeID: progID,
		Active: &active, ExpiresAt: expiresAt, MaxRedemptions: maxRed,
	})
	if err != nil {
		t.Fatalf("seed discount %s: %v", code, err)
	}
	return d
}

func intPtr(n int) *int { return &n }

// --- Discount validation matrix ---------------------------------------

func TestValidateDiscountMatrix(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	prog := ts.cat.add("go-backend-development", 100, true)
	other := ts.cat.add("other-programme", 50, true)

	expired := time.Now().Add(-time.Hour)
	seedDiscount(t, ts.st, "PERCENT25", "PERCENT", 25, nil, true, nil, nil)
	seedDiscount(t, ts.st, "FIXED30", "FIXED", 30, nil, true, nil, nil)
	seedDiscount(t, ts.st, "FIXED150", "FIXED", 150, nil, true, nil, nil)
	seedDiscount(t, ts.st, "WRONGPROG", "PERCENT", 10, &other.ID, true, nil, nil)
	seedDiscount(t, ts.st, "INACTIVE", "PERCENT", 10, nil, false, nil, nil)
	seedDiscount(t, ts.st, "EXPIRED", "PERCENT", 10, nil, true, &expired, nil)
	seedDiscount(t, ts.st, "MAXED", "PERCENT", 10, nil, true, nil, intPtr(1))
	// Redeem MAXED once directly so it is at its limit.
	ts.st.discounts["MAXED"].RedeemedCount = 1
	seedDiscount(t, ts.st, "SCOPED", "PERCENT", 50, &prog.ID, true, nil, nil)

	cases := []struct {
		name     string
		slug     string
		code     string
		valid    bool
		discount float64
		total    float64
		message  string
	}{
		{"unknown code", "go-backend-development", "NOPE", false, 0, 100, "That discount code is not recognised."},
		{"wrong programme", "go-backend-development", "WRONGPROG", false, 0, 100, "That discount code is only valid for a different programme."},
		{"inactive", "go-backend-development", "INACTIVE", false, 0, 100, "That discount code is no longer active."},
		{"expired", "go-backend-development", "EXPIRED", false, 0, 100, "That discount code has expired."},
		{"max redemptions", "go-backend-development", "MAXED", false, 0, 100, "That discount code has reached its redemption limit."},
		{"empty code", "go-backend-development", "", false, 0, 100, "Enter a discount code."},
		{"valid PERCENT", "go-backend-development", "PERCENT25", true, 25, 75, ""},
		{"valid FIXED", "go-backend-development", "FIXED30", true, 30, 70, ""},
		{"FIXED capped at subtotal", "go-backend-development", "FIXED150", true, 100, 0, ""},
		{"scoped code on its programme", "go-backend-development", "SCOPED", true, 50, 50, ""},
		{"lowercase code accepted", "go-backend-development", "percent25", true, 25, 75, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doReq(t, ts.srv, "POST", "/api/v1/commerce/checkout/validate",
				CheckoutValidateRequest{ProgrammeSlug: tc.slug, Code: tc.code},
				authHeaders(t, userID, "USER", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
			}
			var resp CheckoutValidateResponse
			if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &resp); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if resp.Valid != tc.valid {
				t.Errorf("valid = %v, want %v (message %q)", resp.Valid, tc.valid, resp.Message)
			}
			if resp.DiscountAmount != tc.discount {
				t.Errorf("discount_amount = %v, want %v", resp.DiscountAmount, tc.discount)
			}
			if resp.Total != tc.total {
				t.Errorf("total = %v, want %v", resp.Total, tc.total)
			}
			if resp.Message != tc.message {
				t.Errorf("message = %q, want %q", resp.Message, tc.message)
			}
			if resp.Currency != "USD" {
				t.Errorf("currency = %q, want USD", resp.Currency)
			}
		})
	}

	// Unknown programme is 404.
	rec := doReq(t, ts.srv, "POST", "/api/v1/commerce/checkout/validate",
		CheckoutValidateRequest{ProgrammeSlug: "nope", Code: "PERCENT25"},
		authHeaders(t, userID, "USER", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown programme status = %d, want 404", rec.Code)
	}
	// Unauthenticated is 401.
	rec = doReq(t, ts.srv, "POST", "/api/v1/commerce/checkout/validate",
		CheckoutValidateRequest{ProgrammeSlug: "go-backend-development", Code: "PERCENT25"}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated status = %d, want 401", rec.Code)
	}
}

func TestValidateRounding(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	ts.cat.add("odd-price", 19.99, true)
	seedDiscount(t, ts.st, "P33", "PERCENT", 33, nil, true, nil, nil)
	rec := doReq(t, ts.srv, "POST", "/api/v1/commerce/checkout/validate",
		CheckoutValidateRequest{ProgrammeSlug: "odd-price", Code: "P33"},
		authHeaders(t, userID, "USER", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var resp CheckoutValidateResponse
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// 19.99 * 33 / 100 = 6.5967 → 6.60; total 19.99 - 6.60 = 13.39.
	if resp.DiscountAmount != 6.60 {
		t.Errorf("discount_amount = %v, want 6.60", resp.DiscountAmount)
	}
	if resp.Total != 13.39 {
		t.Errorf("total = %v, want 13.39", resp.Total)
	}
}

// --- Pricing ----------------------------------------------------------

func TestGetPricing(t *testing.T) {
	ts := newTestServer()
	prog := ts.cat.add("go-backend-development", 120, true)
	ts.cat.add("unpublished", 50, false)
	other := ts.cat.add("other", 10, true)
	seedDiscount(t, ts.st, "GLOBAL10", "PERCENT", 10, nil, true, nil, nil)
	seedDiscount(t, ts.st, "SCOPED20", "PERCENT", 20, &prog.ID, true, nil, nil)
	seedDiscount(t, ts.st, "OTHERONLY", "PERCENT", 5, &other.ID, true, nil, nil)
	seedDiscount(t, ts.st, "OFF", "PERCENT", 5, nil, false, nil, nil)
	expired := time.Now().Add(-time.Hour)
	seedDiscount(t, ts.st, "OLD", "PERCENT", 5, nil, true, &expired, nil)

	rec := doReq(t, ts.srv, "GET", "/api/v1/commerce/programmes/go-backend-development/pricing", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var pricing Pricing
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &pricing); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if pricing.Price != 120 || pricing.Currency != "USD" || pricing.ProgrammeSlug != "go-backend-development" {
		t.Errorf("pricing = %+v, want price 120 USD go-backend-development", pricing)
	}
	if len(pricing.ActiveDiscounts) != 2 {
		t.Fatalf("active_discounts = %d, want 2 (GLOBAL10 + SCOPED20)", len(pricing.ActiveDiscounts))
	}
	codes := map[string]bool{}
	for _, d := range pricing.ActiveDiscounts {
		codes[d.Code] = true
	}
	if !codes["GLOBAL10"] || !codes["SCOPED20"] {
		t.Errorf("active_discounts codes = %v, want GLOBAL10 + SCOPED20", codes)
	}

	// Currency default: no pricing_settings row → USD.
	ts.st.currency = ""
	rec = doReq(t, ts.srv, "GET", "/api/v1/commerce/programmes/go-backend-development/pricing", nil, nil)
	var p2 Pricing
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &p2); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if p2.Currency != "USD" {
		t.Errorf("currency with no setting = %q, want USD", p2.Currency)
	}
	// Stored currency wins.
	ts.st.currency = "EUR"
	rec = doReq(t, ts.srv, "GET", "/api/v1/commerce/programmes/go-backend-development/pricing", nil, nil)
	var p3 Pricing
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &p3); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if p3.Currency != "EUR" {
		t.Errorf("currency = %q, want EUR", p3.Currency)
	}

	// Unknown / unpublished programmes are 404.
	for _, slug := range []string{"nope", "unpublished"} {
		rec = doReq(t, ts.srv, "GET", "/api/v1/commerce/programmes/"+slug+"/pricing", nil, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("slug %s status = %d, want 404", slug, rec.Code)
		}
	}
}

// --- Checkout completion ----------------------------------------------

type completeData struct {
	Order
	AlreadyEnrolled bool   `json:"already_enrolled"`
	EventID         string `json:"event_id,omitempty"`
}

func doComplete(t *testing.T, ts *testServer, userID uuid.UUID, body CheckoutCompleteRequest, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	h := authHeaders(t, userID, "USER", nil)
	for k, v := range headers {
		h[k] = v
	}
	return doReq(t, ts.srv, "POST", "/api/v1/commerce/checkout/complete", body, h)
}

func TestCompleteFreeCheckout(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	ts.cat.add("free-prog", 0, true)
	rec := doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "free-prog"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", rec.Code, rec.Body.String())
	}
	var data completeData
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if data.Status != "COMPLETED" || data.Total != 0 || data.AlreadyEnrolled {
		t.Errorf("order = %+v, want COMPLETED total 0 already_enrolled=false", data)
	}
	// The response carries the deterministic CAPI event_id for this
	// purchase — the SAME event_id the browser must fire, so Meta
	// deduplicates the pair.
	if want := tracking.EventID("order.completed", data.ID.String()); data.EventID != want {
		t.Errorf("event_id = %q, want the deterministic %s", data.EventID, want)
	}
	if len(ts.st.orders) != 1 {
		t.Fatalf("orders = %d, want 1", len(ts.st.orders))
	}
	if _, ok := ts.learn.enrolments[userID.String()]; !ok {
		t.Error("learning enrolment was not created")
	}
	if ts.learn.createCalls != 1 {
		t.Errorf("learning CreateEnrolment calls = %d, want 1", ts.learn.createCalls)
	}
}

func TestCompleteFreeWithDiscount(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	prog := ts.cat.add("go-backend-development", 100, true)
	_ = prog
	d := seedDiscount(t, ts.st, "FREE100", "FIXED", 100, nil, true, nil, nil)
	rec := doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "go-backend-development", DiscountCode: "free100"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", rec.Code, rec.Body.String())
	}
	var data completeData
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if data.Total != 0 || data.DiscountAmount != 100 || data.DiscountCodeID == nil || *data.DiscountCodeID != d.ID {
		t.Errorf("order = %+v, want total 0 discount 100 code %s", data, d.ID)
	}
	if ts.st.discounts["FREE100"].RedeemedCount != 1 {
		t.Errorf("redeemed_count = %d, want 1", ts.st.discounts["FREE100"].RedeemedCount)
	}
}

func TestCompleteIdempotent(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	ts.cat.add("free-prog", 0, true)
	headers := map[string]string{"Idempotency-Key": "header-key"}
	body := CheckoutCompleteRequest{ProgrammeSlug: "free-prog", IdempotencyKey: "body-key"}
	rec := doComplete(t, ts, userID, body, headers)
	if rec.Code != http.StatusCreated {
		t.Fatalf("first status = %d, body %s", rec.Code, rec.Body.String())
	}
	var first completeData
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &first); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// Header is canonical: the stored key must be the header key.
	if first.IdempotencyKey == nil || *first.IdempotencyKey != "header-key" {
		t.Errorf("stored idempotency_key = %v, want header-key", first.IdempotencyKey)
	}
	// Repeat with the same header key (different body key): same order, 200.
	rec = doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "free-prog", IdempotencyKey: "other-body-key"}, headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("repeat status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var second completeData
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &second); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("repeat order id = %s, want %s", second.ID, first.ID)
	}
	if !second.AlreadyEnrolled {
		t.Error("repeat must set already_enrolled=true")
	}
	// The replay carries the SAME deterministic event_id (the
	// browser still needs it to fire the Purchase for this order).
	if want := tracking.EventID("order.completed", first.ID.String()); first.EventID != want || second.EventID != want {
		t.Errorf("event_id first=%q second=%q, want the deterministic %s", first.EventID, second.EventID, want)
	}
	if len(ts.st.orders) != 1 {
		t.Errorf("orders = %d, want 1 after repeat", len(ts.st.orders))
	}
	// Enrolment retried but not duplicated: still one enrolment.
	if ts.learn.createCalls != 2 {
		t.Errorf("learning CreateEnrolment calls = %d, want 2 (initial + retry)", ts.learn.createCalls)
	}
}

func TestCompleteAlreadyEnrolled(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	prog := ts.cat.add("go-backend-development", 0, true)
	// Enrolled via learning, no commerce order: no new order.
	ts.learn.enrol(userID, prog.ID)
	rec := doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "go-backend-development"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var data completeData
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !data.AlreadyEnrolled {
		t.Error("already_enrolled must be true")
	}
	if len(ts.st.orders) != 0 {
		t.Errorf("orders = %d, want 0 (no new order)", len(ts.st.orders))
	}
}

func TestCompletePaidRefused(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	ts.cat.add("go-backend-development", 100, true)
	rec := doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "go-backend-development"}, nil)
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402; body %s", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env.Error == nil || env.Error.Message != PaymentNotEnabledMessage {
		t.Errorf("error message = %v, want the seam message", env.Error)
	}
	if len(ts.st.orders) != 0 {
		t.Errorf("orders = %d, want 0 (no order persisted on 402)", len(ts.st.orders))
	}
}

func TestCompleteInvalidCode(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	ts.cat.add("go-backend-development", 100, true)
	rec := doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "go-backend-development", DiscountCode: "NOPE"}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body %s", rec.Code, rec.Body.String())
	}
	if len(ts.st.orders) != 0 {
		t.Errorf("orders = %d, want 0", len(ts.st.orders))
	}
}

func TestCompleteLearningFailures(t *testing.T) {
	// Learning unreachable during the already-enrolled check: 503,
	// fail closed, no order.
	ts := newTestServer()
	userID := uuid.New()
	ts.cat.add("free-prog", 0, true)
	ts.learn.failList = true
	rec := doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "free-prog"}, nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("failList status = %d, want 503; body %s", rec.Code, rec.Body.String())
	}
	if len(ts.st.orders) != 0 {
		t.Errorf("orders = %d, want 0 on fail-closed 503", len(ts.st.orders))
	}

	// Enrolment creation fails after the order: 502 with the order
	// id, order still exists; retrying with the same key succeeds.
	ts.learn.failList = false
	ts.learn.failCreate = true
	rec = doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "free-prog", IdempotencyKey: "k1"}, nil)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("failCreate status = %d, want 502; body %s", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env.Error == nil {
		t.Fatal("502 must carry an error envelope")
	}
	var details map[string]string
	if err := json.Unmarshal(env.Error.Details, &details); err != nil {
		t.Fatalf("decode details: %v", err)
	}
	orderID, ok := details["order_id"]
	if !ok || orderID == "" {
		t.Errorf("502 details = %v, want order_id", details)
	}
	if len(ts.st.orders) != 1 {
		t.Fatalf("orders = %d, want 1 (order persists through 502)", len(ts.st.orders))
	}
	if ts.st.orders[0].ID.String() != orderID {
		t.Errorf("502 order_id = %s, want %s", orderID, ts.st.orders[0].ID)
	}
	ts.learn.failCreate = false
	rec = doComplete(t, ts, userID, CheckoutCompleteRequest{ProgrammeSlug: "free-prog", IdempotencyKey: "k1"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("retry status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var data completeData
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if data.ID.String() != orderID {
		t.Errorf("retry order id = %s, want %s", data.ID, orderID)
	}
	if len(ts.st.orders) != 1 {
		t.Errorf("orders = %d, want 1 after retry", len(ts.st.orders))
	}
}

// --- Admin ------------------------------------------------------------

func TestAdminAuth(t *testing.T) {
	ts := newTestServer()
	userID := uuid.New()
	adminID := uuid.New()
	staffNoGrant := uuid.New()
	staffPricing := uuid.New()

	cases := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"no token", nil, http.StatusUnauthorized},
		{"plain user", authHeaders(t, userID, "USER", nil), http.StatusForbidden},
		{"staff without MANAGE_PRICING", authHeaders(t, staffNoGrant, "USER", []auth.Grant{{Permission: "MANAGE_COURSES"}}), http.StatusForbidden},
		{"staff with MANAGE_PRICING", authHeaders(t, staffPricing, "USER", []auth.Grant{{Permission: "MANAGE_PRICING"}}), http.StatusOK},
		{"admin", authHeaders(t, adminID, "ADMIN", nil), http.StatusOK},
	}
	for ci, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, path := range []string{"/api/v1/commerce/admin/orders", "/api/v1/commerce/admin/discounts"} {
				rec := doReq(t, ts.srv, "GET", path, nil, tc.headers)
				if rec.Code != tc.want {
					t.Errorf("GET %s status = %d, want %d; body %s", path, rec.Code, tc.want, rec.Body.String())
				}
			}
			// Unique code per case: an allowed POST creates the code,
			// so a later allowed case must not collide with it.
			rec := doReq(t, ts.srv, "POST", "/api/v1/commerce/admin/discounts",
				DiscountCreateRequest{Code: "AUTH" + string(rune('A'+ci)), Type: "PERCENT", Value: 10}, tc.headers)
			if rec.Code != tc.want && !(tc.want == http.StatusOK && rec.Code == http.StatusCreated) {
				t.Errorf("POST discounts status = %d, want %d; body %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestAdminDiscountCRUD(t *testing.T) {
	ts := newTestServer()
	adminID := uuid.New()
	h := authHeaders(t, adminID, "ADMIN", nil)

	// Create: lowercase code is stored uppercased.
	rec := doReq(t, ts.srv, "POST", "/api/v1/commerce/admin/discounts",
		DiscountCreateRequest{Code: "  save10 ", Type: "PERCENT", Value: 10}, h)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body %s", rec.Code, rec.Body.String())
	}
	var created DiscountCode
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.Code != "SAVE10" {
		t.Errorf("code = %q, want SAVE10", created.Code)
	}
	if !created.Active {
		t.Error("new code must default to active")
	}

	// Duplicate (different case) is 409.
	rec = doReq(t, ts.srv, "POST", "/api/v1/commerce/admin/discounts",
		DiscountCreateRequest{Code: "save10", Type: "FIXED", Value: 5}, h)
	if rec.Code != http.StatusConflict {
		t.Errorf("duplicate status = %d, want 409", rec.Code)
	}
	// PERCENT > 100 is 400.
	rec = doReq(t, ts.srv, "POST", "/api/v1/commerce/admin/discounts",
		DiscountCreateRequest{Code: "BAD", Type: "PERCENT", Value: 101}, h)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("PERCENT 101 status = %d, want 400", rec.Code)
	}
	// FIXED < 0 is 400.
	rec = doReq(t, ts.srv, "POST", "/api/v1/commerce/admin/discounts",
		DiscountCreateRequest{Code: "BAD2", Type: "FIXED", Value: -5}, h)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("FIXED -5 status = %d, want 400", rec.Code)
	}
	// Unknown type is 400.
	rec = doReq(t, ts.srv, "POST", "/api/v1/commerce/admin/discounts",
		DiscountCreateRequest{Code: "BAD3", Type: "HALF", Value: 5}, h)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad type status = %d, want 400", rec.Code)
	}

	// Update: value + deactivate via PUT.
	newVal := 25.0
	inactive := false
	rec = doReq(t, ts.srv, "PUT", "/api/v1/commerce/admin/discounts/"+created.ID.String(),
		DiscountUpdateRequest{Value: &newVal, Active: &inactive}, h)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body %s", rec.Code, rec.Body.String())
	}
	var updated DiscountCode
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &updated); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if updated.Value != 25 || updated.Active {
		t.Errorf("updated = %+v, want value 25 active=false", updated)
	}
	// Update with an out-of-range value is 400.
	badVal := 150.0
	rec = doReq(t, ts.srv, "PUT", "/api/v1/commerce/admin/discounts/"+created.ID.String(),
		DiscountUpdateRequest{Value: &badVal}, h)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("update PERCENT 150 status = %d, want 400", rec.Code)
	}
	// Update unknown id is 404.
	rec = doReq(t, ts.srv, "PUT", "/api/v1/commerce/admin/discounts/"+uuid.New().String(),
		DiscountUpdateRequest{Value: &newVal}, h)
	if rec.Code != http.StatusNotFound {
		t.Errorf("update unknown status = %d, want 404", rec.Code)
	}

	// DELETE deactivates (never hard-deletes) and returns the row.
	rec = doReq(t, ts.srv, "DELETE", "/api/v1/commerce/admin/discounts/"+created.ID.String(), nil, h)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status = %d, body %s", rec.Code, rec.Body.String())
	}
	var deactivated DiscountCode
	if err := json.Unmarshal(decodeEnvelope(t, rec).Data, &deactivated); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if deactivated.Active {
		t.Error("DELETE must deactivate the code")
	}
	if _, err := ts.st.GetDiscountByID(context.Background(), created.ID); err != nil {
		t.Error("DELETE must not hard-delete the row")
	}
	// DELETE unknown id is 404.
	rec = doReq(t, ts.srv, "DELETE", "/api/v1/commerce/admin/discounts/"+uuid.New().String(), nil, h)
	if rec.Code != http.StatusNotFound {
		t.Errorf("delete unknown status = %d, want 404", rec.Code)
	}
}

func TestListOrdersPagination(t *testing.T) {
	ts := newTestServer()
	adminID := uuid.New()
	h := authHeaders(t, adminID, "ADMIN", nil)
	prog := ts.cat.add("free-prog", 0, true)
	for i := 0; i < 3; i++ {
		u := uuid.New()
		rec := doComplete(t, ts, u, CheckoutCompleteRequest{ProgrammeSlug: prog.Slug}, nil)
		if rec.Code != http.StatusCreated {
			t.Fatalf("seed complete %d: status %d", i, rec.Code)
		}
	}
	rec := doReq(t, ts.srv, "GET", "/api/v1/commerce/admin/orders?limit=2", nil, h)
	if rec.Code != http.StatusOK {
		t.Fatalf("page 1 status = %d", rec.Code)
	}
	env := decodeEnvelope(t, rec)
	var page1 []*Order
	if err := json.Unmarshal(env.Data, &page1); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(page1) != 2 {
		t.Fatalf("page 1 = %d orders, want 2", len(page1))
	}
	if env.NextCursor == nil || *env.NextCursor == "" {
		t.Fatal("page 1 must carry a next_cursor")
	}
	rec = doReq(t, ts.srv, "GET", "/api/v1/commerce/admin/orders?limit=2&cursor="+*env.NextCursor, nil, h)
	env = decodeEnvelope(t, rec)
	var page2 []*Order
	if err := json.Unmarshal(env.Data, &page2); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(page2) != 1 {
		t.Fatalf("page 2 = %d orders, want 1", len(page2))
	}
	if env.NextCursor != nil {
		t.Errorf("page 2 next_cursor = %q, want null", *env.NextCursor)
	}
	// Non-integer limit is 400.
	rec = doReq(t, ts.srv, "GET", "/api/v1/commerce/admin/orders?limit=abc", nil, h)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad limit status = %d, want 400", rec.Code)
	}
}
