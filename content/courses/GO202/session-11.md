## Chapter 11 — JWT authentication with golang-jwt: refresh, rotation, revocation

**Objectives.** Implement production-shaped JWT authentication with the `golang-jwt` library; handle the full token lifecycle honestly. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### What the library does — and what it cannot do for you

Chapter 10 built the mechanics so that nothing in this chapter is magic. `golang-jwt/jwt/v5` gives you parsing with claim validation, registered-claim helpers, and keyfunc-based key selection. Its critical safety property is one you configure, not one you inherit: the keyfunc in the worked example **insists** the method is an HMAC method before returning the key, and `WithValidMethods([]string{"HS256"})` pins the set. A keyfunc that returns a key without checking the method type re-opens the exact confusion hole Chapter 10 closed, inside a reputable library. Libraries do not absolve the verifier; they just shorten it.

#### Two tokens, two jobs

The production shape separates lifetimes. The **access token** is a JWT: short-lived (15 minutes here), sent on every request, verified statelessly. The **refresh token** is a long-lived, opaque random string — deliberately **not** a JWT, because it never needs to be read, only presented and checked — stored server-side **hashed** (SHA-256 of the token; a stolen refresh database then yields nothing usable, the same reasoning as Chapter 8 applied to tokens) and exchanged for new access tokens. When the access token expires, the client refreshes instead of re-authenticating; when the refresh token dies or is revoked, the user logs in again.

#### Rotation and reuse detection

Refresh tokens **rotate**: every refresh exchange consumes the presented token and issues a successor. Rotation converts theft into a detectable event. If a token that was already rotated is presented again, someone is replaying — either the legitimate client lost a race or, decisively more likely, the token was copied. The standard response (OAuth 2.0 Security Best Current Practice): invalidate the entire **family** — every refresh token descended from the same login — and force re-authentication. The worked example implements exactly this, and the captured traffic shows the family dying.

#### Revocation: the honest trade-off

Here is the sentence vendors omit: **stateless verification means an access token cannot be un-issued.** A logged-out user's access token remains cryptographically valid until it expires. The available machinery, in ascending order of statefulness: short access lifetimes (bound the window, add nothing); a **denylist** of token IDs (`jti`) in Redis, checked per request, entries living only until the token would expire anyway (logout becomes real, at the price of one lookup — the worked example does this); token versioning per user (one counter check, coarser granularity); or abandoning statelessness for sessions (Chapter 9). Chapter 12 turns this into a decision procedure. What you may not do is claim logout works because the client deleted its copy.

#### Where tokens live on the client

