package main

import (
	"context"
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// authContextKey is the context key for the verified access-token claims.
type authContextKey struct{}

// claimsFromContext returns the access-token claims stored by withAuth
// or withOptionalAuth, if any.
func claimsFromContext(ctx context.Context) (*auth.Claims, bool) {
	c, ok := ctx.Value(authContextKey{}).(*auth.Claims)
	return c, ok
}

// withAuth verifies the caller's access token (Authorization: Bearer)
// and stores the *auth.Claims in the request context. Failure is 401
// UNAUTHENTICATED.
//
// When the server was constructed with an empty secret (tests), the
// literal token "test" is accepted as the test principal, exactly like
// the identity service, the catalogue service and the gateway.
func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := s.verifyToken(r)
		if !ok {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, claims)
		next(w, r.WithContext(ctx))
	}
}

// withOptionalAuth parses a Bearer token when one is presented and
// stores the *auth.Claims in the request context, but never rejects:
// a missing or invalid token simply leaves no claims in the context.
// Board reads use this — an unauthenticated caller is not enrolled
// and not staff, so the handler answers 403 FORBIDDEN (the board
// rule is "enrolled or staff, everyone else 403", plan §4.6), not
// 401.
func (s *Server) withOptionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if claims, ok := s.verifyToken(r); ok {
			ctx := context.WithValue(r.Context(), authContextKey{}, claims)
			next(w, r.WithContext(ctx))
			return
		}
		next(w, r)
	}
}

// verifyToken verifies the request's Bearer token against the
// service's JWT secret. The second return value is false when no
// bearer token is present or it does not verify.
func (s *Server) verifyToken(r *http.Request) (*auth.Claims, bool) {
	token, ok := auth.ParseBearer(r)
	if !ok {
		return nil, false
	}
	if s.JWTSecret == "" {
		if token != "test" {
			return nil, false
		}
		return auth.TestPrincipal(), true
	}
	verified, err := auth.VerifyHS256(token, s.JWTSecret)
	if err != nil {
		return nil, false
	}
	return verified, true
}

// withAdmin is withAuth plus a require-ADMIN check. The gateway also
// gates admin routes; the service re-checks so the rule holds even
// when called directly. Blog and site-page writes are ADMIN-only
// (spec decision, Phase 5 — the plan names the routes "Admin" without
// fixing a grant, and no staff grant covers blog/pages; see
// docs/api/content.yaml). Announcement writes are NOT admin-only —
// staff with a scoped grant may write — so they use withAuth +
// requireGrant instead.
func (s *Server) withAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.withAuth(func(w http.ResponseWriter, r *http.Request) {
		c, ok := claimsFromContext(r.Context())
		if !ok || c.Role != "ADMIN" {
			apierr.WriteError(w, apierr.CodeForbidden, "admin access required", http.StatusForbidden, nil)
			return
		}
		next(w, r)
	})
}

// requireGrant reports whether the claims authorise permission on
// programmeID (a programme UUID, as a string):
//   - ADMIN always passes.
//   - Otherwise the caller must hold a grant with the given permission
//     whose programme_id equals programmeID, or is null (all
//     programmes).
//
// Pass programmeID "" when the permission is unscoped (e.g.
// MANAGE_SETTINGS on the general board): only an all-programmes
// (null programme_id) grant passes, which matches plan §6.
//
// Handlers call this after loading the resource (to learn its
// programme id) and answer 403 FORBIDDEN when it returns false. It
// takes the already-verified claims, never a raw token.
func requireGrant(c *auth.Claims, permission, programmeID string) bool {
	if c == nil {
		return false
	}
	if c.Role == "ADMIN" {
		return true
	}
	for _, g := range c.Grants {
		if g.Permission != permission {
			continue
		}
		if g.ProgrammeID == nil || *g.ProgrammeID == programmeID {
			return true
		}
	}
	return false
}

// currentClaims returns the authenticated claims for the request, if any.
func (s *Server) currentClaims(r *http.Request) (*auth.Claims, bool) {
	return claimsFromContext(r.Context())
}

// isEnrolled reports whether the claims carry programmeSlug in their
// enrolled[] list (programme slugs, refreshed at enrolment since
// Phase 4). ADMIN passes as well — the owner override (plan §6).
func isEnrolled(c *auth.Claims, programmeSlug string) bool {
	if c == nil {
		return false
	}
	if c.Role == "ADMIN" {
		return true
	}
	for _, slug := range c.Enrolled {
		if slug == programmeSlug {
			return true
		}
	}
	return false
}
