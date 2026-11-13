// Integration tests for pgStore against a real local PostgreSQL.
// They need TEST_DATABASE_URL (a scratch database on localhost) and
// skip when it is unset. The setup drops and recreates the database
// and applies migration 000001, so each run starts clean.
// NEVER point TEST_DATABASE_URL at Neon or any shared database.
package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqiacademy/shared/migrate"
)

// setupTestDB drops and recreates the TEST_DATABASE_URL database,
// applies migrations and returns a Store. It refuses non-localhost
// URLs so a test run can never wipe a remote database.
func setupTestDB(t *testing.T) Store {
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
	return NewPGStore(pool)
}

// countOutbox returns how many outbox rows of this type exist.
func countOutbox(t *testing.T, s Store, typ string) int {
	t.Helper()
	store := s.(*pgStore)
	var n int
	if err := store.pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM outbox WHERE type = $1`, typ).Scan(&n); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	return n
}

func boolPtr(b bool) *bool { return &b }

func TestDiscountCRUDStore(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()

	// Unknown code is ErrNotFound.
	if _, err := s.GetDiscountByCode(ctx, "NOPE"); err != ErrNotFound {
		t.Fatalf("GetDiscountByCode unknown error = %v, want ErrNotFound", err)
	}

	d, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "SAVE10", Type: "PERCENT", Value: 10})
	if err != nil {
		t.Fatalf("CreateDiscount: %v", err)
	}
	if d.Code != "SAVE10" || !d.Active || d.RedeemedCount != 0 {
		t.Fatalf("created discount = %+v, want SAVE10 active redeemed 0", d)
	}

	// Duplicate code is ErrConflict.
	if _, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "SAVE10", Type: "FIXED", Value: 5}); err != ErrConflict {
		t.Fatalf("duplicate CreateDiscount error = %v, want ErrConflict", err)
	}

	got, err := s.GetDiscountByCode(ctx, "SAVE10")
	if err != nil || got.ID != d.ID {
		t.Fatalf("GetDiscountByCode = %v, %v", got, err)
	}
	gotByID, err := s.GetDiscountByID(ctx, d.ID)
	if err != nil || gotByID.Code != "SAVE10" {
		t.Fatalf("GetDiscountByID = %v, %v", gotByID, err)
	}

	// Update value + deactivate.
	v := 25.0
	updated, err := s.UpdateDiscount(ctx, d.ID, DiscountUpdateRequest{Value: &v, Active: boolPtr(false)})
	if err != nil {
		t.Fatalf("UpdateDiscount: %v", err)
	}
	if updated.Value != 25 || updated.Active {
		t.Fatalf("updated = %+v, want value 25 active=false", updated)
	}

	// Update unknown id is ErrNotFound.
	if _, err := s.UpdateDiscount(ctx, uuid.New(), DiscountUpdateRequest{Value: &v}); err != ErrNotFound {
		t.Fatalf("UpdateDiscount unknown error = %v, want ErrNotFound", err)
	}

	// Deactivate is idempotent and never hard-deletes.
	deactivated, err := s.DeactivateDiscount(ctx, d.ID)
	if err != nil {
		t.Fatalf("DeactivateDiscount: %v", err)
	}
	if deactivated.Active {
		t.Fatal("DeactivateDiscount must set active=false")
	}
	if _, err := s.GetDiscountByID(ctx, d.ID); err != nil {
		t.Fatalf("row must survive deactivation: %v", err)
	}
	if _, err := s.DeactivateDiscount(ctx, uuid.New()); err != ErrNotFound {
		t.Fatalf("DeactivateDiscount unknown error = %v, want ErrNotFound", err)
	}
}

func TestOrderCreateAndRedemptionStore(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID, progID := uuid.New(), uuid.New()

	// No currency row yet: GetCurrency returns "" (handler defaults
	// to USD); storing one returns it.
	if cur, err := s.GetCurrency(ctx); err != nil || cur != "" {
		t.Fatalf("GetCurrency fresh = %q, %v, want empty", cur, err)
	}

	// Code with max_redemptions = 1.
	max := 1
	d, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "ONCE", Type: "FIXED", Value: 50, MaxRedemptions: &max})
	if err != nil {
		t.Fatalf("CreateDiscount: %v", err)
	}

	key := "key-1"
	order, err := s.CreateOrder(ctx, CreateOrderInput{
		UserID: userID, ProgrammeID: progID, Subtotal: 100,
		DiscountCodeID: &d.ID, DiscountAmount: 50, Total: 50,
		Currency: "USD", IdempotencyKey: &key,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.Status != "COMPLETED" || order.Total != 50 || order.Subtotal != 100 {
		t.Fatalf("order = %+v, want COMPLETED subtotal 100 total 50", order)
	}
	got, err := s.GetDiscountByID(ctx, d.ID)
	if err != nil || got.RedeemedCount != 1 {
		t.Fatalf("redeemed_count after order = %v, %v, want 1", got, err)
	}

	// Second order with the same exhausted code fails and creates
	// no order.
	key2 := "key-2"
	if _, err := s.CreateOrder(ctx, CreateOrderInput{
		UserID: userID, ProgrammeID: progID, Subtotal: 100,
		DiscountCodeID: &d.ID, DiscountAmount: 50, Total: 50,
		Currency: "USD", IdempotencyKey: &key2,
	}); err != ErrDiscountExhausted {
		t.Fatalf("second CreateOrder error = %v, want ErrDiscountExhausted", err)
	}

	// Idempotency lookup is scoped per user.
	if _, err := s.GetOrderByIdempotencyKey(ctx, userID, "key-1"); err != nil {
		t.Fatalf("GetOrderByIdempotencyKey: %v", err)
	}
	if _, err := s.GetOrderByIdempotencyKey(ctx, uuid.New(), "key-1"); err != ErrNotFound {
		t.Fatalf("other user's key error = %v, want ErrNotFound", err)
	}
	if _, err := s.GetOrderByIdempotencyKey(ctx, userID, "missing"); err != ErrNotFound {
		t.Fatalf("missing key error = %v, want ErrNotFound", err)
	}

	// Completed-order lookup.
	completed, err := s.GetCompletedOrder(ctx, userID, progID)
	if err != nil || completed.ID != order.ID {
		t.Fatalf("GetCompletedOrder = %v, %v, want %s", completed, err, order.ID)
	}
	if _, err := s.GetCompletedOrder(ctx, userID, uuid.New()); err != ErrNotFound {
		t.Fatalf("GetCompletedOrder other programme error = %v, want ErrNotFound", err)
	}

	// Orders list, newest first, cursor-paginated.
	orders, next, err := s.ListOrders(ctx, "", 10)
	if err != nil {
		t.Fatalf("ListOrders: %v", err)
	}
	if len(orders) != 1 || next != "" {
		t.Fatalf("ListOrders = %d rows next %q, want 1 row no cursor", len(orders), next)
	}
	if orders[0].IdempotencyKey == nil || *orders[0].IdempotencyKey != "key-1" {
		t.Fatalf("listed order key = %v, want key-1", orders[0].IdempotencyKey)
	}
}

func TestActiveDiscountsStore(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	progID, otherID := uuid.New(), uuid.New()
	expired := time.Now().Add(-time.Hour)
	max := 1

	// Global, scoped, other-programme, inactive, expired, maxed.
	if _, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "GLOBAL", Type: "PERCENT", Value: 10}); err != nil {
		t.Fatalf("GLOBAL: %v", err)
	}
	if _, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "SCOPED", Type: "PERCENT", Value: 10, ProgrammeID: &progID}); err != nil {
		t.Fatalf("SCOPED: %v", err)
	}
	if _, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "OTHER", Type: "PERCENT", Value: 10, ProgrammeID: &otherID}); err != nil {
		t.Fatalf("OTHER: %v", err)
	}
	if _, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "OFF", Type: "PERCENT", Value: 10, Active: boolPtr(false)}); err != nil {
		t.Fatalf("OFF: %v", err)
	}
	if _, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "OLD", Type: "PERCENT", Value: 10, ExpiresAt: &expired}); err != nil {
		t.Fatalf("OLD: %v", err)
	}
	maxed, err := s.CreateDiscount(ctx, DiscountCreateRequest{Code: "MAXED", Type: "PERCENT", Value: 10, MaxRedemptions: &max})
	if err != nil {
		t.Fatalf("MAXED: %v", err)
	}
	// Exhaust MAXED with a real order.
	userID := uuid.New()
	key := "k-maxed"
	if _, err := s.CreateOrder(ctx, CreateOrderInput{
		UserID: userID, ProgrammeID: progID, Subtotal: 100,
		DiscountCodeID: &maxed.ID, DiscountAmount: 10, Total: 90,
		Currency: "USD", IdempotencyKey: &key,
	}); err != nil {
		t.Fatalf("redeem MAXED: %v", err)
	}

	active, err := s.ListActiveDiscounts(ctx, progID)
	if err != nil {
		t.Fatalf("ListActiveDiscounts: %v", err)
	}
	if len(active) != 2 {
		t.Fatalf("active = %d, want 2 (GLOBAL + SCOPED)", len(active))
	}
	codes := map[string]bool{}
	for _, d := range active {
		codes[d.Code] = true
	}
	if !codes["GLOBAL"] || !codes["SCOPED"] {
		t.Fatalf("active codes = %v, want GLOBAL + SCOPED", codes)
	}

	// Discount list pagination: 6 codes, pages of 4 then 2.
	page1, next, err := s.ListDiscounts(ctx, "", 4)
	if err != nil {
		t.Fatalf("ListDiscounts p1: %v", err)
	}
	if len(page1) != 4 || next == "" {
		t.Fatalf("page 1 = %d rows next %q, want 4 rows + cursor", len(page1), next)
	}
	page2, next2, err := s.ListDiscounts(ctx, next, 4)
	if err != nil {
		t.Fatalf("ListDiscounts p2: %v", err)
	}
	if len(page2) != 2 || next2 != "" {
		t.Fatalf("page 2 = %d rows next %q, want 2 rows, no cursor", len(page2), next2)
	}
	// Malformed cursor is treated as the first page.
	pageX, _, err := s.ListDiscounts(ctx, "not-a-cursor", 10)
	if err != nil || len(pageX) != 6 {
		t.Fatalf("malformed cursor page = %d rows, %v, want 6", len(pageX), err)
	}
}

func TestCreateOrderWritesOneOrderCompletedOutboxRow(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID, progID := uuid.New(), uuid.New()
	key := "outbox-key-1"

	order, err := s.CreateOrder(ctx, CreateOrderInput{
		UserID: userID, ProgrammeID: progID, Subtotal: 0,
		DiscountAmount: 0, Total: 0, Currency: "USD", IdempotencyKey: &key,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if got := countOutbox(t, s, "order.completed"); got != 1 {
		t.Fatalf("order.completed outbox rows = %d, want exactly 1", got)
	}

	// A repeat CreateOrder with the same idempotency key is a
	// conflict and writes no second event: one order, one event.
	if _, err := s.CreateOrder(ctx, CreateOrderInput{
		UserID: userID, ProgrammeID: progID, Subtotal: 0,
		DiscountAmount: 0, Total: 0, Currency: "USD", IdempotencyKey: &key,
	}); err != ErrConflict {
		t.Fatalf("repeat CreateOrder error = %v, want ErrConflict", err)
	}
	if got := countOutbox(t, s, "order.completed"); got != 1 {
		t.Fatalf("order.completed outbox rows after repeat = %d, want still 1", got)
	}

	// The event row carries the order's ids and is unpublished
	// (the relay owns published_at).
	store := s.(*pgStore)
	var aggregate, aggregateID, payload string
	var published bool
	err = store.pool.QueryRow(ctx,
		`SELECT aggregate, aggregate_id::text, payload::text, published_at IS NOT NULL
		 FROM outbox WHERE type = 'order.completed'`).Scan(&aggregate, &aggregateID, &payload, &published)
	if err != nil {
		t.Fatalf("read outbox row: %v", err)
	}
	if aggregate != "order" || aggregateID != order.ID.String() {
		t.Fatalf("outbox row aggregate = %s/%s, want order/%s", aggregate, aggregateID, order.ID)
	}
	if published {
		t.Fatal("outbox row is already published; only the relay marks rows published")
	}
	if !strings.Contains(payload, order.ID.String()) || !strings.Contains(payload, userID.String()) {
		t.Fatalf("outbox payload = %s, want order_id + user_id", payload)
	}
}
