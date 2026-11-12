package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// Server holds the learning service's dependencies. Handlers are
// methods on *Server (handlers_dashboard.go, handlers_progress.go,
// handlers_scores.go, handlers_admin.go — Workers B/C). This file
// owns only the wiring: the route table and liveness/readiness.
type Server struct {
	Store     Store
	Catalogue CatalogueClient
	Cfg       Config
	Log       *slog.Logger
}

// Handler returns the service's HTTP handler: liveness/readiness plus
// every /api/v1/learning route from docs/api/learning.yaml. The
// gateway forwards the full path (/api/v1/learning/...), so routes
// are registered with that prefix and direct local access uses the
// same paths.
//
// Auth wiring per route:
//   - withAuth: dashboard, programme progress, session/milestone
//     completion, scores, calendar — any signed-in caller; the
//     handler enforces enrolment on top of auth.
//   - withAdmin: POST /admin/enrolments — ADMIN only; the gateway
//     also gates it.
//   - withInternal: /internal/* — shared service bearer token, no
//     user JWT; direct service-to-service only, never via the gateway.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ok", "service": "learning"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if s.Store == nil || s.Store.Ping(ctx) != nil {
			apierr.WriteError(w, apierr.CodeInternal, "database not reachable", http.StatusServiceUnavailable, nil)
			return
		}
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ready", "service": "learning"})
	})

	const base = "/api/v1/learning"
	mux.HandleFunc("GET "+base+"/dashboard", s.withAuth(s.GetDashboard))
	mux.HandleFunc("GET "+base+"/programmes/{slug}/progress", s.withAuth(s.GetProgrammeProgress))
	mux.HandleFunc("POST "+base+"/sessions/{lessonId}/complete", s.withAuth(s.CompleteSession))
	mux.HandleFunc("POST "+base+"/milestones/{id}/complete", s.withAuth(s.CompleteMilestone))
	mux.HandleFunc("POST "+base+"/scores", s.withAuth(s.SubmitScore))
	mux.HandleFunc("GET "+base+"/scores", s.withAuth(s.ListScores))
	mux.HandleFunc("GET "+base+"/calendar", s.withAuth(s.GetCalendar))
	mux.HandleFunc("POST "+base+"/admin/enrolments", s.withAdmin(s.CreateEnrolment))

	// Internal service-to-service enrolment endpoints (Phase 4).
	// Shared-bearer auth (withInternal), NOT the user JWT, and NOT
	// proxied by the gateway — direct calls from commerce/identity
	// only. See handlers_internal.go.
	mux.HandleFunc("GET "+base+"/internal/enrolments", s.withInternal(s.ListInternalEnrolments))
	mux.HandleFunc("POST "+base+"/internal/enrolments", s.withInternal(s.CreateInternalEnrolment))

	return mux
}
