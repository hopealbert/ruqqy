// Package main is the Ruqqi Academy content service (Phase 5).
//
// It owns blog posts, waitlist signups, marketing-page copy and
// information-board announcements, per REBUILD-BACKEND-PLAN.md §4.6
// and docs/REBUILD-DATABASE-SCHEMA.md §5.
//
// The gateway forwards the full path (/api/v1/content/...), so routes
// are registered with that prefix. Direct local access uses the same
// paths on the service port (default 8085).
//
// This file holds the environment configuration. Secrets come from the
// environment only; see .env.example.
package main

import (
	"log/slog"

	"github.com/hopealbert/ruqqiacademy/shared/config"
)

// Config is the content service's environment configuration.
type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     string
	CatalogueURL  string // catalogue service base URL (programme resolution)
	PublicBaseURL string // public site base URL, used for RSS item links
	// PlatformURL is the platform service's base URL, called directly
	// (not via the gateway) by the outbox relay.
	PlatformURL string
	// Shared service-to-service bearer token presented to the
	// platform's /events route; must match the platform's
	// INTERNAL_SERVICE_TOKEN. When unset, the relay stays disabled.
	InternalServiceToken string
	// RelayTickSeconds is the outbox relay's poll interval
	// (RELAY_TICK_SECONDS, default 5); RelayBatchSize caps one relay
	// pass (RELAY_BATCH_SIZE, default 50). See shared/relay and the
	// README's "Outbox relay" section.
	RelayTickSeconds int
	RelayBatchSize   int
}

// LoadConfig reads the environment. A missing JWT_SECRET falls back to
// a dev-only value with a loud warning — never use that in production.
// The value must match the identity service's JWT_SECRET (and the
// gateway's) or token verification fails.
func LoadConfig(log *slog.Logger) Config {
	secret := config.Get("JWT_SECRET", "")
	if secret == "" {
		secret = "dev-only-change-me"
		log.Warn("JWT_SECRET is not set: using dev-only signing secret; do not run this way in production")
	}
	return Config{
		Port:                 config.Get("PORT", "8085"),
		DatabaseURL:          config.Get("DATABASE_URL", ""),
		JWTSecret:            secret,
		CatalogueURL:         config.Get("CATALOGUE_URL", "http://localhost:8082"),
		PublicBaseURL:        config.Get("PUBLIC_BASE_URL", "http://localhost:8080"),
		PlatformURL:          config.Get("PLATFORM_URL", "http://localhost:8086"),
		InternalServiceToken: config.Get("INTERNAL_SERVICE_TOKEN", ""),
		RelayTickSeconds:     config.GetInt("RELAY_TICK_SECONDS", 5),
		RelayBatchSize:       config.GetInt("RELAY_BATCH_SIZE", 50),
	}
}
