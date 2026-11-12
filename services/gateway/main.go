// Command gateway is the single public entrypoint for the Ruqqi Academy
// Go backend (see REBUILD-BACKEND-PLAN.md §4.1). It owns no business
// logic: it routes /api/v1/* to the six services, verifies access JWTs,
// enforces per-route auth policy, rate-limits, and handles CORS,
// request IDs and access logging.
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/config"
	"github.com/hopealbert/ruqqiacademy/shared/logging"
)

// upstreamConfig holds the base URL of each downstream service.
type upstreamConfig struct {
	identity  string
	catalogue string
	learning  string
	commerce  string
	content   string
	platform  string
}

type gatewayConfig struct {
	port       string
	jwtSecret  string
	corsOrigin string
	upstreams  upstreamConfig
}

func loadConfig() gatewayConfig {
	return gatewayConfig{
		port:       config.Get("PORT", "8080"),
		jwtSecret:  config.Get("JWT_SECRET", ""),
		corsOrigin: config.Get("CORS_ORIGIN", "http://localhost:3000"),
		upstreams: upstreamConfig{
			identity:  config.Get("UPSTREAM_IDENTITY", "http://localhost:8081"),
			catalogue: config.Get("UPSTREAM_CATALOGUE", "http://localhost:8082"),
			learning:  config.Get("UPSTREAM_LEARNING", "http://localhost:8083"),
			commerce:  config.Get("UPSTREAM_COMMERCE", "http://localhost:8084"),
			content:   config.Get("UPSTREAM_CONTENT", "http://localhost:8085"),
			platform:  config.Get("UPSTREAM_PLATFORM", "http://localhost:8086"),
		},
	}
}

func main() {
	log := logging.New("gateway")
	cfg := loadConfig()

	if cfg.jwtSecret == "" {
		log.Warn("JWT_SECRET is not set: accepting 'Bearer test' as a test principal; do not run this way in production")
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestIDMiddleware())
	r.Use(accessLogMiddleware(log))
	r.Use(corsMiddleware(cfg.corsOrigin))
	// Parse (but do not require) a token on every request so the
	// rate limiter can key on the authenticated user when one is present.
	r.Use(authOptionalMiddleware(cfg.jwtSecret))

	// Liveness / readiness.
	health := func(c *gin.Context) {
		apierr.WriteData(c.Writer, http.StatusOK, gin.H{"status": "ok", "service": "gateway"})
	}
	r.GET("/healthz", health)
	r.GET("/health", health)

	registerRoutes(r, cfg)

	log.Info("listening", "addr", ":"+cfg.port)
	if err := r.Run(":" + cfg.port); err != nil {
		log.Error("gateway exited", "error", err)
	}
}
