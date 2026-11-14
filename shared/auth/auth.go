// Package auth provides JWT helpers shared by the gateway and services.
// Tokens are HS256 access tokens carrying sub, role, staff, enrolled[]
// (programme slugs), grants[] (per-programme staff grants) and exp
// (see REBUILD-BACKEND-PLAN.md §4.2, §6). Verification uses the
// standard library only.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// Grant is one staff permission as carried in an access JWT. ProgrammeID
// is nil for an all-programmes grant (only MANAGE_COURSES may be scoped
// this way in practice); a non-nil value scopes the permission to that
// one programme (its UUID). Services re-check grants against the
// resource being accessed — the claim is the transport, not the policy.
type Grant struct {
	Permission  string  `json:"permission"`
	ProgrammeID *string `json:"programme_id"`
}

// Claims is the payload of a Ruqqy access JWT.
type Claims struct {
	Sub      string   `json:"sub"`
	Role     string   `json:"role"`
	Staff    bool     `json:"staff"`
	Enrolled []string `json:"enrolled"`
	Grants   []Grant  `json:"grants,omitempty"`
	Exp      int64    `json:"exp"`
}

// ParseBearer extracts the token from an "Authorization: Bearer <token>"
// header. The second return value is false when no bearer token is present.
func ParseBearer(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

var (
	// ErrInvalidToken is returned when a token is malformed or its
	// signature does not verify.
	ErrInvalidToken = errors.New("auth: invalid token")
	// ErrExpiredToken is returned when a token's exp claim is in the past.
	ErrExpiredToken = errors.New("auth: token expired")
)

// VerifyHS256 verifies an HS256 JWT against secret and returns its claims.
// The token's "alg" header must be HS256 and its exp claim (when present)
// must be in the future.
func VerifyHS256(token, secret string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return nil, ErrInvalidToken
	}
	if header.Alg != "HS256" {
		return nil, ErrInvalidToken
	}

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := mac.Sum(nil)
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}
	if !hmac.Equal(sig, expected) {
		return nil, ErrInvalidToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, ErrInvalidToken
	}
	if claims.Exp != 0 && time.Now().Unix() > claims.Exp {
		return nil, ErrExpiredToken
	}
	return &claims, nil
}

// SignHS256 signs claims as an HS256 JWT with the given secret. It is the
// counterpart of VerifyHS256: the identity service issues tokens with it,
// the gateway verifies them.
func SignHS256(claims Claims, secret string) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(enc))
	sig := mac.Sum(nil)
	return enc + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// TestPrincipal returns the principal used when no JWT_SECRET is
// configured (development only): an unauthenticated stand-in user
// accepted via "Authorization: Bearer test". It must never be accepted
// in production, where JWT_SECRET is always set.
func TestPrincipal() *Claims {
	return &Claims{Sub: "test-user", Role: "USER"}
}
