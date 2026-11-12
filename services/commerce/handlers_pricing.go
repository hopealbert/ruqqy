package main

import (
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// GetPricing handles GET /api/v1/commerce/programmes/{slug}/pricing
// (public). It answers the programme's price (from the catalogue
// service — never from commerce's own database), the global currency
// (pricing_settings key 'currency', default 'USD' when the row is
// absent) and the discount codes a buyer could apply (active,
// unexpired, not fully redeemed, scoped to this programme or
// global). An unknown or unpublished programme is 404; a catalogue
// outage is 503.
func (s *Server) GetPricing(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	prog, ok := s.resolveProgramme(w, r, slug)
	if !ok {
		return
	}
	currency, ok := s.currencyOrDefault(w, r)
	if !ok {
		return
	}
	discounts, err := s.Store.ListActiveDiscounts(r.Context(), prog.ID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if discounts == nil {
		discounts = []*DiscountCode{}
	}
	apierr.WriteData(w, http.StatusOK, Pricing{
		ProgrammeSlug:   prog.Slug,
		Price:           prog.Price,
		Currency:        currency,
		ActiveDiscounts: discounts,
	})
}
