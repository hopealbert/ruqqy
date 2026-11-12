package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// Mailer sends transactional email. Implementations must never throw on
// send failure; they return the error and the caller logs it — auth
// flows complete even when email is unconfigured (dev) or fails.
type Mailer interface {
	SendVerificationEmail(ctx context.Context, to, name, link string) error
	SendPasswordResetEmail(ctx context.Context, to, name, link string) error
}

// GoogleUser is the profile returned by Google's userinfo endpoint.
type GoogleUser struct {
	Sub           string
	Email         string
	Name          string
	Picture       string
	EmailVerified bool
}

// GoogleClient runs the Google OAuth2 code flow. It is nil when Google
// sign-in is not configured (GoogleEnabled false).
type GoogleClient interface {
	// AuthURL returns the Google authorization URL for the given state.
	AuthURL(state string) string
	// ExchangeCode trades an authorization code for the Google profile.
	ExchangeCode(ctx context.Context, code string) (*GoogleUser, error)
}

// Server holds the identity service's dependencies. Handlers are methods
// on *Server (handlers_auth.go, handlers_me.go, handlers_admin.go).
type Server struct {
	Store    Store
	Mailer   Mailer
	Google   GoogleClient     // nil when Google sign-in is disabled
	Learning EnrolmentsClient // nil when learning is not configured (tests); loadEnrolled degrades to []
	Cfg      Config
	Log      *slog.Logger
}

// Handler returns the service's HTTP handler: liveness/readiness plus
// every /api/v1/identity route. main serves it; tests drive it with
// httptest without a network listener. The gateway forwards the full
// path (/api/v1/identity/...), so routes are registered with that
// prefix and direct local access uses the same paths.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ok", "service": "identity"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.Store.Ping(ctx); err != nil {
			apierr.WriteError(w, apierr.CodeInternal, "database not reachable", http.StatusServiceUnavailable, nil)
			return
		}
		apierr.WriteData(w, http.StatusOK, map[string]string{"status": "ready", "service": "identity"})
	})

	const base = "/api/v1/identity"
	mux.HandleFunc("POST "+base+"/auth/signup", s.Signup)
	mux.HandleFunc("POST "+base+"/auth/verify-email", s.VerifyEmail)
	mux.HandleFunc("POST "+base+"/auth/resend-verification", s.ResendVerification)
	mux.HandleFunc("POST "+base+"/auth/signin", s.Signin)
	mux.HandleFunc("POST "+base+"/auth/refresh", s.Refresh)
	mux.HandleFunc("POST "+base+"/auth/signout", s.Signout)
	mux.HandleFunc("POST "+base+"/auth/forgot-password", s.ForgotPassword)
	mux.HandleFunc("POST "+base+"/auth/reset-password", s.ResetPassword)
	mux.HandleFunc("GET "+base+"/auth/google", s.GoogleStart)
	mux.HandleFunc("GET "+base+"/auth/google/callback", s.GoogleCallback)
	mux.HandleFunc("GET "+base+"/me", s.withAuth(s.GetMe))
	mux.HandleFunc("PATCH "+base+"/me", s.withAuth(s.UpdateMe))
	mux.HandleFunc("POST "+base+"/me/change-password", s.withAuth(s.ChangePassword))
	// Admin routes: authentication here, authorisation in the handler.
	// ListUsers/UpdateUser/GetUserPermissions accept ADMIN or the
	// MANAGE_USERS grant (requireGrant); SetUserPermissions is ADMIN
	// only — only ADMIN grants or revokes (plan §6).
	mux.HandleFunc("GET "+base+"/admin/users", s.withAuth(s.ListUsers))
	mux.HandleFunc("PATCH "+base+"/admin/users/{id}", s.withAuth(s.UpdateUser))
	mux.HandleFunc("GET "+base+"/admin/users/{id}/permissions", s.withAuth(s.GetUserPermissions))
	mux.HandleFunc("PUT "+base+"/admin/users/{id}/permissions", s.withAdmin(s.SetUserPermissions))

	return mux
}

// authContextKey is the context key for the authenticated claims.
type authContextKey struct{}

// claimsFromContext returns the access-token claims stored by the auth
// middleware, if any.
func claimsFromContext(ctx context.Context) (*claims, bool) {
	c, ok := ctx.Value(authContextKey{}).(*claims)
	return c, ok
}

// claims is the authenticated principal for one request.
type claims struct {
	UserID   string
	Role     string
	Staff    bool
	Enrolled []string // programme slugs from the access JWT enrolled[] claim
}
