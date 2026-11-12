package main

import (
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
// the user's enrolled programme slugs; identity owns no enrolments yet
// (learning, Phase 3), so callers pass an empty slice until then.
func IssueAccessToken(u *User, staff bool, enrolled []string, secret string) (string, error) {
	if enrolled == nil {
		enrolled = []string{}
	}
	return auth.SignHS256(auth.Claims{
		Sub:      u.ID,
		Role:     u.Role,
		Staff:    staff,
		Enrolled: enrolled,
		Exp:      time.Now().Add(AccessTokenTTL).Unix(),
	}, secret)
}
