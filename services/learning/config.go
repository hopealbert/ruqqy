package main

import (
	"log/slog"

	"github.com/hopealbert/ruqqiacademy/shared/config"
)

// Config is the learning service's environment configuration.
// Secrets come from the environment only; see .env.example.
type Config struct {
	Port         string
	DatabaseURL  string
	JWTSecret    string
	CatalogueURL string
	// InternalServiceToken is the shared bearer <redacted> other services
	// must present on /internal/* routes (INTERNAL_SERVICE_TOKEN).
	// No default: when unset, no internal call is accepted (every
	// /internal/* request answers 401).
	InternalServiceToken string
	// PlatformURL is the platform service's base URL, called directly
	// (not via the gateway) by the outbox relay.
	PlatformURL string
	// RelayTickSeconds is the outbox relay's poll interval
	// (RELAY_TICK_SECONDS, default 5); RelayBatchSize caps one relay
	// pass (RELAY_BATCH_SIZE, default 50). See shared/relay and the
	// README's "Outbox relay" section.
	RelayTickSeconds int
	RelayBatchSize   int
}

// LoadConfig reads the environment. A missing JWT_SECRET falls back to a
// dev-only value with a loud warning — never use that in production.
// The value must match the identity service's JWT_SECRET (and the
// gateway's) or token verification fails.
func LoadConfig(log *slog.Logger) Config {
	secret := config.Get("JWT_SECRET", "")
	if secret == "" {
		secret = "dev-only-change-me"
		log.Warn("JWT_SECRET is not set: using dev-only signing secret; do not run this way in production")
	}
	return Config{
		Port:                 config.Get("PORT", "8083"),
		DatabaseURL:          config.Get("DATABASE_URL", ""),
		JWTSecret:            secret,
		CatalogueURL:         config.Get("CATALOGUE_URL", "http://localhost:8082"),
		InternalServiceToken: config.Get("INTERNAL_SERVICE_TOKEN", ""),
		PlatformURL:          config.Get("PLATFORM_URL", "http://localhost:8086"),
		RelayTickSeconds:     config.GetInt("RELAY_TICK_SECONDS", 5),
		RelayBatchSize:       config.GetInt("RELAY_BATCH_SIZE", 50),
	}
}
