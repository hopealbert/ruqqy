// Command catalogue is the Ruqqi Academy catalogue service (Phase 2).
//
// It owns programmes, modules (courses), lessons, documents and
// pathways, per REBUILD-BACKEND-PLAN.md §4.3 and
// docs/REBUILD-DATABASE-SCHEMA.md §2.
//
// The gateway forwards the full path (/api/v1/catalogue/...), so routes
// are registered with that prefix. Direct local access uses the same
// paths on the service port (default 8082).
package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/logging"
)

func main() {
	log := logging.New("catalogue")
	cfg := LoadConfig(log)

	if cfg.DatabaseURL == "" {
		log.Error("DATABASE_URL is not set; catalogue cannot run without a database")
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
		Store:     NewPGStore(pool, log),
		Log:       log,
		JWTSecret: cfg.JWTSecret,
	}

	log.Info("listening", "addr", ":"+cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv.Handler()); err != nil {
		log.Error("service exited", "error", err)
		os.Exit(1)
	}
}
