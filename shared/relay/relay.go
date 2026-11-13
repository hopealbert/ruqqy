// Package relay moves unpublished outbox rows to the platform service's
// event ingestion endpoint (POST /api/v1/platform/events), per
// REBUILD-BACKEND-PLAN.md §5.
//
// Every producing service runs one relay goroutine (started from its
// main, sharing the service's database pool): it polls its own outbox
// table for rows with published_at IS NULL, oldest first, and POSTs
// each to the platform with the fixed envelope:
//
//	{"event_id": "<uuid>", "type": "<domain event>", "aggregate": "order",
//	 "aggregate_id": "<uuid>", "user_id": "<uuid or null>", "payload": {...},
//	 "occurred_at": "<rfc3339>", "consent": true|false}
//
// Delivery is at-least-once: a row is marked published only after the
// platform answers 2xx, and the platform dedupes by event_id, so a
// redelivery after a crash or a duplicate relay is safe. A failed
// delivery is never dropped and never crashes the relay: it is logged
// and retried on the next tick.
//
// The relay calls the platform service directly (PLATFORM_URL), never
// through the gateway — the gateway's /platform/events route requires
// a user JWT, while service-to-service calls authenticate with the
// shared INTERNAL_SERVICE_TOKEN bearer token. When PLATFORM_URL or the
// token is unset, the relay logs a warning at startup and stays
// disabled; the service itself keeps running and outbox rows simply
// accumulate until the relay is configured.
package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DefaultTick is the poll interval between relay passes.
const DefaultTick = 5 * time.Second

// DefaultBatchSize is the maximum number of unpublished rows one
// relay pass attempts to deliver.
const DefaultBatchSize = 50

// Config is the relay's configuration, read from the environment by
// each service's LoadConfig (see the service READMEs).
type Config struct {
	// PlatformURL is the platform service's base URL, e.g.
	// "http://localhost:8086". No default that reaches a real
	// service: when empty the relay stays disabled.
	PlatformURL string
	// Token is the shared INTERNAL_SERVICE_TOKEN bearer token the
	// platform's POST /events endpoint expects. When empty the
	// relay stays disabled.
	Token string
	// Tick is the poll interval; <= 0 means DefaultTick.
	Tick time.Duration
	// BatchSize caps one pass; <= 0 means DefaultBatchSize.
	BatchSize int
	// Log receives relay lines; nil falls back to slog.Default().
	Log *slog.Logger
	// HTTPClient performs the POST; nil means a client with a 5s
	// timeout. Tests inject a stub transport through this field.
	HTTPClient *http.Client
}

func (c Config) tick() time.Duration {
	if c.Tick <= 0 {
		return DefaultTick
	}
	return c.Tick
}

func (c Config) batchSize() int {
	if c.BatchSize <= 0 {
		return DefaultBatchSize
	}
	return c.BatchSize
}

func (c Config) log() *slog.Logger {
	if c.Log == nil {
		return slog.Default()
	}
	return c.Log
}

func (c Config) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 5 * time.Second}
}

// Enabled reports whether the relay has the configuration it needs
// to deliver (platform URL + service token).
func (c Config) Enabled() bool {
	return c.PlatformURL != "" && c.Token != ""
}

// outboxRow is one unpublished row of a service's outbox table.
type outboxRow struct {
	ID          string
	EventID     string
	Aggregate   string
	AggregateID string
	Type        string
	Payload     json.RawMessage
	CreatedAt   time.Time
}

// envelope is the fixed event envelope POSTed to the platform
// (plan §5). user_id and consent are derived from the stored
// payload when the writer put them there; otherwise user_id is null
// and consent is false.
type envelope struct {
	EventID     string          `json:"event_id"`
	Type        string          `json:"type"`
	Aggregate   string          `json:"aggregate"`
	AggregateID string          `json:"aggregate_id"`
	UserID      *string         `json:"user_id"`
	Payload     json.RawMessage `json:"payload"`
	OccurredAt  string          `json:"occurred_at"`
	Consent     bool            `json:"consent"`
}

