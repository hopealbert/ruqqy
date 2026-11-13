// Command platform is the Ruqqi Academy platform service (Phase 5).
//
// It owns settings, the activity log, the admin overview, email
// dispatch (Resend) and Meta Conversions API events, per
// REBUILD-BACKEND-PLAN.md §4.7 and §8 and
// docs/REBUILD-DATABASE-SCHEMA.md §6.
//
// The gateway forwards the full path (/api/v1/platform/...), so
// routes are registered with that prefix. Direct local access uses
// the same paths on the service port (default 8086).
package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/logging"
)

func main() {
	log := logging.New("platform")
	cfg := LoadConfig(log)

	if cfg.InternalServiceToken == "" {
		log.Warn("INTERNAL_SERVICE_TOKEN is not set: /events and /email will reject every call with 401")
	}
	if !metaEnvConfigured(cfg) {
		log.Info("meta CAPI is not configured: events will be recorded only, never forwarded to Meta")
	}
	if cfg.ResendAPIKey == "" {
		log.Info("resend is not configured (no RESEND_API_KEY and no settings row yet): /email will answer 501 NOT_CONFIGURED")
	}

	if cfg.DatabaseURL == "" {
		log.Error("DATABASE_URL is not set; platform cannot run without a database")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("could not connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	srv := &Server{
		Store: NewPGStore(pool),
		Cfg:   cfg,
		Log:   log,
	}

	log.Info("listening", "addr", ":"+cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv.Handler()); err != nil {
		log.Error("service exited", "error", err)
		os.Exit(1)
	}
}

// metaEnvConfigured reports whether the env fallback alone configures
// Meta CAPI (a settings row can still configure it at runtime).
func metaEnvConfigured(cfg Config) bool {
	return cfg.MetaPixelID != "" && cfg.MetaCAPIToken != ""
}
