// Package main is the Ruqqy commerce service (Phase 4).
//
// It owns orders, discount codes and pricing settings, per
// REBUILD-BACKEND-PLAN.md §4.5 and docs/REBUILD-DATABASE-SCHEMA.md
// §4. The gateway forwards the full path (/api/v1/commerce/...), so
// routes are registered with that prefix. Direct local access uses
// the same paths on the service port (default 8084).
//
// This file holds the API types. JSON shapes match
// docs/api/commerce.yaml. Money is NUMERIC(10,2) in the database and
// float64 in JSON (major units); the store converts exactly via a
// 2-decimal string round-trip, never via binary float arithmetic on
// the stored value (same convention as the catalogue service).
package main

import (
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// Order is one row of the orders table. One completed order opens the
// whole programme; modules are never gated individually (plan §4.5).
type Order struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	ProgrammeID    uuid.UUID  `json:"programme_id"`
	Subtotal       float64    `json:"subtotal"`
	DiscountCodeID *uuid.UUID `json:"discount_code_id"`
	DiscountAmount float64    `json:"discount_amount"`
	Total          float64    `json:"total"`
	Currency       string     `json:"currency"`
	Status         string     `json:"status"` // PENDING_PAYMENT | COMPLETED
	IdempotencyKey *string    `json:"idempotency_key"`
	CreatedAt      time.Time  `json:"created_at"`
}

// DiscountCode is one row of the discount_codes table. ProgrammeID
// nil means the code is valid for every programme.
type DiscountCode struct {
	ID             uuid.UUID  `json:"id"`
	Code           string     `json:"code"`
	Type           string     `json:"type"` // PERCENT | FIXED
	Value          float64    `json:"value"`
	ProgrammeID    *uuid.UUID `json:"programme_id"`
	Active         bool       `json:"active"`
	ExpiresAt      *time.Time `json:"expires_at"`
	MaxRedemptions *int       `json:"max_redemptions"`
	RedeemedCount  int        `json:"redeemed_count"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Pricing is the GET /programmes/{slug}/pricing response: the
// programme's price and currency plus the discount codes a buyer
// could apply (active, unexpired, not fully redeemed, scoped to this
// programme or global).
type Pricing struct {
	ProgrammeSlug   string          `json:"programme_slug"`
	Price           float64         `json:"price"`
	Currency        string          `json:"currency"`
	ActiveDiscounts []*DiscountCode `json:"active_discounts"`
}

// CheckoutValidateRequest is the POST /checkout/validate body.
type CheckoutValidateRequest struct {
	ProgrammeSlug string `json:"programme_slug"`
	Code          string `json:"code"`
}

// CheckoutValidateResponse is the POST /checkout/validate response.
// It always answers 200: an invalid code is valid=false with a
// message, not an error status — this differs from the current app,
// which answers 422 (see README).
type CheckoutValidateResponse struct {
	Valid          bool    `json:"valid"`
	Subtotal       float64 `json:"subtotal"`
	DiscountAmount float64 `json:"discount_amount"`
	Total          float64 `json:"total"`
	Currency       string  `json:"currency"`
	Message        string  `json:"message,omitempty"`
}

// CheckoutCompleteRequest is the POST /checkout/complete body.
// IdempotencyKey here is a fallback: the Idempotency-Key header is
// canonical and wins when both are present (spec decision, Phase 4).
// Email and Tracking are the CAPI matching data the BFF forwards
// (the session user's email, and the browser's _fbp/_fbc cookies,
// fbclid, IP and UA). Both are optional.
type CheckoutCompleteRequest struct {
	ProgrammeSlug  string           `json:"programme_slug"`
	DiscountCode   string           `json:"discount_code,omitempty"`
	IdempotencyKey string           `json:"idempotency_key,omitempty"`
	Email          string           `json:"email,omitempty"`
	Tracking       tracking.Context `json:"tracking,omitempty"`
}

// CheckoutCompleteResponse is the POST /checkout/complete response:
// the order, plus already_enrolled when the caller was already
// enrolled (in which case no new order was created and Order is the
// existing completed order — or a zero Order when the enrolment came
// from elsewhere, e.g. a manual grant, and no commerce order exists).
// EventID is the deterministic CAPI event_id for the Purchase —
// tracking.EventID("order.completed", order.ID) — the SAME event_id
// the browser must fire for the same purchase, so Meta deduplicates
// the pair. It is empty when no order exists.
type CheckoutCompleteResponse struct {
	Order
	AlreadyEnrolled bool   `json:"already_enrolled"`
	EventID         string `json:"event_id,omitempty"`
}

// DiscountCreateRequest is the POST /admin/discounts body. ProgrammeID
// nil means the code is valid for every programme; Active nil
// defaults to true.
type DiscountCreateRequest struct {
	Code           string     `json:"code"`
	Type           string     `json:"type"`
	Value          float64    `json:"value"`
	ProgrammeID    *uuid.UUID `json:"programme_id,omitempty"`
	Active         *bool      `json:"active,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	MaxRedemptions *int       `json:"max_redemptions,omitempty"`
}

// DiscountUpdateRequest is the PUT /admin/discounts/{id} body.
// Pointer fields are optional: nil leaves the stored value
// unchanged. ProgrammeID cannot be cleared with this route (null
// leaves it unchanged); deactivate the code and create a new one to
// change scope.
type DiscountUpdateRequest struct {
	Code           *string    `json:"code,omitempty"`
	Type           *string    `json:"type,omitempty"`
	Value          *float64   `json:"value,omitempty"`
	ProgrammeID    *uuid.UUID `json:"programme_id,omitempty"`
	Active         *bool      `json:"active,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	MaxRedemptions *int       `json:"max_redemptions,omitempty"`
}
