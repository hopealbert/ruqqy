package main

import (
	"context"
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// withAuth verifies the caller's access token (Authorization: Bearer or
// the access_token cookie) and stores the claims in the request context.
// Failure is 401 UNAUTHENTICATED.
func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := auth.ParseBearer(r)
		if !ok {
			if c, err := r.Cookie(AccessCookieName); err == nil && c.Value != "" {
				token, ok = c.Value, true
			}
		}
		if !ok {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			return
		}
		verified, err := auth.VerifyHS256(token, s.Cfg.JWTSecret)
		if err != nil {
			apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid or expired access token", http.StatusUnauthorized, nil)
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, &claims{
			UserID:   verified.Sub,
			Role:     verified.Role,
			Staff:    verified.Staff,
			Enrolled: verified.Enrolled,
		})
		next(w, r.WithContext(ctx))
	}
}

// withAdmin is withAuth plus a require-ADMIN check. The gateway also
// gates admin routes; the service re-checks so the rule holds even when
// called directly.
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

// currentUser returns the authenticated claims for the request, if any.
func (s *Server) currentUser(r *http.Request) (*claims, bool) {
	return claimsFromContext(r.Context())
}

// setTokenCookies sets the httpOnly access + refresh token cookies.
func (s *Server) setTokenCookies(w http.ResponseWriter, access, refresh string) {
	http.SetCookie(w, &http.Cookie{
		Name:     AccessCookieName,
		Value:    access,
		Path:     "/",
		MaxAge:   int(AccessTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    refresh,
		Path:     "/",
		MaxAge:   int(RefreshTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// clearTokenCookies expires both token cookies (sign-out).
func (s *Server) clearTokenCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     AccessCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// setOAuthStateCookie sets the short-lived OAuth state cookie (5 min).
func (s *Server) setOAuthStateCookie(w http.ResponseWriter, state string) {
	http.SetCookie(w, &http.Cookie{
		Name:     OAuthStateCookieName,
		Value:    state,
		Path:     "/",
		MaxAge:   5 * 60,
		HttpOnly: true,
		Secure:   s.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
