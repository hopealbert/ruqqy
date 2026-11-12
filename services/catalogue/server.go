package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// Server holds the catalogue service's dependencies. Handlers are
// methods on *Server (handlers.go). In Phase 2 the business handlers
// are stubs returning 501 NOT_IMPLEMENTED — the handler workers build
// them against the Store interface (store.go). Only /health and /ready
// are live.
type Server struct {
	Store     Store
	Log       *slog.Logger
	JWTSecret string
}

// Handler returns the service's HTTP handler: liveness/readiness plus
// every /api/v1/catalogue route from docs/api/catalogue.yaml. The
// gateway forwards the full path (/api/v1/catalogue/...), so routes
// are registered with that prefix and direct local access uses the
// same paths.
//
// Auth wiring per route:
//   - Public (no middleware): programme list/get, preview lessons,
//     search, pathway list/get.
//   - withAuth: member document, course overview, lesson content —
//     the handler enforces enrolment/preview rules on top of auth.
//   - withAuth + requireGrant("MANAGE_COURSES", programmeID) inside
//     the handler: all writes. The gateway lets ADMIN-or-staff
//     through; the service re-checks the exact grant per resource
//     (plan §6). withAdmin (ADMIN-only) is NOT used on catalogue
//     writes — staff with a scoped grant may write.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ok", "service": "catalogue"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.Store.Ping(ctx); err != nil {
			apierr.WriteError(w, apierr.CodeInternal, "database not reachable", http.StatusServiceUnavailable, nil)
			return
		}
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ready", "service": "catalogue"})
	})

	const base = "/api/v1/catalogue"

	// Public reads.
	mux.HandleFunc("GET "+base+"/programmes", s.ListProgrammes)
	mux.HandleFunc("GET "+base+"/programmes/{slug}", s.GetProgramme)
	mux.HandleFunc("GET "+base+"/programmes/{slug}/preview/{n}", s.GetPreviewLesson)
	mux.HandleFunc("GET "+base+"/search", s.Search)
	mux.HandleFunc("GET "+base+"/pathways", s.ListPathways)
	mux.HandleFunc("GET "+base+"/pathways/{slug}", s.GetPathway)

	// Gated reads (authenticated; handler enforces enrolment/preview).
	mux.HandleFunc("GET "+base+"/programmes/{slug}/documents/{docSlug}", s.withAuth(s.GetProgrammeDocument))
	mux.HandleFunc("GET "+base+"/courses/{slug}", s.withAuth(s.GetCourse))
	mux.HandleFunc("GET "+base+"/courses/{slug}/lessons/{n}", s.withAuth(s.GetLesson))
	// Lesson lookups for the learning service (authenticated; the
	// learning service enforces enrolment itself).
	mux.HandleFunc("GET "+base+"/lessons/{id}", s.withAuth(s.GetLessonByID))
	mux.HandleFunc("GET "+base+"/programmes/{slug}/lessons", s.withAuth(s.ListProgrammeLessons))
	mux.HandleFunc("GET "+base+"/courses/by-id/{id}", s.withAuth(s.GetCourseByID))

	// Staff writes (authenticated; handler re-checks the
	// MANAGE_COURSES grant against the resource via requireGrant).
	mux.HandleFunc("POST "+base+"/programmes", s.withAuth(s.CreateProgramme))
	mux.HandleFunc("PUT "+base+"/programmes/{slug}", s.withAuth(s.UpdateProgramme))
	mux.HandleFunc("DELETE "+base+"/programmes/{slug}", s.withAuth(s.DeleteProgramme))
	mux.HandleFunc("PATCH "+base+"/programmes/{slug}/publish", s.withAuth(s.ToggleProgrammePublish))
	mux.HandleFunc("POST "+base+"/courses", s.withAuth(s.CreateCourse))
	mux.HandleFunc("PUT "+base+"/courses/{slug}", s.withAuth(s.UpdateCourse))
	mux.HandleFunc("DELETE "+base+"/courses/{slug}", s.withAuth(s.DeleteCourse))
	mux.HandleFunc("PATCH "+base+"/courses/{slug}/publish", s.withAuth(s.ToggleCoursePublish))
	mux.HandleFunc("POST "+base+"/courses/{slug}/lessons", s.withAuth(s.CreateLesson))
	mux.HandleFunc("PUT "+base+"/courses/{slug}/lessons/{n}", s.withAuth(s.UpdateLesson))
	mux.HandleFunc("DELETE "+base+"/courses/{slug}/lessons/{n}", s.withAuth(s.DeleteLesson))
	mux.HandleFunc("PATCH "+base+"/courses/{slug}/lessons/{n}/publish", s.withAuth(s.ToggleLessonPublish))
	mux.HandleFunc("POST "+base+"/courses/{slug}/documents", s.withAuth(s.CreateCourseDocument))
	mux.HandleFunc("PUT "+base+"/documents/{id}", s.withAuth(s.UpdateDocument))
	mux.HandleFunc("DELETE "+base+"/documents/{id}", s.withAuth(s.DeleteDocument))

	// GET /api/v1/catalogue/programmes/by-id/{id} (GetProgrammeByID)
	// is dispatched here, in front of the mux: registering it on the
	// ServeMux panics, because it overlaps
	// GET /programmes/{slug}/lessons (both match
	// /programmes/by-id/lessons) and neither pattern is more
	// specific. The handler parses the id from the URL path itself.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, base+"/programmes/by-id/") {
			s.withAuth(s.GetProgrammeByID)(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
