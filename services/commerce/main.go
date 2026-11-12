// Command commerce is the Ruqqi Academy commerce service (Phase 4).
//
// It owns orders, discount codes and pricing settings, per
// REBUILD-BACKEND-PLAN.md §4.5 and docs/REBUILD-DATABASE-SCHEMA.md
// §4.
//
// The gateway forwards the full path (/api/v1/commerce/...), so the
// service serves those routes directly on its own port (default
// 8084).
package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/logging"
)

func main() {
	log := logging.New("commerce")
	cfg := LoadConfig(log)

	if cfg.DatabaseURL == "" {
		log.Error("DATABASE_URL is not set; commerce cannot run without a database")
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
		Store:     NewPGStore(pool),
		Catalogue: NewCatalogueClient(cfg.CatalogueURL),
		Learning:  NewLearningClient(cfg.LearningURL, cfg.InternalServiceToken),
		Cfg:       cfg,
		Log:       log,
	}

	log.Info("listening", "addr", ":"+cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv.Handler()); err != nil {
		log.Error("service exited", "error", err)
		os.Exit(1)
	}
}
