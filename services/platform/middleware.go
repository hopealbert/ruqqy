package main

import (
	"context"
	"crypto/subtle"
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
// identity, catalogue, learning and commerce services.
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

// requireGrant reports whether the claims authorise permission on
// programmeID (a programme UUID, as a string):
//   - ADMIN always passes.
//   - Otherwise the caller must hold a grant with the given permission
//     whose programme_id equals programmeID, or is null (all
//     programmes).
//
// Pass programmeID "" when the permission is unscoped (MANAGE_SETTINGS
// and DEV_* grants carry no programme): only a null-scoped grant
// passes. Same helper as the catalogue/commerce services (plan §6).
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

// withSettingsAdmin is withAuth plus a require-MANAGE_SETTINGS check:
// ADMIN role or the MANAGE_SETTINGS grant (docs/api/platform.yaml).
// The gateway's platform admin group lets ADMIN-or-staff through;
// the service re-checks the exact grant, so the rule holds even when
// called directly, bypassing the gateway (plan §6 two-layer pattern).
func (s *Server) withSettingsAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.withAuth(func(w http.ResponseWriter, r *http.Request) {
		c, ok := claimsFromContext(r.Context())
		if !ok || !requireGrant(c, "MANAGE_SETTINGS", "") {
			apierr.WriteError(w, apierr.CodeForbidden, "MANAGE_SETTINGS permission required", http.StatusForbidden, nil)
			return
		}
		next(w, r)
	})
}

// withActivityReader is withAuth plus the read-only system-area
// check: ADMIN role or a DEV_BACKEND / DEV_FRONTEND grant
// (docs/api/platform.yaml — those grants see the activity log and
// the admin overview). The gateway lets ADMIN-or-staff through; the
// service re-checks the exact grant.
func (s *Server) withActivityReader(next http.HandlerFunc) http.HandlerFunc {
	return s.withAuth(func(w http.ResponseWriter, r *http.Request) {
		c, ok := claimsFromContext(r.Context())
		if !ok || !(requireGrant(c, "DEV_BACKEND", "") || requireGrant(c, "DEV_FRONTEND", "")) {
			apierr.WriteError(w, apierr.CodeForbidden, "admin or developer access required", http.StatusForbidden, nil)
			return
		}
		next(w, r)
	})
}

// withInternal verifies the shared service-to-service bearer token
// (Authorization: Bearer <INTERNAL_SERVICE_TOKEN>). Missing, malformed
// or mismatched tokens are 401 UNAUTHENTICATED. The comparison is
// constant-time. When no token is configured, nothing matches and
// every call is 401. Same pattern as the learning service's
// /internal/* routes (Phase 4). These routes are registered outside
// the JWT-authenticated group and are NOT proxied by the gateway:
// direct service-to-service calls only.
func (s *Server) withInternal(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := auth.ParseBearer(r)
		if !ok || s.Cfg.InternalServiceToken == "" ||
			subtle.ConstantTimeCompare([]byte(token), []byte(s.Cfg.InternalServiceToken)) != 1 {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			return
		}
		next(w, r)
	}
}

// currentUser returns the authenticated claims for the request, if any.
func (s *Server) currentUser(r *http.Request) (*auth.Claims, bool) {
	return claimsFromContext(r.Context())
}
