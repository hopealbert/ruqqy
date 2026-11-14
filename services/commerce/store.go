package main

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// Sentinel errors. Handlers map these to the API error envelope; the
// store never writes HTTP responses.
var (
	// ErrNotFound is returned when the requested row does not exist.
	ErrNotFound = errors.New("commerce: not found")
	// ErrConflict is returned when a write would violate a uniqueness
	// rule (duplicate discount code).
	ErrConflict = errors.New("commerce: conflict")
	// ErrDiscountExhausted is returned by CreateOrder when the
	// discount code reached its redemption limit between validation
	// and the order insert (concurrent checkouts). The order is not
	// created.
	ErrDiscountExhausted = errors.New("commerce: discount code has reached its redemption limit")
)

// Events: the plan (§4.5) names order.completed as the commerce
// event. CreateOrder writes it to the outbox table (migration
// 000002) in the same transaction as the order, and the shared relay
// (shared/relay, one goroutine in the service process) delivers it
// to the platform service's POST /events. The handler's structured
// log lines for order.created / order.completed remain as well.

// Store is the commerce service's data layer.
//
// Pagination: ListOrders / ListDiscounts take the opaque cursor
// string from the request ("" = first page) and the clamped limit,
// and return the next cursor ("" = no further page) — the same
// convention as the catalogue service. A malformed cursor is treated
// as the first page.
type Store interface {
	// GetCurrency returns the global currency from pricing_settings
	// (key 'currency'), or "" when the row is absent — the handler
	// defaults that to "USD".
	GetCurrency(ctx context.Context) (string, error)

	// ListActiveDiscounts lists the codes a buyer could apply to a
	// programme: active, unexpired, not fully redeemed, scoped to
	// the programme or global (programme_id NULL). Newest first.
	ListActiveDiscounts(ctx context.Context, programmeID uuid.UUID) ([]*DiscountCode, error)
	// GetDiscountByCode returns the code with this (already
	// normalised: trimmed, uppercased) code, or ErrNotFound.
	GetDiscountByCode(ctx context.Context, code string) (*DiscountCode, error)
	// GetDiscountByID returns the code with this id, or ErrNotFound.
	GetDiscountByID(ctx context.Context, id uuid.UUID) (*DiscountCode, error)
	// ListDiscounts lists all codes, newest first, cursor-paginated.
	ListDiscounts(ctx context.Context, cursor string, limit int) ([]*DiscountCode, string, error)
	// CreateDiscount inserts a code. Returns ErrConflict when the
	// code already exists.
	CreateDiscount(ctx context.Context, in DiscountCreateRequest) (*DiscountCode, error)
	// UpdateDiscount applies the non-nil fields of in to the code.
	// Returns ErrNotFound when the id does not exist, ErrConflict
	// when the new code collides with another code.
	UpdateDiscount(ctx context.Context, id uuid.UUID, in DiscountUpdateRequest) (*DiscountCode, error)
	// DeactivateDiscount sets active=false. Returns the updated row,
	// or ErrNotFound. Never hard-deletes (catalogue convention).
	DeactivateDiscount(ctx context.Context, id uuid.UUID) (*DiscountCode, error)

	// CreateOrder inserts a COMPLETED order and, when a discount code
	// was applied, increments its redeemed_count — in ONE transaction,
	// so the count and the order never diverge. Returns
	// ErrDiscountExhausted when the code hit its redemption limit
	// between validation and insert.
	CreateOrder(ctx context.Context, in CreateOrderInput) (*Order, error)
	// GetOrderByIdempotencyKey returns the caller's order with this
	// idempotency key, or ErrNotFound. The user id is part of the
	// lookup so one user's key can never return another user's order.
	GetOrderByIdempotencyKey(ctx context.Context, userID uuid.UUID, key string) (*Order, error)
	// GetCompletedOrder returns the caller's most recent COMPLETED
	// order for the programme, or ErrNotFound.
	GetCompletedOrder(ctx context.Context, userID, programmeID uuid.UUID) (*Order, error)
	// ListOrders lists all orders, newest first, cursor-paginated.
	ListOrders(ctx context.Context, cursor string, limit int) ([]*Order, string, error)

	// Ping checks database reachability (used by /ready).
	Ping(ctx context.Context) error
}

// CreateOrderInput is the validated input to Store.CreateOrder. All
// money is already recomputed server-side by the handler; the store
// never trusts client totals. Email and Tracking are the CAPI
// matching data for the order.completed event: the email (from the
// BFF's session — the identity service's trusted claim) becomes the
// event's em, and Tracking (the browser's _fbp/_fbc cookies,
// fbclid, IP and UA, read by the BFF) becomes the event's fbp/fbc/
// client data. Both are optional; without them the event still
// records, with weaker matching.
type CreateOrderInput struct {
	UserID         uuid.UUID
	ProgrammeID    uuid.UUID
	Subtotal       float64
	DiscountCodeID *uuid.UUID
	DiscountAmount float64
	Total          float64
	Currency       string
	IdempotencyKey *string
	Email          string
	Tracking       tracking.Context
}
