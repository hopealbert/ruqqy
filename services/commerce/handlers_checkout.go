package main

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/apierr"
	"github.com/hopealbert/ruqqy/shared/tracking"
)

// ValidateCheckout handles POST /api/v1/commerce/checkout/validate
// (authenticated). It recomputes totals server-side from the
// catalogue price and the code, and always answers 200 — an invalid
// code is valid=false with the payments.ts message, not an error
// status. This differs from the current app, which answers 422 (see
// README). An unknown or unpublished programme is 404.
//
// Validation order and messages are exactly src/lib/payments.ts
// validateDiscount: unknown → wrong programme scope → inactive →
// expired → max redemptions reached.
func (s *Server) ValidateCheckout(w http.ResponseWriter, r *http.Request) {
	var in CheckoutValidateRequest
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if in.ProgrammeSlug == "" {
		writeValidationError(w, []fieldError{{Field: "programme_slug", Message: "programme_slug is required"}})
		return
	}
	prog, ok := s.resolveProgramme(w, r, in.ProgrammeSlug)
	if !ok {
		return
	}
	currency, ok := s.currencyOrDefault(w, r)
	if !ok {
		return
	}
	subtotal := prog.Price
	resp := CheckoutValidateResponse{
		Valid:          false,
		Subtotal:       subtotal,
		DiscountAmount: 0,
		Total:          subtotal,
		Currency:       currency,
	}
	code := normaliseCode(in.Code)
	if code == "" {
		resp.Message = errEnterCode
		apierr.WriteData(w, http.StatusOK, resp)
		return
	}
	found, err := s.Store.GetDiscountByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			resp.Message = errCodeUnknown
			apierr.WriteData(w, http.StatusOK, resp)
			return
		}
		s.writeStoreError(w, err)
		return
	}
	if msg := validateDiscountCode(found, prog.ID.String()); msg != "" {
		resp.Message = msg
		apierr.WriteData(w, http.StatusOK, resp)
		return
	}
	discountAmount, total := computeTotals(subtotal, found)
	resp.Valid = true
	resp.DiscountAmount = discountAmount
	resp.Total = total
	apierr.WriteData(w, http.StatusOK, resp)
}

// CompleteCheckout handles POST /api/v1/commerce/checkout/complete
// (authenticated). Flow, in order:
//
//  1. Resolve the programme from the catalogue (404 when unknown or
//     unpublished) and the idempotency key — the Idempotency-Key
//     header is canonical, the body's idempotency_key field is a
//     fallback, and the header wins when both are present.
//  2. A repeat complete with the same key returns the original order
//     (200) and retries the enrolment — never a second order, never
//     a second enrolment.
//  3. An existing COMPLETED order for (user, programme) is the same:
//     retry the enrolment and return it with already_enrolled=true.
//  4. The learning service is asked whether the user is already
//     enrolled. If learning cannot answer, fail closed with 503 —
//     never risk a duplicate enrolment. If enrolled, return the
//     existing completed order with already_enrolled=true (or a zero
//     order when the enrolment came from elsewhere, e.g. a manual
//     grant, and no commerce order exists).
//  5. Recompute totals server-side from the catalogue price + code
//     (never trust client totals). An invalid code is a 400
//     VALIDATION_FAILED carrying the payments.ts message (the current
//     app answers 422 here; the envelope has no 422 code — see
//     README).
//  6. processCharge: a positive total is refused with 402 and the
//     seam message, and NO order is persisted (the charge runs
//     before order creation, as in the current app).
//  7. Create the COMPLETED order and increment redeemed_count in one
//     commerce-DB transaction.
//  8. Call learning to create the enrolment. If that fails, log the
//     error and answer 502 with the order id and a retryable note; a
//     re-complete with the same idempotency key retries the
//     enrolment (step 2).
//
// Success is 201 with the order (already_enrolled=false). The
// order.completed event is written to the outbox table by
// Store.CreateOrder, in the same transaction as the order, and
// relayed to the platform service (see store.go); the structured
// log lines remain as well.
func (s *Server) CompleteCheckout(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := s.currentUserID(w, r)
	if !ok {
		return
	}
	var in CheckoutCompleteRequest
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if in.ProgrammeSlug == "" {
		writeValidationError(w, []fieldError{{Field: "programme_slug", Message: "programme_slug is required"}})
		return
	}
	// Idempotency key: header canonical, body fallback.
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		key = in.IdempotencyKey
	}

	prog, ok := s.resolveProgramme(w, r, in.ProgrammeSlug)
	if !ok {
		return
	}

	// Step 2: idempotent replay — return the original order and
	// retry the enrolment.
	if key != "" {
		if existing, err := s.Store.GetOrderByIdempotencyKey(r.Context(), userID, key); err == nil {
			s.completeWithEnrolmentRetry(w, r, existing, http.StatusOK)
			return
		} else if !errors.Is(err, ErrNotFound) {
			s.writeStoreError(w, err)
			return
		}
	}

	// Step 3: an existing completed order for this programme means
	// the user is already enrolled — retry the enrolment, return it.
	if existing, err := s.Store.GetCompletedOrder(r.Context(), userID, prog.ID); err == nil {
		s.completeWithEnrolmentRetry(w, r, existing, http.StatusOK)
		return
	} else if !errors.Is(err, ErrNotFound) {
		s.writeStoreError(w, err)
		return
	}

	// Step 4: already-enrolled check via learning. Fail closed.
	enrolled, ok := s.alreadyEnrolled(w, r, userID, prog.ID)
	if !ok {
		return
	}
	if enrolled {
		// No commerce order exists (step 3 found none) — the
		// enrolment came from elsewhere. Report the state without
		// creating an order.
		apierr.WriteData(w, http.StatusOK, CheckoutCompleteResponse{AlreadyEnrolled: true})
		return
	}

	// Step 5: recompute totals server-side.
	currency, ok := s.currencyOrDefault(w, r)
	if !ok {
		return
	}
	var code *DiscountCode
	if raw := normaliseCode(in.DiscountCode); raw != "" {
		found, err := s.Store.GetDiscountByCode(r.Context(), raw)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				writeValidationError(w, []fieldError{{Field: "discount_code", Message: errCodeUnknown}})
				return
			}
			s.writeStoreError(w, err)
			return
		}
		if msg := validateDiscountCode(found, prog.ID.String()); msg != "" {
			writeValidationError(w, []fieldError{{Field: "discount_code", Message: msg}})
			return
		}
		code = found
	}
	var codeID *uuid.UUID
	if code != nil {
		codeID = &code.ID
	}
	discountAmount, total := computeTotals(prog.Price, code)

	// Step 6: charge seam — runs before order creation.
	if err := processCharge(total); err != nil {
		apierr.WriteError(w, apierr.CodeValidationFailed, PaymentNotEnabledMessage, http.StatusPaymentRequired, nil)
		return
	}

	// Step 7: create the order (+ increment redeemed_count) in one
	// transaction.
	var idemKey *string
	if key != "" {
		idemKey = &key
	}
	order, err := s.Store.CreateOrder(r.Context(), CreateOrderInput{
		UserID:         userID,
		ProgrammeID:    prog.ID,
		Subtotal:       prog.Price,
		DiscountCodeID: codeID,
		DiscountAmount: discountAmount,
		Total:          total,
		Currency:       currency,
		IdempotencyKey: idemKey,
		Email:          in.Email,
		Tracking:       in.Tracking,
	})
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.Log.Info("order.created", "order_id", order.ID.String(), "user_id", userID.String(), "programme_id", prog.ID.String(), "total", order.Total, "currency", order.Currency)

	// Step 8: create the enrolment; on failure answer 502 with the
	// order id and a retryable note (the order stays COMPLETED and
	// a re-complete with the same key retries the enrolment).
	if !s.createEnrolmentOr502(w, r, userID, prog.ID, order.ID) {
		return
	}
	s.Log.Info("order.completed", "order_id", order.ID.String(), "user_id", userID.String(), "programme_id", prog.ID.String(), "programme_slug", prog.Slug)
	// EventID is the deterministic CAPI event_id for this purchase
	// — the same event_id the browser must fire, so Meta
	// deduplicates the pair (see tracking.EventID).
	apierr.WriteData(w, http.StatusCreated, CheckoutCompleteResponse{Order: *order, EventID: tracking.EventID("order.completed", order.ID.String())})
}