// buildEnvelope derives the platform envelope from a stored outbox
// row. user_id comes from payload["user_id"] when it is a valid
// UUID string; consent comes from payload["consent"] when it is a
// JSON boolean. Neither is ever invented: an absent user_id is
// null, an absent consent is false.
func buildEnvelope(row outboxRow) envelope {
	env := envelope{
		EventID:     row.EventID,
		Type:        row.Type,
		Aggregate:   row.Aggregate,
		AggregateID: row.AggregateID,
		Payload:     row.Payload,
		OccurredAt:  row.CreatedAt.UTC().Format(time.RFC3339),
	}
	var payload map[string]any
	if err := json.Unmarshal(row.Payload, &payload); err == nil {
		if raw, ok := payload["user_id"].(string); ok {
			if _, err := uuid.Parse(raw); err == nil {
				env.UserID = &raw
			}
		}
		if consent, ok := payload["consent"].(bool); ok {
			env.Consent = consent
		}
	}
	return env
}

// Run is the relay loop: one pass per tick until ctx is done. It
// never returns an error for a failed delivery — failures are logged
// and retried next tick. When the relay is not configured it logs
// once and returns immediately.
func Run(ctx context.Context, pool *pgxpool.Pool, cfg Config) {
	log := cfg.log()
	if !cfg.Enabled() {
		log.Warn("outbox relay disabled: set PLATFORM_URL and INTERNAL_SERVICE_TOKEN to deliver events to the platform service")
		return
	}
	log.Info("outbox relay started", "platform_url", cfg.PlatformURL, "tick", cfg.tick().String(), "batch_size", cfg.batchSize())
	ticker := time.NewTicker(cfg.tick())
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Info("outbox relay stopped")
			return
		case <-ticker.C:
		}
		delivered, failed := DeliverOnce(ctx, pool, cfg)
		if delivered > 0 || failed > 0 {
			log.Info("outbox relay pass finished", "delivered", delivered, "failed", failed)
		}
	}
}

// DeliverOnce delivers a single batch of unpublished outbox rows
// and returns how many were delivered and how many failed. A failed
// row is left unpublished for the next pass. A row is marked
// published only after the platform answers 2xx, so a crash between
// POST and mark produces a safe duplicate delivery (the platform
// dedupes by event_id).
func DeliverOnce(ctx context.Context, pool *pgxpool.Pool, cfg Config) (delivered, failed int) {
	log := cfg.log()
	rows, err := fetchUnpublished(ctx, pool, cfg.batchSize())
	if err != nil {
		log.Error("outbox relay: could not fetch unpublished rows", "error", err)
		return 0, 0
	}
	for _, row := range rows {
		if err := deliverRow(ctx, pool, cfg, row); err != nil {
			log.Warn("outbox relay: delivery failed; row stays unpublished and will be retried",
				"event_id", row.EventID, "type", row.Type, "error", err)
			failed++
			continue
		}
		delivered++
	}
	return delivered, failed
}

// fetchUnpublished returns up to limit unpublished outbox rows,
// oldest first.
func fetchUnpublished(ctx context.Context, pool *pgxpool.Pool, limit int) ([]outboxRow, error) {
	rows, err := pool.Query(ctx,
		`SELECT id, event_id, aggregate, aggregate_id, type, payload, created_at
		 FROM outbox WHERE published_at IS NULL
		 ORDER BY created_at ASC, id ASC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]outboxRow, 0, limit)
	for rows.Next() {
		var row outboxRow
		if err := rows.Scan(
			&row.ID, &row.EventID, &row.Aggregate, &row.AggregateID,
			&row.Type, &row.Payload, &row.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// deliverRow POSTs one row's envelope to the platform and, on a 2xx
// answer, marks the row published. Any other outcome is an error and
// the row stays unpublished.
func deliverRow(ctx context.Context, pool *pgxpool.Pool, cfg Config, row outboxRow) error {
	body, err := json.Marshal(buildEnvelope(row))
	if err != nil {
		return fmt.Errorf("marshal envelope: %w", err)
	}
	url := cfg.PlatformURL + "/api/v1/platform/events"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	resp, err := cfg.client().Do(req)
	if err != nil {
		return fmt.Errorf("POST %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("POST %s: platform answered %s", url, resp.Status)
	}
	tag, err := pool.Exec(ctx,
		`UPDATE outbox SET published_at = now() WHERE id = $1 AND published_at IS NULL`,
		row.ID)
	if err != nil {
		return fmt.Errorf("mark published: %w", err)
	}
	if tag.RowsAffected() != 1 {
		// Another relay already marked it (two instances running):
		// the platform dedupes by event_id, so the duplicate
		// delivery is harmless.
		return errors.New("outbox row already published by another relay instance")
	}
	return nil
}
