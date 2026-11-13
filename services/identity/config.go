package main

import (
	"log/slog"

	"github.com/hopealbert/ruqqiacademy/shared/config"
)

// Config is the identity service's environment configuration.
// Secrets come from the environment only; see .env.example.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string

	// Google OAuth (env-gated: empty client id/secret disables sign-in).
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURI  string
	GoogleEnabled      bool

	// Email dispatch via Resend (env-gated: empty key disables sending;
	// the mailer then logs the link in dev instead).
	ResendAPIKey  string
	ResendAPIURL  string
	EmailFrom     string
	SupportEmail  string
	FrontendURL   string
	CookieSecure  bool
	PublicBaseURL string // base URL used in emailed links (verification, reset)

	// Learning service, for the enrolled[] claim (Phase 4): at signin
	// and refresh, identity asks learning for the user's enrolments.
	// Any failure degrades to enrolled=[] (see learning.go).
	LearningURL string
	// Shared service-to-service bearer token presented to learning's
	// /internal/* routes; must match learning's INTERNAL_SERVICE_TOKEN.
	// When unset, the learning call is skipped (enrolled=[]).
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
func LoadConfig(log *slog.Logger) Config {
	secret := config.Get("JWT_SECRET", "")
	if secret == "" {
		secret = "dev-only-change-me"
		log.Warn("JWT_SECRET is not set: using dev-only signing secret; do not run this way in production")
	}
	redirectURI := config.Get("GOOGLE_REDIRECT_URI", "http://localhost:8080/api/v1/identity/auth/google/callback")
	return Config{
		Port:                 config.Get("PORT", "8081"),
		DatabaseURL:          config.Get("DATABASE_URL", ""),
		JWTSecret:            secret,
		GoogleClientID:       config.Get("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:   config.Get("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURI:    redirectURI,
		GoogleEnabled:        config.Get("GOOGLE_CLIENT_ID", "") != "" && config.Get("GOOGLE_CLIENT_SECRET", "") != "",
		ResendAPIKey:         config.Get("RESEND_API_KEY", ""),
		ResendAPIURL:         config.Get("RESEND_API_URL", "https://api.resend.com"),
		EmailFrom:            config.Get("EMAIL_FROM", ""),
		SupportEmail:         config.Get("SUPPORT_EMAIL", ""),
		FrontendURL:          config.Get("FRONTEND_URL", "http://localhost:3000"),
		CookieSecure:         config.Get("COOKIE_SECURE", "false") == "true",
		PublicBaseURL:        config.Get("PUBLIC_BASE_URL", "http://localhost:8080"),
		LearningURL:          config.Get("LEARNING_URL", "http://localhost:8083"),
		InternalServiceToken: config.Get("INTERNAL_SERVICE_TOKEN", ""),
		PlatformURL:          config.Get("PLATFORM_URL", "http://localhost:8086"),
		RelayTickSeconds:     config.GetInt("RELAY_TICK_SECONDS", 5),
		RelayBatchSize:       config.GetInt("RELAY_BATCH_SIZE", 50),
	}
}
