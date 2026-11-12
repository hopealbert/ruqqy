package main

import (
	"log/slog"

	"github.com/hopealbert/ruqqiacademy/shared/config"
)

// Config is the catalogue service's environment configuration.
// Secrets come from the environment only; see .env.example.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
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
		Port:        config.Get("PORT", "8082"),
		DatabaseURL: config.Get("DATABASE_URL", ""),
		JWTSecret:   secret,
	}
}
