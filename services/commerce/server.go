package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// Server holds the commerce service's dependencies. Handlers are
// methods on *Server (handlers_pricing.go, handlers_checkout.go,
// handlers_admin.go). This file owns only the wiring: the route
// table and liveness/readiness.
type Server struct {
	Store     Store
	Catalogue CatalogueClient
	Learning  LearningClient
	Cfg       Config
	Log       *slog.Logger
}

// Handler returns the service's HTTP handler: liveness/readiness plus
// every /api/v1/commerce route from docs/api/commerce.yaml. The
// gateway forwards the full path (/api/v1/commerce/...), so routes
// are registered with that prefix and direct local access uses the
// same paths.
//
// Auth wiring per route:
//   - Public: GET /programmes/{slug}/pricing — no auth.
//   - withAuth: POST /checkout/validate, POST /checkout/complete —
//     any signed-in caller; the handler enforces enrolment on top
//     of auth.
//   - withPricingAdmin: /admin/* — ADMIN role or MANAGE_PRICING
//     grant (spec); the gateway also gates the group to
//     ADMIN-or-staff.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ok", "service": "commerce"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if s.Store == nil || s.Store.Ping(ctx) != nil {
			apierr.WriteError(w, apierr.CodeInternal, "database not reachable", http.StatusServiceUnavailable, nil)
			return
		}
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ready", "service": "commerce"})
	})

	const base = "/api/v1/commerce"
	mux.HandleFunc("GET "+base+"/programmes/{slug}/pricing", s.GetPricing)
	mux.HandleFunc("POST "+base+"/checkout/validate", s.withAuth(s.ValidateCheckout))
	mux.HandleFunc("POST "+base+"/checkout/complete", s.withAuth(s.CompleteCheckout))
	mux.HandleFunc("GET "+base+"/admin/orders", s.withPricingAdmin(s.ListOrders))
	mux.HandleFunc("GET "+base+"/admin/discounts", s.withPricingAdmin(s.ListDiscounts))
	mux.HandleFunc("POST "+base+"/admin/discounts", s.withPricingAdmin(s.CreateDiscount))
	mux.HandleFunc("PUT "+base+"/admin/discounts/{id}", s.withPricingAdmin(s.UpdateDiscount))
	mux.HandleFunc("DELETE "+base+"/admin/discounts/{id}", s.withPricingAdmin(s.DeleteDiscount))

	return mux
}
