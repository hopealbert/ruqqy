package main

import (
	"errors"
	"math"
	"strings"
	"time"
)

// Discount maths and validation, ported from src/lib/payments.ts
// (validateDiscount / computeTotals / processCharge). The messages
// are copied verbatim so buyers see the same words in the rebuilt
// service as in the current app.
//
// Validation order (payments.ts): unknown code → wrong programme
// scope → inactive → expired → max redemptions reached. The caller
// distinguishes "unknown" (no row) from the rest; this function
// covers the rest, in order.

const (
	// errEnterCode is returned when the code is empty.
	errEnterCode = "Enter a discount code."
	// errCodeUnknown is returned when no code row exists.
	errCodeUnknown = "That discount code is not recognised."
	// errCodeWrongProgramme is returned when the code is scoped to a
	// different programme.
	errCodeWrongProgramme = "That discount code is only valid for a different programme."
	// errCodeInactive is returned when the code is deactivated.
	errCodeInactive = "That discount code is no longer active."
	// errCodeExpired is returned when the code is past expires_at.
	errCodeExpired = "That discount code has expired."
	// errCodeMaxRedemptions is returned when redeemed_count has
	// reached max_redemptions.
	errCodeMaxRedemptions = "That discount code has reached its redemption limit."
)

// PaymentNotEnabledMessage is the processCharge seam message for a
// positive total, copied verbatim from src/lib/payments.ts. Stripe
// plugs into processCharge and nowhere else.
const PaymentNotEnabledMessage = "Online payment is not enabled yet. If you have a discount code that brings the total to zero, checkout will complete without payment."

// roundToCents rounds a money value to 2 decimal places (major
// units). All totals maths goes through it, so JSON floats never
// carry binary-float dust.
func roundToCents(v float64) float64 {
	return math.Round(v*100) / 100
}

// discountAmountFor computes the discount for a code against a
// subtotal, capped at the subtotal: PERCENT = min(subtotal,
// subtotal*value/100); FIXED = min(subtotal, value). Rounded to
// cents (payments.ts rounds the same way).
func discountAmountFor(code *DiscountCode, subtotal float64) float64 {
	if code.Type == "PERCENT" {
		return roundToCents(math.Min(subtotal, subtotal*code.Value/100))
	}
	return roundToCents(math.Min(subtotal, code.Value))
}

// validateDiscountCode checks a found code against the programme
// being bought, in the payments.ts order (scope → active → expired
// → max redemptions). It returns "" when the code may be applied.
func validateDiscountCode(code *DiscountCode, programmeID string) string {
	if code.ProgrammeID != nil && code.ProgrammeID.String() != programmeID {
		return errCodeWrongProgramme
	}
	if !code.Active {
		return errCodeInactive
	}
	if code.ExpiresAt != nil && code.ExpiresAt.Before(time.Now()) {
		return errCodeExpired
	}
	if code.MaxRedemptions != nil && code.RedeemedCount >= *code.MaxRedemptions {
		return errCodeMaxRedemptions
	}
	return ""
}

// computeTotals recomputes a checkout's money server-side from the
// programme price and an optional validated code. Totals are never
// trusted from the client. It returns the discount amount and the
// total (never below zero).
func computeTotals(subtotal float64, code *DiscountCode) (discountAmount, total float64) {
	if code == nil {
		return 0, roundToCents(subtotal)
	}
	discountAmount = discountAmountFor(code, subtotal)
	total = math.Max(0, roundToCents(subtotal-discountAmount))
	return discountAmount, total
}

// ErrPaymentNotEnabled is returned by processCharge for a positive
// total. Handlers map it to 402 with PaymentNotEnabledMessage.
var ErrPaymentNotEnabled = errors.New("commerce: online payment is not enabled yet")

// processCharge is THE payment seam (plan §4.5, payments.ts). Today
// a zero total needs no processor and succeeds at once; a positive
// total cannot be charged until a processor is integrated. Later:
// create/confirm the Stripe PaymentIntent here and return its result
// — callers (checkout completion) do not change.
func processCharge(total float64) error {
	if total <= 0 {
		return nil
	}
	return ErrPaymentNotEnabled
}

// normaliseCode trims and uppercases a discount code, matching
// payments.ts (codes are stored uppercased).
func normaliseCode(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}
