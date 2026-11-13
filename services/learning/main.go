// Command learning is the Ruqqi Academy learning service (Phase 3).
//
// It owns enrolments, session/milestone progress and course scores,
// per REBUILD-BACKEND-PLAN.md §4.4 and
// docs/REBUILD-DATABASE-SCHEMA.md §3.
//
// The gateway forwards the full path (/api/v1/learning/...), so routes
// are registered with that prefix. Direct local access uses the same
// paths on the service port (default 8083).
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
	log := logging.New("learning")
	cfg := LoadConfig(log)

	if cfg.InternalServiceToken == "" {
		log.Warn("INTERNAL_SERVICE_TOKEN is not set: /internal/* routes will reject every call with 401")
	}

	if cfg.DatabaseURL == "" {
		log.Error("DATABASE_URL is not set; learning cannot run without a database")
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
	// lesson.completed / milestone.completed / course.passed rows to
	// the platform service. It logs a warning and stays disabled
	// when PLATFORM_URL or INTERNAL_SERVICE_TOKEN is unset.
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
		Store:     NewPGStore(pool),
		Catalogue: NewCatalogueClient(cfg.CatalogueURL),
		Cfg:       cfg,
		Log:       log,
	}

	log.Info("listening", "addr", ":"+cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv.Handler()); err != nil {
		log.Error("service exited", "error", err)
		os.Exit(1)
	}
}
