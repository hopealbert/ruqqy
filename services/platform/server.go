package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/hopealbert/ruqqy/shared/apierr"
)

// Server holds the platform service's dependencies. Handlers are
// methods on *Server (handlers_events.go, handlers_admin.go,
// handlers_contact.go, handlers_email.go). This file owns only the
// wiring: the route table and liveness/readiness.
type Server struct {
	Store Store
	Cfg   Config
	Log   *slog.Logger
	// HTTPClient is the client used for Meta CAPI and Resend calls.
	// Nil means http.DefaultClient. Tests inject a client pointed
	// at a local httptest server.
	HTTPClient *http.Client
}

// Handler returns the service's HTTP handler: liveness/readiness plus
// every /api/v1/platform route from docs/api/platform.yaml. The
// gateway forwards the full path (/api/v1/platform/...), so routes
// are registered with that prefix and direct local access uses the
// same paths.
//
// Auth wiring per route:
//   - Public: POST /contact, GET /public/meta-pixels, GET
//     /public/adsense — no auth. The public pixels endpoint
//     returns enabled pixel IDs only; tokens never leave the
//     service. The public AdSense endpoint returns the publisher
//     ID only (a ca-pub ID is public); an empty ID means AdSense
//     is disabled.
//   - withInternal: POST /events, POST /email — shared service
//     bearer <redacted> (INTERNAL_SERVICE_TOKEN), NOT the user JWT, and
//     NOT proxied by the gateway — direct service-to-service only.
//     (The gateway's POST /events route stays requireAuth as today;
//     it forwards a user-JWT call to this service, which then
//     answers 401 unless the caller also presents the internal
//     token — the internal path is the supported one.)
//   - withSettingsAdmin: GET/PUT /admin/settings — ADMIN role or
//     MANAGE_SETTINGS grant.
//   - withActivityReader: GET /admin/overview, GET /admin/activity —
//     ADMIN role or DEV_BACKEND / DEV_FRONTEND grant.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ok", "service": "platform"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if s.Store == nil || s.Store.Ping(ctx) != nil {
			apierr.WriteError(w, apierr.CodeInternal, "database not reachable", http.StatusServiceUnavailable, nil)
			return
		}
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ready", "service": "platform"})
	})

	const base = "/api/v1/platform"
	mux.HandleFunc("POST "+base+"/events", s.withInternal(s.IngestEvent))
	mux.HandleFunc("POST "+base+"/email", s.withInternal(s.SendEmail))
	mux.HandleFunc("POST "+base+"/contact", s.SubmitContact)
	mux.HandleFunc("GET "+base+"/public/meta-pixels", s.GetPublicMetaPixels)
	mux.HandleFunc("GET "+base+"/public/adsense", s.GetPublicAdSense)
	mux.HandleFunc("GET "+base+"/admin/overview", s.withActivityReader(s.GetOverview))
	mux.HandleFunc("GET "+base+"/admin/activity", s.withActivityReader(s.ListActivity))
	mux.HandleFunc("GET "+base+"/admin/settings", s.withSettingsAdmin(s.ListSettings))
	mux.HandleFunc("PUT "+base+"/admin/settings", s.withSettingsAdmin(s.UpdateSettings))

	return mux
}
