// Command identity is the Ruqqi Academy identity service (Phase 1).
//
// It owns users, credentials, OAuth links, refresh-token sessions,
// verification tokens and staff grants, per REBUILD-BACKEND-PLAN.md §4.2
// and docs/REBUILD-DATABASE-SCHEMA.md §1.
//
// The gateway forwards the full path (/api/v1/identity/...), so routes
// are registered with that prefix. Direct local access uses the same
// paths on the service port (default 8081).
package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/logging"
	"github.com/hopealbert/ruqqiacademy/shared/relay"
)

func main() {
	log := logging.New("identity")
	cfg := LoadConfig(log)

	if cfg.InternalServiceToken == "" {
		log.Warn("INTERNAL_SERVICE_TOKEN is not set: learning enrolment lookups are skipped and tokens are issued with enrolled=[]")
	}

	if cfg.DatabaseURL == "" {
		log.Error("DATABASE_URL is not set; identity cannot run without a database")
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

	// Outbox relay (plan §5): one goroutine delivers unpublished
	// user.created / user.verified / password.reset /
	// permissions.changed rows to the platform service. It logs a
	// warning and stays disabled when PLATFORM_URL or
	// INTERNAL_SERVICE_TOKEN is unset.
	relayCtx, stopRelay := context.WithCancel(context.Background())
	defer stopRelay()
	go relay.Run(relayCtx, pool, relay.Config{
		PlatformURL: cfg.PlatformURL,
		Token:       cfg.InternalServiceToken,
		Tick:        time.Duration(cfg.RelayTickSeconds) * time.Second,
		BatchSize:   cfg.RelayBatchSize,
		Log:         log,
	})

	srv := &Server{
		Store:    NewPGStore(pool),
		Mailer:   NewMailer(cfg, log),
		Google:   NewGoogleClient(cfg),
		Learning: NewLearningClient(cfg.LearningURL, cfg.InternalServiceToken),
		Cfg:      cfg,
		Log:      log,
	}

	log.Info("listening", "addr", ":"+cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv.Handler()); err != nil {
		log.Error("service exited", "error", err)
		os.Exit(1)
	}
}
