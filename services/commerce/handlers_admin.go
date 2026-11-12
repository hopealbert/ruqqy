package main

import (
	"errors"
	"math"
	"net/http"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// ListOrders handles GET /api/v1/commerce/admin/orders
// (ADMIN or MANAGE_PRICING). Cursor-paginated, newest first.
func (s *Server) ListOrders(w http.ResponseWriter, r *http.Request) {
	cursor, limit, ok := parsePagination(w, r)
	if !ok {
		return
	}
	orders, nextCursor, err := s.Store.ListOrders(r.Context(), cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if orders == nil {
		orders = []*Order{}
	}
	writePaged(w, orders, nextCursor)
}

// ListDiscounts handles GET /api/v1/commerce/admin/discounts
// (ADMIN or MANAGE_PRICING). Cursor-paginated, newest first.
func (s *Server) ListDiscounts(w http.ResponseWriter, r *http.Request) {
	cursor, limit, ok := parsePagination(w, r)
	if !ok {
		return
	}
	discounts, nextCursor, err := s.Store.ListDiscounts(r.Context(), cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if discounts == nil {
		discounts = []*DiscountCode{}
	}
	writePaged(w, discounts, nextCursor)
}

// validateDiscountInput checks a discount's type/value pair the same
// way for create and update: PERCENT must be 0–100, FIXED must be
// >= 0. It returns field errors (empty when valid).
func validateDiscountInput(typ string, value float64) []fieldError {
	var errs []fieldError
	switch typ {
	case "PERCENT":
		if value < 0 || value > 100 {
			errs = append(errs, fieldError{Field: "value", Message: "PERCENT value must be between 0 and 100"})
		}
	case "FIXED":
		if value < 0 {
			errs = append(errs, fieldError{Field: "value", Message: "FIXED value must be 0 or more"})
		}
	default:
		errs = append(errs, fieldError{Field: "type", Message: "type must be PERCENT or FIXED"})
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		errs = append(errs, fieldError{Field: "value", Message: "value must be a finite number"})
	}
	return errs
}

// CreateDiscount handles POST /api/v1/commerce/admin/discounts
// (ADMIN or MANAGE_PRICING). The code is uppercased and trimmed
// before storage; a duplicate code is 409 CONFLICT. PERCENT values
// must be 0–100, FIXED values >= 0, otherwise 400.
func (s *Server) CreateDiscount(w http.ResponseWriter, r *http.Request) {
	var in DiscountCreateRequest
	if !decodeJSONBody(w, r, &in) {
		return
	}
	in.Code = normaliseCode(in.Code)
	if in.Code == "" {
		writeValidationError(w, []fieldError{{Field: "code", Message: "code is required"}})
		return
	}
	if errs := validateDiscountInput(in.Type, in.Value); len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}
	if in.MaxRedemptions != nil && *in.MaxRedemptions < 0 {
		writeValidationError(w, []fieldError{{Field: "max_redemptions", Message: "max_redemptions must be 0 or more"}})
		return
	}
	created, err := s.Store.CreateDiscount(r.Context(), in)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			apierr.WriteError(w, apierr.CodeConflict, "a discount code with that code already exists", http.StatusConflict, nil)
			return
		}
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, created)
}

// UpdateDiscount handles PUT /api/v1/commerce/admin/discounts/{id}
// (ADMIN or MANAGE_PRICING). Updates the supplied fields, including
// active — deactivating a code is an update, not a delete. A
// supplied code is uppercased and trimmed; a collision with another
// code is 409. An unknown id is 404. (This resolves the spec TODO:
// update/deactivate routes were unnamed in the plan.)
func (s *Server) UpdateDiscount(w http.ResponseWriter, r *http.Request) {
	id, ok := parseDiscountID(w, r)
	if !ok {
		return
	}
	var in DiscountUpdateRequest
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if in.Code != nil {
		normalised := normaliseCode(*in.Code)
		if normalised == "" {
			writeValidationError(w, []fieldError{{Field: "code", Message: "code must not be empty"}})
			return
		}
		in.Code = &normalised
	}
	// Validate the resulting type/value pair when either changes:
	// fetch the current row first so a partial update validates
	// against the stored other half.
	if in.Type != nil || in.Value != nil {
		current, err := s.Store.GetDiscountByID(r.Context(), id)
		if err != nil {
			s.writeStoreError(w, err)
			return
		}
		typ, value := current.Type, current.Value
		if in.Type != nil {
			typ = *in.Type
		}
		if in.Value != nil {
			value = *in.Value
		}
		if errs := validateDiscountInput(typ, value); len(errs) > 0 {
			writeValidationError(w, errs)
			return
		}
	}
	if in.MaxRedemptions != nil && *in.MaxRedemptions < 0 {
		writeValidationError(w, []fieldError{{Field: "max_redemptions", Message: "max_redemptions must be 0 or more"}})
		return
	}
	updated, err := s.Store.UpdateDiscount(r.Context(), id, in)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			apierr.WriteError(w, apierr.CodeConflict, "a discount code with that code already exists", http.StatusConflict, nil)
			return
		}
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, updated)
}

// DeleteDiscount handles DELETE /api/v1/commerce/admin/discounts/{id}
// (ADMIN or MANAGE_PRICING). It deactivates the code (active=false)
// and returns it — never a hard delete, per the catalogue
// convention (delete = unpublish). An unknown id is 404.
func (s *Server) DeleteDiscount(w http.ResponseWriter, r *http.Request) {
	id, ok := parseDiscountID(w, r)
	if !ok {
		return
	}
	updated, err := s.Store.DeactivateDiscount(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, updated)
}

// parseDiscountID parses the {id} path value as a UUID, answering
// 400 on a malformed id and 404 never — a well-formed but unknown id
// is the store's ErrNotFound.
func parseDiscountID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeValidationError(w, []fieldError{{Field: "id", Message: "id must be a UUID"}})
		return uuid.Nil, false
	}
	return id, true
}
