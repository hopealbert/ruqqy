package main

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

const claimsContextKey = "claims"

// newRequestID generates a random UUIDv4 (stdlib only).
func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// requestIDMiddleware reads X-Request-Id or generates one, echoes it on
// the response, and stores it in the request context for logging and
// upstream propagation.
func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-Id")
		if id == "" {
			id = newRequestID()
		}
		c.Set("request_id", id)
		c.Header("X-Request-Id", id)
		c.Next()
	}
}

// accessLogMiddleware writes one structured JSON log line per request.
func accessLogMiddleware(log interface {
	Info(string, ...any)
}) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("request",
			"request_id", c.GetString("request_id"),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
		)
	}
}

// corsMiddleware allows the configured frontend origin with credentials.
// The origin comes from CORS_ORIGIN (default http://localhost:3000).
func corsMiddleware(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id, Idempotency-Key")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// ---------------------------------------------------------------------------
// Rate limiting (provisional — REBUILD-BACKEND-PLAN.md decision 5)
//
// Simple in-memory token bucket per key. This is correct only while a
// single gateway replica runs: buckets live in this process, so a second
// replica would get its own independent limits. Move to Redis when a
// second gateway replica is needed.
// ---------------------------------------------------------------------------

type tokenBucket struct {
	tokens float64
	last   time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucket
	rate    float64 // tokens refilled per second
	burst   float64 // max bucket size
}

// newRateLimiter builds a limiter allowing perMinute tokens per minute,
// with an initial burst of burst tokens.
func newRateLimiter(perMinute, burst int) *rateLimiter {
	return &rateLimiter{
		buckets: make(map[string]*tokenBucket),
		rate:    float64(perMinute) / 60,
		burst:   float64(burst),
	}
}

func (l *rateLimiter) allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		b = &tokenBucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens += now.Sub(b.last).Seconds() * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func rateLimitExceeded(c *gin.Context) {
	c.Header("Retry-After", "60")
	apierr.WriteError(c.Writer, apierr.CodeRateLimited, "rate limit exceeded", http.StatusTooManyRequests, nil)
	c.Abort()
}

// limitByIP applies perMinute/burst limits keyed on the client IP.
func limitByIP(perMinute, burst int) gin.HandlerFunc {
	l := newRateLimiter(perMinute, burst)
	return func(c *gin.Context) {
		if !l.allow(c.ClientIP()) {
			rateLimitExceeded(c)
			return
		}
		c.Next()
	}
}

// limitByUser applies perMinute/burst limits keyed on the authenticated
// user's sub when a token was presented, falling back to the client IP.
func limitByUser(perMinute, burst int) gin.HandlerFunc {
	l := newRateLimiter(perMinute, burst)
	return func(c *gin.Context) {
		key := c.ClientIP()
		if claims, ok := claimsFromContext(c); ok && claims.Sub != "" {
			key = "user:" + claims.Sub
		}
		if !l.allow(key) {
			rateLimitExceeded(c)
			return
		}
		c.Next()
	}
}

// ---------------------------------------------------------------------------
// Authentication
// ---------------------------------------------------------------------------

// claimsFromContext returns the verified claims stored by
// authOptionalMiddleware, if any.
func claimsFromContext(c *gin.Context) (*auth.Claims, bool) {
	v, ok := c.Get(claimsContextKey)
	if !ok {
		return nil, false
	}
	claims, ok := v.(*auth.Claims)
	return claims, ok
}

// authOptionalMiddleware verifies a Bearer token when one is presented
// and stores the claims in the request context. It never rejects:
// routes that need auth enforce it with authRequiredMiddleware.
//
//   - When JWT_SECRET is set, the token must be a valid HS256 JWT.
//   - When JWT_SECRET is unset (development only), the literal token
//     "test" is accepted as the test principal (sub "test-user") and
//     anything else is treated as no token at all.
func authOptionalMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := auth.ParseBearer(c.Request)
		if !ok {
			c.Next()
			return
		}
		if jwtSecret == "" {
			if token == "test" {
				c.Set(claimsContextKey, auth.TestPrincipal())
			}
			c.Next()
			return
		}
		claims, err := auth.VerifyHS256(token, jwtSecret)
		if err == nil {
			c.Set(claimsContextKey, claims)
		}
		c.Next()
	}
}

// authRequiredMiddleware rejects requests with no verified claims.
func authRequiredMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := claimsFromContext(c); !ok {
			apierr.WriteError(c.Writer, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// staffRequiredMiddleware rejects requests whose claims carry neither
// role ADMIN nor any staff grant. It implies authentication. The
// gateway cannot know which grant a staff user holds (claims carry
// only a staff flag), so the service behind the route enforces the
// exact grant (plan §6: gateway rejects early, service re-checks).
func staffRequiredMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := claimsFromContext(c)
		if !ok {
			apierr.WriteError(c.Writer, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			c.Abort()
			return
		}
		if claims.Role != "ADMIN" && !claims.Staff {
			apierr.WriteError(c.Writer, apierr.CodeForbidden, "admin or staff access required", http.StatusForbidden, nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// adminRequiredMiddleware rejects requests whose claims do not carry
// role ADMIN. It implies authentication.
func adminRequiredMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := claimsFromContext(c)
		if !ok {
			apierr.WriteError(c.Writer, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
			c.Abort()
			return
		}
		if claims.Role != "ADMIN" {
			apierr.WriteError(c.Writer, apierr.CodeForbidden, "admin role required", http.StatusForbidden, nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
