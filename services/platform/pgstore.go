package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool opens a pgx connection pool and verifies it with a ping.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// pgStore is the PostgreSQL implementation of Store.
type pgStore struct {
	pool *pgxpool.Pool
}

// NewPGStore wraps pool as a Store.
func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

func (s *pgStore) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// --- settings -------------------------------------------------------

func (s *pgStore) ListSettings(ctx context.Context) ([]*Setting, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, value, updated_at FROM settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Setting{}
	for rows.Next() {
		st := &Setting{}
		if err := rows.Scan(&st.Key, &st.Value, &st.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *pgStore) GetSetting(ctx context.Context, key string) (string, bool, error) {
	var value string
	err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&value)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return value, true, nil
}

func (s *pgStore) UpsertSettings(ctx context.Context, settings []SettingInput) ([]*Setting, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, in := range settings {
		if _, err := tx.Exec(ctx,
			`INSERT INTO settings (key, value) VALUES ($1, $2)
			 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`,
			in.Key, in.Value); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.ListSettings(ctx)
}

// --- activity log ---------------------------------------------------

func scanActivityEvent(row pgx.Row) (*ActivityEvent, error) {
	ev := &ActivityEvent{}
	var rawMeta []byte
	var eventID *uuid.UUID
	var userID *uuid.UUID
	if err := row.Scan(&ev.ID, &eventID, &userID, &ev.Type, &rawMeta, &ev.CreatedAt); err != nil {
		return nil, err
	}
	ev.EventID = eventID
	ev.UserID = userID
	if len(rawMeta) > 0 {
		meta := map[string]any{}
		if err := json.Unmarshal(rawMeta, &meta); err != nil {
			return nil, err
		}
		ev.Metadata = meta
	}
	return ev, nil
}

const activityColumns = `id, event_id, user_id, type, metadata, created_at`

func (s *pgStore) IngestEvent(ctx context.Context, eventID uuid.UUID, userID *uuid.UUID, eventType string, metadata map[string]any) (*ActivityEvent, bool, error) {
	metaJSON, err := json.Marshal(metadata)
	if err != nil {
		return nil, false, err
	}
	return s.ingestEventInsert(ctx, eventID, userID, eventType, metaJSON)
}

// ingestEventInsert performs the INSERT ... ON CONFLICT DO NOTHING
// and, when the insert was a duplicate no-op, reads the existing row.
func (s *pgStore) ingestEventInsert(ctx context.Context, eventID uuid.UUID, userID *uuid.UUID, eventType string, metaJSON []byte) (*ActivityEvent, bool, error) {
	ev, err := scanActivityEvent(s.pool.QueryRow(ctx,
		`INSERT INTO activity_events (event_id, user_id, type, metadata)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (event_id) DO NOTHING
		 RETURNING `+activityColumns,
		eventID, userID, eventType, metaJSON))
	if err == nil {
		return ev, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, err
	}
	// Duplicate: return the row that already holds this event_id.
	existing, err := scanActivityEvent(s.pool.QueryRow(ctx,
		`SELECT `+activityColumns+` FROM activity_events WHERE event_id = $1`, eventID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, ErrNotFound
		}
		return nil, false, err
	}
	return existing, true, nil
}

func (s *pgStore) UpdateActivityMetadata(ctx context.Context, id uuid.UUID, patch map[string]any) error {
	patchJSON, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE activity_events SET metadata = COALESCE(metadata, '{}'::jsonb) || $2::jsonb WHERE id = $1`,
		id, patchJSON)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *pgStore) ListActivity(ctx context.Context, f ActivityFilter) ([]*ActivityEvent, error) {
	limit := clampLimit(f.Limit)
	// Newest first, id as tiebreak. The cursor is (created_at, id)
	// from EncodeCursor; resume strictly before it.
	query := `SELECT ` + activityColumns + ` FROM activity_events WHERE 1=1`
	args := []any{}
	n := 0
	add := func(v any) string {
		n++
		args = append(args, v)
		return "$" + itoa(n)
	}
	if f.Type != "" {
		query += ` AND type = ` + add(f.Type)
	}
	if f.UserID != nil {
		query += ` AND user_id = ` + add(*f.UserID)
	}
	if f.Cursor != "" {
		if t, id, err := DecodeCursor(f.Cursor); err == nil {
			uid, uerr := uuid.Parse(id)
			if uerr == nil {
				query += ` AND (created_at, id) < (` + add(t) + `, ` + add(uid) + `)`
			}
		}
		// A malformed cursor is treated as the first page (same
		// convention as the identity/catalogue/learning services).
	}
	// limit+1 rows: the extra row tells the handler a next page exists.
	query += ` ORDER BY created_at DESC, id DESC LIMIT ` + add(limit+1)
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*ActivityEvent{}
	for rows.Next() {
		ev, err := scanActivityEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (s *pgStore) CountActivityByType(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `SELECT type, COUNT(*) FROM activity_events GROUP BY type ORDER BY type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var typ string
		var n int
		if err := rows.Scan(&typ, &n); err != nil {
			return nil, err
		}
		out[typ] = n
	}
	return out, rows.Err()
}

func (s *pgStore) CountActivityTotal(ctx context.Context) (int, error) {
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM activity_events`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *pgStore) CountWaitlistSignups(ctx context.Context) (int, error) {
	var n int
	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM activity_events WHERE type IN ('waitlist.signed_up', 'waitlist_signup')`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *pgStore) CountContactSubmissions(ctx context.Context) (int, error) {
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM contact_submissions`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *pgStore) RecentActivity(ctx context.Context, limit int) ([]*ActivityEvent, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+activityColumns+` FROM activity_events ORDER BY created_at DESC, id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*ActivityEvent{}
	for rows.Next() {
		ev, err := scanActivityEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (s *pgStore) AtRiskStudents(ctx context.Context, since time.Time) ([]*AtRiskStudent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT o.user_id,
		       MAX(o.created_at) AS last_order_at,
		       (SELECT MAX(l.created_at) FROM activity_events l
		         WHERE l.user_id = o.user_id
		           AND l.type IN ('lesson.completed', 'SESSION_COMPLETED')) AS last_lesson_at
		FROM activity_events o
		WHERE o.user_id IS NOT NULL
		  AND o.type IN ('order.completed', 'CHECKOUT_COMPLETED')
		  AND NOT EXISTS (
		    SELECT 1 FROM activity_events l
		    WHERE l.user_id = o.user_id
		      AND l.type IN ('lesson.completed', 'SESSION_COMPLETED')
		      AND l.created_at >= $1
		  )
		GROUP BY o.user_id
		ORDER BY last_order_at DESC`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*AtRiskStudent{}
	for rows.Next() {
		st := &AtRiskStudent{}
		var lastLesson *time.Time
		if err := rows.Scan(&st.UserID, &st.LastOrderCompletedAt, &lastLesson); err != nil {
			return nil, err
		}
		st.LastLessonCompletedAt = lastLesson
		out = append(out, st)
	}
	return out, rows.Err()
}

// --- contact ----------------------------------------------------------

func (s *pgStore) CreateContactSubmission(ctx context.Context, name, email, message string) (*ContactSubmission, error) {
	sub := &ContactSubmission{}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO contact_submissions (name, email, message) VALUES ($1, $2, $3)
		 RETURNING id, name, email, message, created_at`,
		name, email, message).Scan(&sub.ID, &sub.Name, &sub.Email, &sub.Message, &sub.CreatedAt)
	if err != nil {
		return nil, err
	}
	return sub, nil
}

// --- audit ------------------------------------------------------------

func (s *pgStore) InsertAuditLog(ctx context.Context, actorID uuid.UUID, action, targetType string, targetID *uuid.UUID, details map[string]any) error {
	var detailsJSON []byte
	if details != nil {
		b, err := json.Marshal(details)
		if err != nil {
			return err
		}
		detailsJSON = b
	}
	_, err := s.pool.Exec(ctx,
		`INSERT INTO audit_log (actor_id, action, target_type, target_id, details)
		 VALUES ($1, $2, $3, $4, $5)`,
		actorID, action, nullIfEmpty(targetType), targetID, detailsJSON)
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func itoa(n int) string {
	// Small int-to-string without importing strconv in every call site.
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
