// Package main — PostgreSQL Store implementation for the content service.
//
// pgStore is the pgx-backed implementation of Store, following the
// identity service's pgStore pattern (same db interface, withTx,
// isUniqueViolation, scan helpers).
//
// Money: none in this service. JSONB columns (blocks, payload) are
// marshalled/unmarshalled per row; decoded slices are never nil.
//
// Events: blog.published and waitlist.signed_up are written to the
// outbox table in the SAME transaction as the state change (plan §5),
// via insertOutbox — the identity service's pattern. The platform
// service's relay (Worker C) reads the outbox; until then, no
// consumer subscribes to content events.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// NewPool opens a pgx connection pool for databaseURL and verifies the
// database is reachable.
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
	log  *slog.Logger
}

// NewPGStore returns a Store backed by pool.
func NewPGStore(pool *pgxpool.Pool, log *slog.Logger) Store {
	if log == nil {
		log = slog.Default()
	}
	return &pgStore{pool: pool, log: log}
}

// db is the subset of pgxpool.Pool / pgx.Tx used by the helpers below, so
// the same code runs against the pool or inside a transaction.
type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// insertOutbox writes one outbox row. event_id is a fresh UUIDv4;
// payload is marshalled to JSONB.
//
// insertOutboxWithEventID is the same write with a caller-chosen
// event_id. It is for events Meta must dedupe against a browser
// event: the event_id MUST be the deterministic
// tracking.EventID(domainType, aggregateID) (UUIDv5), so the server
// event and the browser event for the same conversion carry the
// SAME event_id. Use plain insertOutbox (random ID) for every other
// event.
func insertOutbox(ctx context.Context, q db, aggregate, aggregateID, typ string, payload map[string]any) error {
	return insertOutboxWithEventID(ctx, q, uuid.NewString(), aggregate, aggregateID, typ, payload)
}

func insertOutboxWithEventID(ctx context.Context, q db, eventID, aggregate, aggregateID, typ string, payload map[string]any) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx,
		`INSERT INTO outbox (event_id, aggregate, aggregate_id, type, payload)
		 VALUES ($1, $2, $3, $4, $5)`,
		eventID, aggregate, aggregateID, typ, payloadJSON)
	return err
}

// withTx runs fn inside a transaction, rolling back on error.
func (s *pgStore) withTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// --- Scanners ---

const blogPostColumns = "id, slug, title, excerpt, body, category, author, status, published_at, read_minutes, seo_title, seo_description, cover_image, created_at, updated_at"

