// Package migrate applies plain-SQL migrations from a directory.
//
// Migration files are named <version>_<name>.up.sql (e.g.
// 000001_identity_schema.up.sql). Applied versions are recorded in the
// schema_migrations table, so Apply is idempotent and safe to run on
// every start (the pattern the Docker entrypoint uses). Each file runs
// in a single transaction. Down migrations are manual — this package
// only ever moves forward.
package migrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Apply applies every *.up.sql file in dir (lexical order) that is not
// already recorded in schema_migrations, and returns the versions it
// applied. It creates schema_migrations when missing.
func Apply(ctx context.Context, pool *pgxpool.Pool, dir string) ([]int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("migrate: read dir %s: %w", dir, err)
	}
	files := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".up.sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    INT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		return nil, fmt.Errorf("migrate: create schema_migrations: %w", err)
	}

	applied := []int{}
	for _, name := range files {
		version, err := versionOf(name)
		if err != nil {
			return applied, err
		}
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`,
			version).Scan(&exists); err != nil {
			return applied, fmt.Errorf("migrate: check version %d: %w", version, err)
		}
		if exists {
			continue
		}
		sql, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return applied, fmt.Errorf("migrate: read %s: %w", name, err)
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return applied, fmt.Errorf("migrate: begin: %w", err)
		}
		// No arguments: pgx sends this as a simple query, which allows
		// multiple statements in one file.
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("migrate: apply %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("migrate: record %s: %w", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return applied, fmt.Errorf("migrate: commit %s: %w", name, err)
		}
		applied = append(applied, version)
	}
	return applied, nil
}

// EnsureDatabase connects to adminURL (a DSN for the maintenance
// database, e.g. .../postgres) and creates dbName when it does not
// exist. The caller must have CREATEDB privilege (local dev only).
func EnsureDatabase(ctx context.Context, adminURL, dbName string) error {
	pool, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		return fmt.Errorf("migrate: admin connect: %w", err)
	}
	defer pool.Close()
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, dbName).Scan(&exists); err != nil {
		return fmt.Errorf("migrate: check database: %w", err)
	}
	if exists {
		return nil
	}
	// Identifiers cannot be parameters; quote the name safely.
	if _, err := pool.Exec(ctx, `CREATE DATABASE `+quoteIdent(dbName)); err != nil {
		return fmt.Errorf("migrate: create database %s: %w", dbName, err)
	}
	return nil
}

// versionOf parses the leading integer of a migration file name
// (000001_foo.up.sql -> 1).
func versionOf(name string) (int, error) {
	parts := strings.SplitN(name, "_", 2)
	if len(parts) != 2 {
		return 0, fmt.Errorf("migrate: bad migration file name %q", name)
	}
	v, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("migrate: bad migration file name %q: %w", name, err)
	}
	return v, nil
}

// quoteIdent double-quotes a PostgreSQL identifier, escaping embedded
// double quotes.
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
