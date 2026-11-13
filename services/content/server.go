// Server wiring for the content service (Phase 5).
//
// The gateway forwards the full path (/api/v1/content/...), so routes
// are registered with that prefix and direct local access uses the
// same paths.
//
// Auth wiring per route:
//   - Public (no middleware): blog list/get/feed, general board,
//     site-page read, waitlist signup.
//   - withOptionalAuth: programme board — the handler enforces
//     enrolment/staff itself and answers 403 for everyone else,
//     including anonymous callers.
//   - withAdmin: blog writes, waitlist export, site-page writes
//     (ADMIN-only — see middleware.go).
//   - withAuth + grant re-check in the handler: announcement writes
//     (ADMIN-or-staff; the gateway lets ADMIN-or-staff through, the
//     service enforces the exact grant per board — plan §6).
package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// Server holds the content service's dependencies. Handlers are
// methods on *Server.
type Server struct {
	Store         Store
	Catalogue     CatalogueClient
	Log           *slog.Logger
	JWTSecret     string
	PublicBaseURL string
}

// Handler returns the service's HTTP handler: liveness/readiness plus
// every /api/v1/content route from docs/api/content.yaml.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ok", "service": "content"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.Store.Ping(ctx); err != nil {
			apierr.WriteError(w, apierr.CodeInternal, "database not reachable", http.StatusServiceUnavailable, nil)
			return
		}
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ready", "service": "content"})
	})

	const base = "/api/v1/content"

	// Public reads.
	mux.HandleFunc("GET "+base+"/blog", s.ListBlogPosts)
	mux.HandleFunc("GET "+base+"/blog/feed", s.GetBlogFeed)
	mux.HandleFunc("GET "+base+"/blog/{slug}", s.GetBlogPost)
	mux.HandleFunc("GET "+base+"/pages/{slug}", s.GetSitePage)
	mux.HandleFunc("GET "+base+"/boards", s.GetGeneralBoard)
	// Programme board: optional auth; the handler enforces
	// enrolment/staff and answers 403 for everyone else.
	mux.HandleFunc("GET "+base+"/boards/{programmeSlug}", s.withOptionalAuth(s.GetProgrammeBoard))

	// Public write.
	mux.HandleFunc("POST "+base+"/waitlist", s.JoinWaitlist)

	// Admin writes (ADMIN-only; the service re-checks the role).
	mux.HandleFunc("POST "+base+"/blog", s.withAdmin(s.CreateBlogPost))
	mux.HandleFunc("PUT "+base+"/blog/{slug}", s.withAdmin(s.UpdateBlogPost))
	mux.HandleFunc("GET "+base+"/waitlist", s.withAdmin(s.ListWaitlist))
	mux.HandleFunc("PUT "+base+"/pages/{slug}", s.withAdmin(s.UpdateSitePage))

	// Announcement writes (ADMIN-or-staff; the handler re-checks the
	// exact grant per board).
	mux.HandleFunc("POST "+base+"/announcements", s.withAuth(s.CreateAnnouncement))
	mux.HandleFunc("PUT "+base+"/announcements/{id}", s.withAuth(s.UpdateAnnouncement))
	mux.HandleFunc("DELETE "+base+"/announcements/{id}", s.withAuth(s.DeleteAnnouncement))

	return mux
}