func scanBlogPost(row pgx.Row) (*BlogPost, error) {
	var p BlogPost
	err := row.Scan(
		&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.Body, &p.Category,
		&p.Author, &p.Status, &p.PublishedAt, &p.ReadMinutes,
		&p.SEOTitle, &p.SEODescription, &p.CoverImage,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

const announcementColumns = "id, programme_id, title, body, published, published_at, ordering, created_at, updated_at"

func scanAnnouncement(row pgx.Row) (*Announcement, error) {
	var a Announcement
	err := row.Scan(
		&a.ID, &a.ProgrammeID, &a.Title, &a.Body, &a.Published,
		&a.PublishedAt, &a.Ordering, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

const waitlistColumns = "id, email, programme, created_at"

func scanWaitlistSignup(row pgx.Row) (*WaitlistSignup, error) {
	var s WaitlistSignup
	if err := row.Scan(&s.ID, &s.Email, &s.Programme, &s.CreatedAt); err != nil {
		return nil, err
	}
	return &s, nil
}

func scanSitePage(row pgx.Row) (*SitePage, error) {
	var p SitePage
	var blocksJSON []byte
	if err := row.Scan(&p.ID, &p.Slug, &p.Title, &blocksJSON, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	p.Blocks = []SitePageBlock{}
	if len(blocksJSON) > 0 {
		if err := json.Unmarshal(blocksJSON, &p.Blocks); err != nil {
			return nil, err
		}
	}
	return &p, nil
}

func scanOutboxEvent(row pgx.Row) (*OutboxEvent, error) {
	var e OutboxEvent
	var payloadJSON []byte
	if err := row.Scan(&e.ID, &e.EventID, &e.Aggregate, &e.AggregateID, &e.Type, &payloadJSON, &e.CreatedAt, &e.PublishedAt); err != nil {
		return nil, err
	}
	var payload any
	if len(payloadJSON) > 0 {
		if err := json.Unmarshal(payloadJSON, &payload); err != nil {
			return nil, err
		}
	}
	e.Payload = payload
	return &e, nil
}

// --- Blog posts ---

func (s *pgStore) ListPublishedPosts(ctx context.Context, cursor string, limit int) ([]*BlogPost, string, error) {
	limit = clampLimit(limit)
	var args []any
	where := `WHERE status = 'published'`
	if cursor != "" {
		if ts, id, err := DecodeCursor(cursor); err == nil {
			where += ` AND (published_at, id) < ($1, $2)`
			args = append(args, ts, id)
		}
	}
	args = append(args, limit+1)
	rows, err := s.pool.Query(ctx,
		`SELECT `+blogPostColumns+` FROM blog_posts `+where+`
		 ORDER BY published_at DESC, id DESC LIMIT `+placeholder(len(args)),
		args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	posts := []*BlogPost{}
	for rows.Next() {
		p, err := scanBlogPost(rows)
		if err != nil {
			return nil, "", err
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(posts) <= limit {
		return posts, "", nil
	}
	posts = posts[:limit]
	// The next cursor is built from the last row of this page.
	last := posts[len(posts)-1]
	return posts, EncodeCursor(derefTime(last.PublishedAt), last.ID), nil
}

func (s *pgStore) GetPublishedPostBySlug(ctx context.Context, slug string) (*BlogPost, error) {
	p, err := scanBlogPost(s.pool.QueryRow(ctx,
		`SELECT `+blogPostColumns+` FROM blog_posts WHERE slug = $1 AND status = 'published'`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (s *pgStore) GetPostBySlug(ctx context.Context, slug string) (*BlogPost, error) {
	p, err := scanBlogPost(s.pool.QueryRow(ctx,
		`SELECT `+blogPostColumns+` FROM blog_posts WHERE slug = $1`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (s *pgStore) CreatePost(ctx context.Context, in BlogPostInput) (*BlogPost, error) {
	author := "Ruqqy"
	if in.Author != nil && *in.Author != "" {
		author = *in.Author
	}
	readMinutes := 5
	if in.ReadMinutes != nil {
		readMinutes = *in.ReadMinutes
	}
	p, err := scanBlogPost(s.pool.QueryRow(ctx,
		`INSERT INTO blog_posts (slug, title, excerpt, body, category, author, status, read_minutes, seo_title, seo_description, cover_image)
		 VALUES ($1, $2, $3, $4, $5, $6, 'draft', $7, $8, $9, $10)
		 RETURNING `+blogPostColumns,
		in.Slug, in.Title, in.Excerpt, in.Body, in.Category, author, readMinutes,
		in.SEOTitle, in.SEODescription, in.CoverImage))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return p, nil
}

func (s *pgStore) UpdatePost(ctx context.Context, slug string, in BlogPostInput) (*BlogPost, error) {
	var updated *BlogPost
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := scanBlogPost(tx.QueryRow(ctx,
			`SELECT `+blogPostColumns+` FROM blog_posts WHERE slug = $1 FOR UPDATE`, slug))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		// Merge: plain string fields — empty means unchanged; pointer
		// fields — nil means unchanged.
		next := *current
		if in.Title != "" {
			next.Title = in.Title
		}
		if in.Excerpt != "" {
			next.Excerpt = in.Excerpt
		}
		if in.Body != "" {
			next.Body = in.Body
		}
		if in.Category != "" {
			next.Category = in.Category
		}
		if in.Author != nil {
			next.Author = *in.Author
		}
		if in.ReadMinutes != nil {
			next.ReadMinutes = *in.ReadMinutes
		}
		if in.SEOTitle != nil {
			next.SEOTitle = in.SEOTitle
		}
		if in.SEODescription != nil {
			next.SEODescription = in.SEODescription
		}
		if in.CoverImage != nil {
			next.CoverImage = in.CoverImage
		}
		// Status transition (store.go): only a draft -> published
		// transition sets published_at and emits blog.published.
		emitPublished := false
		if in.Status != nil {
			switch *in.Status {
			case "published":
				if next.Status == "draft" {
					next.Status = "published"
					now := time.Now().UTC()
					next.PublishedAt = &now
					emitPublished = true
				}
			case "draft":
				if next.Status == "published" {
					next.Status = "draft"
					next.PublishedAt = nil
				}
			}
		}
		updated, err = scanBlogPost(tx.QueryRow(ctx,
			`UPDATE blog_posts SET title = $2, excerpt = $3, body = $4, category = $5,
			 author = $6, status = $7, published_at = $8, read_minutes = $9,
			 seo_title = $10, seo_description = $11, cover_image = $12
			 WHERE slug = $1 RETURNING `+blogPostColumns,
			slug, next.Title, next.Excerpt, next.Body, next.Category, next.Author,
			next.Status, next.PublishedAt, next.ReadMinutes,
			next.SEOTitle, next.SEODescription, next.CoverImage))
		if err != nil {
			return err
		}
		if emitPublished {
			return insertOutbox(ctx, tx, "blog_post", updated.ID, "blog.published", map[string]any{
				"blog_post_id": updated.ID,
				"slug":         updated.Slug,
				"title":        updated.Title,
				"published_at": updated.PublishedAt,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// --- Announcements ---

func (s *pgStore) ListBoard(ctx context.Context, programmeID *string, cursor string, limit int) ([]*Announcement, string, error) {
	limit = clampLimit(limit)
	var args []any
	where := `WHERE published`
	if programmeID == nil {
		where += ` AND programme_id IS NULL`
	} else {
		where += ` AND programme_id = $1`
		args = append(args, *programmeID)
	}
	if cursor != "" {
		if ts, id, err := DecodeCursor(cursor); err == nil {
			where += ` AND (published_at, id) < (` + placeholder(len(args)+1) + `, ` + placeholder(len(args)+2) + `)`
			args = append(args, ts, id)
		}
	}
	args = append(args, limit+1)
	rows, err := s.pool.Query(ctx,
		`SELECT `+announcementColumns+` FROM announcements `+where+`
		 ORDER BY published_at DESC, id DESC LIMIT `+placeholder(len(args)),
		args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []*Announcement{}
	for rows.Next() {
		a, err := scanAnnouncement(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(out) <= limit {
		return out, "", nil
	}
	out = out[:limit]
	last := out[len(out)-1]
	return out, EncodeCursor(derefTime(last.PublishedAt), last.ID), nil
}

func (s *pgStore) GetAnnouncementByID(ctx context.Context, id string) (*Announcement, error) {
	a, err := scanAnnouncement(s.pool.QueryRow(ctx,
		`SELECT `+announcementColumns+` FROM announcements WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return a, nil
}

func (s *pgStore) CreateAnnouncement(ctx context.Context, programmeID *string, in AnnouncementInput) (*Announcement, error) {
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	ordering := 0
	if in.Ordering != nil {
		ordering = *in.Ordering
	}
	var publishedAt *time.Time
	if published {
		now := time.Now().UTC()
		publishedAt = &now
	}
	a, err := scanAnnouncement(s.pool.QueryRow(ctx,
		`INSERT INTO announcements (programme_id, title, body, published, published_at, ordering)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING `+announcementColumns,
		programmeID, in.Title, in.Body, published, publishedAt, ordering))
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (s *pgStore) UpdateAnnouncement(ctx context.Context, id string, in AnnouncementInput) (*Announcement, error) {
	var updated *Announcement
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		current, err := scanAnnouncement(tx.QueryRow(ctx,
			`SELECT `+announcementColumns+` FROM announcements WHERE id = $1 FOR UPDATE`, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		next := *current
		if in.Title != "" {
			next.Title = in.Title
		}
		if in.Body != "" {
			next.Body = in.Body
		}
		if in.Ordering != nil {
			next.Ordering = *in.Ordering
		}
		if in.Published != nil {
			if *in.Published && !next.Published {
				now := time.Now().UTC()
				next.PublishedAt = &now
			}
			if !*in.Published && next.Published {
				next.PublishedAt = nil
			}
			next.Published = *in.Published
		}
		updated, err = scanAnnouncement(tx.QueryRow(ctx,
			`UPDATE announcements SET title = $2, body = $3, published = $4, published_at = $5, ordering = $6
			 WHERE id = $1 RETURNING `+announcementColumns,
			id, next.Title, next.Body, next.Published, next.PublishedAt, next.Ordering))
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *pgStore) DeleteAnnouncement(ctx context.Context, id string) (*Announcement, error) {
	a, err := scanAnnouncement(s.pool.QueryRow(ctx,
		`UPDATE announcements SET published = FALSE, published_at = NULL
		 WHERE id = $1 RETURNING `+announcementColumns, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return a, nil
}

// --- Waitlist ---

func (s *pgStore) CreateWaitlistSignup(ctx context.Context, email, programme string, trackCtx tracking.Context) (*WaitlistSignup, bool, error) {
	var signup *WaitlistSignup
	created := false
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		var row WaitlistSignup
		err := tx.QueryRow(ctx,
			`INSERT INTO waitlist_signups (email, programme) VALUES ($1, $2)
			 ON CONFLICT (email, programme) DO NOTHING
			 RETURNING `+waitlistColumns, email, programme).Scan(
			&row.ID, &row.Email, &row.Programme, &row.CreatedAt)
		if err == nil {
			created = true
			signup = &row
			// waitlist.signed_up, in the same transaction as the
			// signup. The event_id is the DETERMINISTIC
			// tracking.EventID for this signup (UUIDv5) — the same
			// event_id the browser fires for the same signup, so
			// Meta deduplicates the pair. The payload carries the
			// email (em) and the browser tracking context when the
			// BFF forwarded it.
			payload := map[string]any{
				"waitlist_signup_id": signup.ID,
				"email":              signup.Email,
				"programme":          signup.Programme,
			}
			if !trackCtx.IsZero() {
				payload["tracking"] = trackCtx
			}
			signup.EventID = tracking.EventID("waitlist.signed_up", signup.ID)
			return insertOutboxWithEventID(ctx, tx, signup.EventID, "waitlist_signup", signup.ID, "waitlist.signed_up", payload)
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// Duplicate: return the existing row, no event.
		existing, err := scanWaitlistSignup(tx.QueryRow(ctx,
			`SELECT `+waitlistColumns+` FROM waitlist_signups WHERE email = $1 AND programme = $2`,
			email, programme))
		if err != nil {
			return err
		}
		signup = existing
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return signup, created, nil
}

func (s *pgStore) ListWaitlistSignups(ctx context.Context, cursor string, limit int) ([]*WaitlistSignup, string, error) {
	limit = clampLimit(limit)
	var args []any
	where := ``
	if cursor != "" {
		if ts, id, err := DecodeCursor(cursor); err == nil {
			where = `WHERE (created_at, id) < ($1, $2)`
			args = append(args, ts, id)
		}
	}
	args = append(args, limit+1)
	rows, err := s.pool.Query(ctx,
		`SELECT `+waitlistColumns+` FROM waitlist_signups `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT `+placeholder(len(args)),
		args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []*WaitlistSignup{}
	for rows.Next() {
		signup, err := scanWaitlistSignup(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, signup)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(out) <= limit {
		return out, "", nil
	}
	out = out[:limit]
	last := out[len(out)-1]
	return out, EncodeCursor(last.CreatedAt, last.ID), nil
}

// --- Marketing pages ---

func (s *pgStore) GetSitePage(ctx context.Context, slug string) (*SitePage, error) {
	p, err := scanSitePage(s.pool.QueryRow(ctx,
		`SELECT id, slug, title, blocks, created_at, updated_at FROM site_pages WHERE slug = $1`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (s *pgStore) UpsertSitePage(ctx context.Context, slug string, in SitePageInput) (*SitePage, error) {
	var page *SitePage
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		existing, err := scanSitePage(tx.QueryRow(ctx,
			`SELECT id, slug, title, blocks, created_at, updated_at FROM site_pages WHERE slug = $1 FOR UPDATE`, slug))
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			title := ""
			if in.Title != nil {
				title = *in.Title
			}
			blocks := []SitePageBlock{}
			if in.Blocks != nil {
				blocks = *in.Blocks
			}
			blocksJSON, err := json.Marshal(blocks)
			if err != nil {
				return err
			}
			page, err = scanSitePage(tx.QueryRow(ctx,
				`INSERT INTO site_pages (slug, title, blocks) VALUES ($1, $2, $3::jsonb)
				 RETURNING id, slug, title, blocks, created_at, updated_at`,
				slug, title, string(blocksJSON)))
			return err
		}
		next := *existing
		if in.Title != nil {
			next.Title = *in.Title
		}
		if in.Blocks != nil {
			next.Blocks = *in.Blocks
		}
		blocksJSON, err := json.Marshal(next.Blocks)
		if err != nil {
			return err
		}
		page, err = scanSitePage(tx.QueryRow(ctx,
			`UPDATE site_pages SET title = $2, blocks = $3::jsonb WHERE slug = $1
			 RETURNING id, slug, title, blocks, created_at, updated_at`,
			slug, next.Title, string(blocksJSON)))
		return err
	})
	if err != nil {
		return nil, err
	}
	return page, nil
}

// --- Outbox / health ---

func (s *pgStore) ListOutbox(ctx context.Context, limit int) ([]*OutboxEvent, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id, event_id, aggregate, aggregate_id, type, payload, created_at, published_at
		 FROM outbox ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*OutboxEvent{}
	for rows.Next() {
		e, err := scanOutboxEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *pgStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// placeholder renders a $N parameter placeholder for N.
func placeholder(n int) string {
	return fmt.Sprintf("$%d", n)
}

// derefTime returns t or the zero time when t is nil (ordering
// timestamps are never nil on published rows, but a defensive
// dereference keeps cursor building total).
func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
