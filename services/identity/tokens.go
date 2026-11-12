package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// HashToken returns the SHA-256 hex of a raw token. Only hashes are
// stored in the database; raw tokens travel in cookies/bodies/emails.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// NewVerificationToken returns a raw verification/reset token: 32 random
// bytes, hex-encoded (same shape as the old app's tokens).
func NewVerificationToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// NewRefreshToken returns a raw refresh token: 32 random bytes,
// base64url-encoded (no padding).
func NewRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// NewTokenFamily returns a fresh UUID-style family id for a new
// refresh-token rotation family. It is random, not sequential.
func NewTokenFamily() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// Set version (4) and variant bits so the value reads as a UUIDv4.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[:4]) + "-" + hex.EncodeToString(b[4:6]) + "-" +
		hex.EncodeToString(b[6:8]) + "-" + hex.EncodeToString(b[8:10]) + "-" +
		hex.EncodeToString(b[10:16]), nil
}

// IssueAccessToken signs a 15-minute access JWT for the user. enrolled is
// the user's enrolled programme slugs, loaded from the learning service
// by the caller (loadEnrolled in learning.go) — never fail token issue
// when that lookup fails; pass [] instead. grants is the user's staff
// grants from staff_permissions, loaded at issue time so downstream
// services can re-check programme-scoped grants (plan §6) without
// calling identity; nil/empty grants is fine for non-staff users.
// Token lifetime and the refresh flow are unchanged.
func IssueAccessToken(u *User, staff bool, enrolled []string, grants []auth.Grant, secret string) (string, error) {
	if enrolled == nil {
		enrolled = []string{}
	}
	if grants == nil {
		grants = []auth.Grant{}
	}
	return auth.SignHS256(auth.Claims{
		Sub:      u.ID,
		Role:     u.Role,
		Staff:    staff,
		Enrolled: enrolled,
		Grants:   grants,
		Exp:      time.Now().Add(AccessTokenTTL).Unix(),
	}, secret)
}

// loadGrants loads the user's staff grants for inclusion in a fresh
// access token. It maps Store staff_permissions rows to auth.Grant
// values (programme_id nil = all programmes). A lookup failure is an
// error — tokens must never silently drop grants.
func (s *Server) loadGrants(ctx context.Context, userID string) ([]auth.Grant, error) {
	perms, err := s.Store.GetPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}
	grants := make([]auth.Grant, 0, len(perms))
	for _, p := range perms {
		grants = append(grants, auth.Grant{
			Permission:  p.Permission,
			ProgrammeID: p.ProgrammeID,
		})
	}
	return grants, nil
}
