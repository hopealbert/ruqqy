package main

import (
	"context"
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// authContextKey is the context key for the verified access-token claims.
type authContextKey struct{}

// claimsFromContext returns the access-token claims stored by withAuth,
// if any.
func claimsFromContext(ctx context.Context) (*auth.Claims, bool) {
	c, ok := ctx.Value(authContextKey{}).(*auth.Claims)
	return c, ok
}

// withAuth verifies the caller's access token (Authorization: Bearer)
// and stores the *auth.Claims in the request context. Failure is 401
// UNAUTHENTICATED.
//
// When JWT_SECRET is unset (development only — LoadConfig falls back
// to the dev-only secret, so this path only triggers when the server
// was constructed with an empty secret, e.g. in tests), the literal
// token "test" is accepted as the test principal, exactly like the
// identity service and the gateway.
func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := auth.ParseBearer(r)
		if !ok {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			return
		}
		if s.JWTSecret == "" {
			if token != "test" {
				apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid or expired access token", http.StatusUnauthorized, nil)
				return
			}
			ctx := context.WithValue(r.Context(), authContextKey{}, auth.TestPrincipal())
			next(w, r.WithContext(ctx))
			return
		}
		verified, err := auth.VerifyHS256(token, s.JWTSecret)
		if err != nil {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid or expired access token", http.StatusUnauthorized, nil)
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, verified)
		next(w, r.WithContext(ctx))
	}
}

// withAdmin is withAuth plus a require-ADMIN check. The gateway also
// gates admin routes; the service re-checks so the rule holds even
// when called directly. Note: catalogue writes are NOT admin-only in
// general — staff with a MANAGE_COURSES grant may write too. withAdmin
// is for routes that really are ADMIN-only; catalogue write handlers
// use withAuth + requireGrant instead.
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
// Pass programmeID "" when the target programme does not exist yet
// (creating a programme): only an all-programmes (null programme_id)
// grant passes, which matches plan §6 — only a null-scoped
// MANAGE_COURSES grant may create programmes/modules.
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