// completeWithEnrolmentRetry returns an already-created order,
// retrying its enrolment first. The enrolment call is idempotent on
// the learning side (200 existing / 201 created), so a retry never
// creates a second enrolment. If the enrolment call fails, the
// handler answers 502 with the order id and a retryable note
// instead of the order.
func (s *Server) completeWithEnrolmentRetry(w http.ResponseWriter, r *http.Request, order *Order, status int) {
	if !s.createEnrolmentOr502(w, r, order.UserID, order.ProgrammeID, order.ID) {
		return
	}
	// The order already exists (idempotent replay / already
	// enrolled): its deterministic event_id is the same one the
	// browser must fire for this purchase.
	apierr.WriteData(w, status, CheckoutCompleteResponse{Order: *order, AlreadyEnrolled: true, EventID: tracking.EventID("order.completed", order.ID.String())})
}

// alreadyEnrolled asks the learning service whether the user holds
// an enrolment for the programme. ok=false means the check could
// not run and the error is already written (503, fail closed).
func (s *Server) alreadyEnrolled(w http.ResponseWriter, r *http.Request, userID, programmeID uuid.UUID) (bool, bool) {
	enrolments, err := s.Learning.ListEnrolments(r.Context(), userID)
	if err != nil {
		s.Log.Error("learning enrolment check failed; failing closed", "error", err, "user_id", userID.String(), "programme_id", programmeID.String())
		apierr.WriteError(w, apierr.CodeInternal, "enrolment check unavailable", http.StatusServiceUnavailable, nil)
		return false, false
	}
	for _, e := range enrolments {
		if e.ProgrammeID == programmeID {
			return true, true
		}
	}
	return false, true
}

// createEnrolmentOr502 creates the enrolment for an order via the
// learning service. On success it returns true. On failure it logs
// the error, answers 502 with the order id in details and a
// retryable note, and returns false — the caller must not answer
// success. The order itself is already COMPLETED and stays that way.
func (s *Server) createEnrolmentOr502(w http.ResponseWriter, r *http.Request, userID, programmeID, orderID uuid.UUID) bool {
	if _, err := s.Learning.CreateEnrolment(r.Context(), userID, programmeID, orderID); err != nil {
		s.Log.Error("enrolment creation failed; order exists, retryable with the same idempotency key", "error", err, "order_id", orderID.String(), "user_id", userID.String(), "programme_id", programmeID.String())
		apierr.WriteError(w, apierr.CodeInternal, "order created but enrolment could not be provisioned; retry checkout with the same idempotency key", http.StatusBadGateway, map[string]string{"order_id": orderID.String()})
		return false
	}
	return true
}
