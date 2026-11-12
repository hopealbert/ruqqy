// Command migrate applies the catalogue service's SQL migrations.
//
// Usage (from services/catalogue):
//
//	DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_catalogue_dev go run ./cmd/migrate
//
// The target database is created when it does not exist yet (local dev
// only — the connecting role needs CREATEDB). Migrations live in
// MIGRATIONS_DIR (default "migrations") and are applied in order, once,
// via shared/migrate. This is the same runner the Docker entrypoint
// will use; other services get their own copy.
package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqiacademy/shared/migrate"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "migrations"
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		// Maybe the database itself is missing: try creating it via
		// the maintenance database, then reconnect once.
		pool.Close()
		if cerr := createDatabase(ctx, databaseURL); cerr != nil {
			log.Fatalf("connect: %v (create database: %v)", err, cerr)
		}
		pool, err = pgxpool.New(ctx, databaseURL)
		if err != nil {
			log.Fatalf("reconnect: %v", err)
		}
		if err := pool.Ping(ctx); err != nil {
			log.Fatalf("ping after create: %v", err)
		}
	}
	defer pool.Close()

	applied, err := migrate.Apply(ctx, pool, dir)
	if err != nil {
		log.Fatalf("apply migrations: %v", err)
	}
	if len(applied) == 0 {
		fmt.Println("migrations: already up to date")
		return
	}
	fmt.Printf("migrations: applied versions %v\n", applied)
}

// createDatabase parses databaseURL, connects to the maintenance
// database on the same server ("postgres") and creates the target
// database when missing.
func createDatabase(ctx context.Context, databaseURL string) error {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return err
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return fmt.Errorf("DATABASE_URL has no database name")
	}
	admin := *u
	admin.Path = "/postgres"
	if err := migrate.EnsureDatabase(ctx, admin.String(), dbName); err != nil {
		return err
	}
	return nil
}
