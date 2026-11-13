package main

import (
	"log/slog"

	"github.com/hopealbert/ruqqiacademy/shared/config"
)

// Config is the commerce service's environment configuration.
// Secrets come from the environment only; see .env.example.
type Config struct {
	Port                 string
	DatabaseURL          string
	JWTSecret            string
	CatalogueURL         string
	LearningURL          string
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

// LoadConfig reads the environment. A missing JWT_SECRET falls back
// to a dev-only value with a loud warning — never use that in
// production. The value must match the identity service's JWT_SECRET
// (and the gateway's) or token verification fails.
//
// INTERNAL_SERVICE_TOKEN has no default: without it the learning
// client cannot authenticate its internal calls, so enrolment calls
// fail closed (503) instead of proceeding unauthenticated. That is
// logged as a warning here so a misconfigured deploy is visible at
// startup rather than at the first checkout.
func LoadConfig(log *slog.Logger) Config {
	secret := config.Get("JWT_SECRET", "")
	if secret == "" {
		secret = "dev-only-change-me"
		log.Warn("JWT_SECRET is not set: using dev-only signing secret; do not run this way in production")
	}
	token := config.Get("INTERNAL_SERVICE_TOKEN", "")
	if token == "" {
		log.Warn("INTERNAL_SERVICE_TOKEN is not set: enrolment calls to the learning service will fail closed with 503")
	}
	return Config{
		Port:                 config.Get("PORT", "8084"),
		DatabaseURL:          config.Get("DATABASE_URL", ""),
		JWTSecret:            secret,
		CatalogueURL:         config.Get("CATALOGUE_URL", "http://localhost:8082"),
		LearningURL:          config.Get("LEARNING_URL", "http://localhost:8083"),
		InternalServiceToken: token,
		PlatformURL:          config.Get("PLATFORM_URL", "http://localhost:8086"),
		RelayTickSeconds:     config.GetInt("RELAY_TICK_SECONDS", 5),
		RelayBatchSize:       config.GetInt("RELAY_BATCH_SIZE", 50),
	}
}
