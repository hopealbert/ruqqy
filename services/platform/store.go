// Store is the platform service's data layer.
//
// Pagination: cursor is opaque ("" = first page) and limit is
// clamped to 1..100 by the implementation (default 20) — see
// pagination.go. ListActivity orders newest first and returns at
// most limit+1 rows so the handler can compute next_cursor.
package main

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Sentinel errors. Handlers map these to the API error envelope; the
// store never writes HTTP responses.
var (
	// ErrNotFound is returned when the requested row does not exist.
	ErrNotFound = errors.New("platform: not found")
	// ErrConflict is returned when an insert violates a uniqueness
	// rule the caller should surface as a conflict.
	ErrConflict = errors.New("platform: conflict")
)

type Store interface {
	// Ping checks database reachability (used by /ready).
	Ping(ctx context.Context) error

	// ListSettings returns every settings row, ordered by key.
	ListSettings(ctx context.Context) ([]*Setting, error)
	// GetSetting returns the value for key, and whether a row exists.
	GetSetting(ctx context.Context, key string) (string, bool, error)
	// UpsertSettings inserts or replaces each given setting and
	// returns the stored rows, ordered by key.
	UpsertSettings(ctx context.Context, settings []SettingInput) ([]*Setting, error)

	// IngestEvent inserts an activity row for the envelope event_id.
	// It is idempotent on event_id: when a row with that event_id
	// already exists, the existing row is returned with deduped=true
	// and no second row is written. The metadata map is stored as
	// the row's metadata JSONB.
	IngestEvent(ctx context.Context, eventID uuid.UUID, userID *uuid.UUID, eventType string, metadata map[string]any) (*ActivityEvent, bool, error)
	// UpdateActivityMetadata merges patch into the row's metadata
	// JSONB (metadata = metadata || patch). Used to record the CAPI
	// outcome on the ingested row.
	UpdateActivityMetadata(ctx context.Context, id uuid.UUID, patch map[string]any) error
	// ListActivity returns activity rows newest first, filtered by
	// type and/or user, resuming after cursor. It returns at most
	// limit+1 rows; the handler slices the page and computes
	// next_cursor from the extra row.
	ListActivity(ctx context.Context, f ActivityFilter) ([]*ActivityEvent, error)
	// CountActivityByType returns one count per event type present.
	CountActivityByType(ctx context.Context) (map[string]int, error)
	// CountActivityTotal returns the total number of activity rows.
	CountActivityTotal(ctx context.Context) (int, error)
	// CountWaitlistSignups counts waitlist.signed_up and legacy
	// waitlist_signup activity events.
	CountWaitlistSignups(ctx context.Context) (int, error)
	// CountContactSubmissions returns the contact_submissions count.
	CountContactSubmissions(ctx context.Context) (int, error)
	// RecentActivity returns the newest activity rows (limit rows).
	RecentActivity(ctx context.Context, limit int) ([]*ActivityEvent, error)
	// AtRiskStudents returns users with an order.completed (or
	// legacy CHECKOUT_COMPLETED) event but no lesson.completed (or
	// legacy SESSION_COMPLETED) event since `since`. See
	// AtRiskStudent in types.go for the heuristic.
	AtRiskStudents(ctx context.Context, since time.Time) ([]*AtRiskStudent, error)

	// CreateContactSubmission stores a /contact form submission.
	CreateContactSubmission(ctx context.Context, name, email, message string) (*ContactSubmission, error)

	// InsertAuditLog appends an audit_log row. details must never
	// carry secret values (callers pass key names, not values).
	InsertAuditLog(ctx context.Context, actorID uuid.UUID, action, targetType string, targetID *uuid.UUID, details map[string]any) error
}
