package main

import (
	"log/slog"

	"github.com/hopealbert/ruqqy/shared/config"
)

// Config is the platform service's environment configuration.
// Secrets come from the environment only; see .env.example.
//
// Settings rows (services/platform settings table) are the config
// source for Meta CAPI and Resend at request time — see
// resolveMetaConfigs / resolveResendConfig in capi.go and email.go.
// The env vars below are the fallback/override for local dev:
// a settings row wins when present and non-empty, else the env var,
// else the feature is unconfigured and degrades cleanly (CAPI:
// logged only; email: 501 NOT_CONFIGURED).
//
// Meta has two config forms. The meta_pixels settings list
// ([{pixel_id, capi_access_token, label, enabled}]) is the runtime
// source: an admin adds a pixel any time ads are running, no rebuild,
// no redeploy; the legacy single keys below apply only while no list
// is saved.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	// Environment is the runtime environment ("production", "development",
	// "test"). It defaults to "production" when unset. It gates
	// Meta test_event_code: a test code is only ever sent in a
	// non-production environment. The box runs production; local dev
	// sets ENVIRONMENT=development.
	Environment string
	// InternalServiceToken is the shared bearer <redacted> other services
	// must present on /events and /email (INTERNAL_SERVICE_TOKEN).
	// No default: when unset, no internal call is accepted (every
	// internal request answers 401). Same pattern as the learning
	// service's /internal/* routes (Phase 4).
	InternalServiceToken string

	// Meta Conversions API fallbacks (env). The settings keys
	// meta_pixel_id / meta_capi_token / meta_test_event_code win
	// when set; these apply only when the settings row is absent.
	MetaPixelID       string // NEXT_PUBLIC_META_PIXEL_ID
	MetaCAPIToken     string // META_CAPI_ACCESS_TOKEN
	MetaTestEventCode string // META_TEST_EVENT_CODE
	// MetaGraphBaseURL is the Graph API base. Default
	// https://graph.facebook.com; overridable for tests (a local
	// httptest server standing in for Meta). Never points at a
	// real Meta endpoint with fake credentials.
	MetaGraphBaseURL string

	// Resend fallbacks (env). The settings key resend_api_key wins
	// when set; RESEND_API_KEY applies only when it is absent.
	// EMAIL_FROM has no settings key — it stays env-only.
	ResendAPIKey  string // RESEND_API_KEY
	ResendBaseURL string // RESEND_API_URL, default https://api.resend.com
	EmailFrom     string // EMAIL_FROM
	SupportEmail  string // SUPPORT_EMAIL (settings key support_email wins)
}

// LoadConfig reads the environment. A missing JWT_SECRET falls back to a
// dev-only value with a loud warning — never use that in production.
// The value must match the identity service's JWT_SECRET (and the
// gateway's) or token verification fails.
func LoadConfig(log *slog.Logger) Config {
	secret := config.Get("JWT_SECRET", "")
	if secret == "" {
		secret = "dev-only-secret-do-not-use-in-production"
		log.Warn("JWT_SECRET is not set: using dev-only signing secret; do not run this way in production")
	}
	return Config{
		Port:                 config.Get("PORT", "8086"),
		DatabaseURL:          config.Get("DATABASE_URL", ""),
		JWTSecret:            secret,
		InternalServiceToken: config.Get("INTERNAL_SERVICE_TOKEN", ""),
		MetaPixelID:          config.Get("NEXT_PUBLIC_META_PIXEL_ID", ""),
		MetaCAPIToken:        config.Get("META_CAPI_ACCESS_TOKEN", ""),
		MetaTestEventCode:    config.Get("META_TEST_EVENT_CODE", ""),
		MetaGraphBaseURL:     config.Get("META_GRAPH_BASE_URL", "https://graph.facebook.com"),
		ResendAPIKey:         config.Get("RESEND_API_KEY", ""),
		ResendBaseURL:        config.Get("RESEND_API_URL", "https://api.resend.com"),
		EmailFrom:            config.Get("EMAIL_FROM", ""),
		SupportEmail:         config.Get("SUPPORT_EMAIL", ""),
		Environment:          config.Get("ENVIRONMENT", "production"),
	}
}

// environment returns the runtime environment, defaulting to
// "production" when unset (a zero-value Config is production — the
// safe default).
func (c Config) environment() string {
	if c.Environment == "" {
		return "production"
	}
	return c.Environment
}

// isProduction reports whether this service is the live site.
func (c Config) isProduction() bool { return c.environment() == "production" }
