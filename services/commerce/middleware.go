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
// identity, catalogue and learning services.
func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := auth.ParseBearer(r)
		if !ok {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			return
		}
		if s.Cfg.JWTSecret == "" {
			if token != "test" {
				apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid or expired access token", http.StatusUnauthorized, nil)
				return
			}
			ctx := context.WithValue(r.Context(), authContextKey{}, auth.TestPrincipal())
			next(w, r.WithContext(ctx))
			return
		}
		verified, err := auth.VerifyHS256(token, s.Cfg.JWTSecret)
		if err != nil {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid or expired access token", http.StatusUnauthorized, nil)
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, verified)
		next(w, r.WithContext(ctx))
	}
}

// withPricingAdmin is withAuth plus a require-MANAGE_PRICING check.
// The spec (docs/api/commerce.yaml) allows ADMIN role OR the
// MANAGE_PRICING grant; requireGrant implements exactly that
// (ADMIN always passes). The gateway's commerce admin group lets
// ADMIN-or-staff through (staffRequiredMiddleware); the service
// re-checks the exact grant, so the rule holds even when called
// directly, bypassing the gateway — the same two-layer pattern as
// the catalogue service's programme-scoped writes (plan §6).
func (s *Server) withPricingAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.withAuth(func(w http.ResponseWriter, r *http.Request) {
		c, ok := claimsFromContext(r.Context())
		if !ok || !requireGrant(c, "MANAGE_PRICING", "") {
			apierr.WriteError(w, apierr.CodeForbidden, "MANAGE_PRICING permission required", http.StatusForbidden, nil)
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
// Pass programmeID "" when the permission is unscoped (MANAGE_PRICING
// grants carry no programme): only a null-scoped grant passes, which
// matches plan §6. Copied from the catalogue service's middleware.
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

// currentUser returns the authenticated claims for the request, if any.
func (s *Server) currentUser(r *http.Request) (*auth.Claims, bool) {
	return claimsFromContext(r.Context())
}