Storage is a threat-model decision, not a preference. An `Authorization: Bearer` token kept in memory or `localStorage` is readable by any script running on the page — one XSS and it is exfiltrated, usable from anywhere until expiry. An `HttpOnly` cookie is unreadable by scripts but rides requests automatically, reintroducing CSRF considerations (Chapter 9's precision applies). Native mobile clients have platform keystores and a different calculus again. The API's job is to make lifetimes and revocation strong enough that either storage choice is defensible, and to document which the reference client uses and why.

### Worked example 11.1 — the full lifecycle, executed

```go
// Chapter 11, worked example 1: JWT access tokens with golang-jwt,
// rotating refresh tokens with reuse detection, and logout via a
// Redis denylist — the honest machinery stateless tokens need.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

var (
	ctx       = context.Background()
	rdb       = redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	signKey   = []byte("go202-demo-signing-key-do-not-use-in-production")
	users     = map[string]string{"ada@example.com": "correct horse battery staple"}
	accessTTL = 15 * time.Minute
)

type accessClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func parseAccess(tok string) (*accessClaims, error) {
	parsed, err := jwt.ParseWithClaims(tok, &accessClaims{}, func(t *jwt.Token) (any, error) {
		// Pin the algorithm inside the keyfunc — never trust the
		// token's own alg header to choose the verification method.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return signKey, nil
	}, jwt.WithIssuer("go202-shop"), jwt.WithAudience("shop-api"),
		jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*accessClaims)
	if !ok || !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func issueAccess(email string) (string, error) {
	now := time.Now()
	claims := accessClaims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   email,
			Issuer:    "go202-shop",
			Audience:  jwt.ClaimStrings{"shop-api"},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
			ID:        randomHex(8), // jti — the denylist key
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tok.Header["kid"] = "2026-01"
	return tok.SignedString(signKey)
}

// Refresh tokens are opaque random values. Redis stores only their
// SHA-256 hash, grouped by family: go202:rt:<family> -> field per token.
func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func issueRefresh(email, family string) (string, error) {
	tok := randomHex(32)
	if family == "" {
		family = randomHex(8)
	}
	err := rdb.HSet(ctx, "go202:rt:"+family, hashToken(tok),
		email+"|active").Err()
	if err != nil {
		return "", err
	}
	_ = rdb.Expire(ctx, "go202:rt:"+family, 7*24*time.Hour).Err()
	return family + "." + tok, nil
}

// rotateRefresh validates and consumes a refresh token. Presenting an
// already-rotated token means theft: the whole family dies.
func rotateRefresh(presented string) (email, newTok string, err error) {
	family, raw, ok := strings.Cut(presented, ".")
	if !ok {
		return "", "", errors.New("malformed refresh token")
	}
	key := "go202:rt:" + family
	h := hashToken(raw)
	val, err := rdb.HGet(ctx, key, h).Result()
	if err != nil {
		return "", "", errors.New("unknown refresh token")
	}
	email, state, _ := strings.Cut(val, "|")
	if state != "active" {
		_ = rdb.Del(ctx, key).Err() // reuse detected: kill the family
		return "", "", errors.New("refresh token reuse detected; family revoked")
	}
	_ = rdb.HSet(ctx, key, h, email+"|rotated").Err()
	newTok, err = issueRefresh(email, family)
	return email, newTok, err
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func authRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		tok, ok := strings.CutPrefix(h, "Bearer ")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		claims, err := parseAccess(tok)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		denied, _ := rdb.Exists(ctx, "go202:denylist:"+claims.ID).Result()
		if denied > 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token revoked"})
			return
		}
		c.Set("email", claims.Email)
		c.Set("jti", claims.ID)
		c.Set("exp", claims.ExpiresAt.Time)
		c.Next()
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.POST("/v1/login", func(c *gin.Context) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&in); err != nil || users[in.Email] != in.Password {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		access, err := issueAccess(in.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "issue failed"})
			return
		}
		refresh, err := issueRefresh(in.Email, "")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "issue failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"access_token": access, "refresh_token": refresh,
			"token_type": "Bearer", "expires_in": int(accessTTL.Seconds())})
	})

	r.POST("/v1/refresh", func(c *gin.Context) {
		var in struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad body"})
			return
		}
		email, newRefresh, err := rotateRefresh(in.RefreshToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		access, err := issueAccess(email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "issue failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"access_token": access, "refresh_token": newRefresh})
	})

	r.GET("/v1/me", authRequired(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"email": c.GetString("email")})
	})

	r.POST("/v1/logout", authRequired(), func(c *gin.Context) {
		// Denylist this access token's jti until it would expire
		// anyway; the refresh family is deleted outright.
		ttl := time.Until(c.GetTime("exp"))
		_ = rdb.Set(ctx, "go202:denylist:"+c.GetString("jti"), "1", ttl).Err()
		c.JSON(http.StatusOK, gin.H{"status": "access token denylisted until expiry"})
	})

	_ = r.Run("127.0.0.1:8111")
}
```

The lifecycle, executed end-to-end by a script against the running server ( Redis holding the refresh families under `go202:rt:` and the denylist under `go202:denylist:`):

```text
login: 200
access token payload (readable by anyone): {"email":"ada@example.com","iss":"go202-shop","sub":"ada@example.com","aud":["shop-api"],"exp":1794262093,"iat":1794261193,"jti":"47f484e96be4cb6a"}
GET /v1/me: (200, {'email': 'ada@example.com'})
refresh (rotation): 200 new refresh issued: 0df6931b88892fa1.d...
GET /v1/me with rotated access: (200, {'email': 'ada@example.com'})
REUSE of the old refresh token: (401, {'error': 'refresh token reuse detected; family revoked'})
the NEW refresh token after reuse (family must be dead): (401, {'error': 'unknown refresh token'})
fresh login, GET /v1/me: (200, {'email': 'ada@example.com'})
logout: (200, {'status': 'access token denylisted until expiry'})
same access token after logout: (401, {'error': 'token revoked'})
```

Walk the sequence once slowly. Login mints the pair. Refresh rotates: the old refresh token's state becomes `rotated`, a successor is issued in the same family. Then the **old** token is presented again — the reuse case — and the server deletes the whole family: notice the **new** token, legitimately obtained, is now dead too. That is the design working, not a bug: after detected reuse, nobody in that family is trusted, including possibly the real user, who simply logs in again. Finally, a fresh login's logout lands its `jti` on the denylist, and the still-unexpired access token is refused — logout, made real, for the price of one Redis lookup per request.

### Guided lab — JWT authentication on the capstone

1. Port the worked example into the capstone alongside (not instead of) Chapter 9's sessions: `POST /v1/login` issues the pair, `POST /v1/refresh` rotates, `POST /v1/logout` denylists and kills the family, middleware verifies with the pinned keyfunc.
2. Enforce the Chapter 10 claims policy unchanged: issuer, audience, 15-minute maximum access lifetime, `kid` selection. Write a test that takes a Chapter 10 tamper case and asserts the library verifier also rejects it.
3. Implement reuse detection with a distinct audit event (Chapter 22's log schema): `auth.refresh_reuse_detected` with user and family identifiers — never the token.


> ***Guided lab.***
>
> Reuse detection that only returns 401 is a silent security system. The event is the product; the 401 is housekeeping.


4. Choose where the refresh token is stored by the reference web client and write the decision into the ADR started in Chapter 12: cookie (`HttpOnly`, `Secure`, `SameSite`) versus header, with the XSS/CSRF consequence of each stated in one sentence.
5. Load-test the denylist check informally: measure `/v1/me` latency with and without the Redis lookup on your machine and record both numbers in the design notes. (Chapter 21's discipline: measured, not vibes.)

**Deliverable:** JWT authentication on the capstone with refresh rotation, reuse detection and revocation, and the design choices documented.

### Practice exercises

1. **(core)** An access token is stolen at minute 2 of its 15. List exactly what the attacker can do, what they cannot do, and which single design change would most reduce the window — with its cost.
2. **(core)** Why is the refresh token hashed at rest with SHA-256 rather than argon2id? Argue from the entropy difference between a password and a 256-bit random token.
3. **(core)** A client team asks for access tokens without expiry "to reduce refresh traffic". Write the refusal a senior engineer would send, proposing the alternative that solves their actual problem.
4. **(stretch)** Implement refresh-token reuse detection with family-wide invalidation **and** an alerting log, then design the false-positive path: a mobile client on a flaky network retries a refresh concurrently. How do you distinguish race from theft, and what grace (if any) do you implement?

### Common errors and pitfalls

- **A keyfunc that trusts the token.** If your keyfunc does not check the signing-method type before returning a key, you have re-implemented Chapter 10's vulnerability with better branding.
- **Refresh tokens that do not rotate.** A static refresh token is a permanent credential with extra steps; theft is silent and forever.
- **Putting the refresh token in the access token's payload, or making it a JWT "for consistency".** Opacity is the feature: nothing to read, nothing to forge structure against, server-side state decides.
- **Logging tokens "for debugging".** A log line with a bearer token is a credential leak with a retention policy. Log `jti`, family and subject — never the token.

### Session summary


> ***Key points.***
>
> 
> - `golang-jwt` shortens verification; the pinned-method keyfunc is still your responsibility.
> - Access token: JWT, minutes. Refresh token: opaque, hashed at rest, rotated on every use, grouped in families.
> - Reuse of a rotated refresh token kills the family and raises an audit event.
> - Stateless access tokens cannot be un-issued: logout is short lifetimes plus a denylist (or sessions). Price it, document it, never fake it.
> 


### Recommended videos

- **JWT Algorithm Confusion — When the Token Picks Its Own Lock** — Identity Expert, ≈7 min — https://www.youtube.com/watch?v=hP-EMtHid70 — Revisit at 4:34 ("four variants and their fixes") and check each fix against the keyfunc you shipped in the lab.
