// Package main — PostgreSQL Store implementation for the catalogue service.
//
// pgStore is the pgx-backed implementation of Store, following the
// identity service's pgStore pattern (same db interface, withTx,
// isUniqueViolation, scan helpers).
//
// Money: price is NUMERIC(10,2). SELECTs read price::text and parse
// it with strconv.ParseFloat; writes pass a 2-decimal string so the
// stored value is exact. JSONB columns (videos, outcomes) are
// marshalled/unmarshalled per row; decoded slices are never nil.
//
// Events: the catalogue schema has an outbox table (migration
// 000002). programme.updated / lesson.published are written to it by
// the mutating methods, in the same transaction as the change (plan
// §5); the shared relay (shared/relay, one goroutine in the service
// process) delivers them to the platform service's POST /events.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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
}

// NewPGStore returns a Store backed by pool.
func NewPGStore(pool *pgxpool.Pool) Store {
	return &pgStore{pool: pool}
}

// db is the subset of pgxpool.Pool / pgx.Tx used by the helpers below, so
// the same code runs against the pool or inside a transaction.
type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// insertOutbox writes one outbox row. event_id is a fresh UUIDv4;
// payload is marshalled to JSONB. Callers pass the transaction so
// the event and its state change commit (or roll back) together
// (plan §5). Same helper shape as the identity service.
func insertOutbox(ctx context.Context, q db, aggregate, aggregateID, typ string, payload map[string]any) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx,
		`INSERT INTO outbox (event_id, aggregate, aggregate_id, type, payload)
		 VALUES ($1, $2, $3, $4, $5)`,
		uuid.NewString(), aggregate, aggregateID, typ, payloadJSON)
	return err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23503"
	}
	return false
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

// --- shared scan helpers ---

// priceStringToFloat parses a price read as price::text.
func priceStringToFloat(v string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(v), 64)
}

// priceToDB formats a price for a NUMERIC(10,2) parameter (exact,
// 2-decimal string — never a binary float literal).
func priceToDB(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func decodeVideos(raw []byte) ([]Video, error) {
	videos := []Video{}
	if len(raw) == 0 {
		return videos, nil
	}
	if err := json.Unmarshal(raw, &videos); err != nil {
		return nil, err
	}
	if videos == nil {
		videos = []Video{}
	}
	return videos, nil
}

func decodeOutcomes(raw []byte) ([]string, error) {
	outcomes := []string{}
	if len(raw) == 0 {
		return outcomes, nil
	}
	if err := json.Unmarshal(raw, &outcomes); err != nil {
		return nil, err
	}
	if outcomes == nil {
		outcomes = []string{}
	}
	return outcomes, nil
}

// escapeLike escapes \, % and _ so a user search string is matched
// literally under ILIKE ... ESCAPE '\'.
func escapeLike(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(q)
}

// --- programmes ---

// programme count subqueries, in scan order after ordering. The
// published variants count published rows only (public reads); the
// "all" variants count every row (admin reads).
const (
	moduleCountPublished  = `(SELECT COUNT(*) FROM courses WHERE programme_id = programmes.id AND published)`
	moduleCountAll        = `(SELECT COUNT(*) FROM courses WHERE programme_id = programmes.id)`
	sessionCountPublished = `(SELECT COUNT(*) FROM lessons
		JOIN courses ON courses.id = lessons.course_id
		WHERE courses.programme_id = programmes.id AND lessons.published AND courses.published)`
	sessionCountAll = `(SELECT COUNT(*) FROM lessons
		JOIN courses ON courses.id = lessons.course_id
		WHERE courses.programme_id = programmes.id)`
)

// programmeSelect returns the SELECT list for a programme row, with the
// count expressions for the given visibility.
func programmeSelect(publishedOnly bool) string {
	mc, sc := moduleCountAll, sessionCountAll
	if publishedOnly {
		mc, sc = moduleCountPublished, sessionCountPublished
	}
	return `id, slug, title, description, price::text, published, ordering, ` + mc + `, ` + sc + `, created_at, updated_at`
}

func scanProgramme(row pgx.Row) (*Programme, error) {
	var p Programme
	var price string
	err := row.Scan(
		&p.ID, &p.Slug, &p.Title, &p.Description, &price, &p.Published,
		&p.Ordering, &p.ModuleCount, &p.SessionCount, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.Price, err = priceStringToFloat(price)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// programmeDetail loads a programme + its modules + capstone summary.
// publishedOnly=false is the admin view.
func (s *pgStore) programmeDetail(ctx context.Context, slug string, publishedOnly bool) (*ProgrammeDetail, error) {
	prog, err := scanProgramme(s.pool.QueryRow(ctx,
		`SELECT `+programmeSelect(publishedOnly)+` FROM programmes WHERE slug = $1`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if publishedOnly && !prog.Published {
		return nil, ErrNotFound
	}

	courses, _, err := s.listCoursesByProgramme(ctx, prog.ID, "", 100, publishedOnly)
	if err != nil {
		return nil, err
	}
	if courses == nil {
		courses = []*Course{}
	}
	detail := &ProgrammeDetail{Programme: *prog, Modules: make([]Course, 0, len(courses))}
	for _, c := range courses {
		detail.Modules = append(detail.Modules, *c)
	}
	if len(courses) > 0 {
		last := courses[len(courses)-1]
		detail.Capstone = &CapstoneSummary{
			CourseID:    last.ID,
			Code:        last.Code,
			Slug:        last.Slug,
			Title:       last.Title,
			Description: last.Description,
			LessonCount: last.LessonCount,
		}
	}
	return detail, nil
}

func (s *pgStore) ListProgrammes(ctx context.Context, cursor string, limit int) ([]*Programme, string, error) {
	limit = clampLimit(limit)
	var rows pgx.Rows
	var err error
	if ordering, id, cerr := DecodeCursor(cursor); cerr == nil {
		rows, err = s.pool.Query(ctx,
			`SELECT `+programmeSelect(true)+` FROM programmes
			 WHERE published AND (ordering, id) > ($1, $2)
			 ORDER BY ordering ASC, id ASC
			 LIMIT $3`,
			ordering, id, limit+1)
	} else {
		rows, err = s.pool.Query(ctx,
			`SELECT `+programmeSelect(true)+` FROM programmes
			 WHERE published
			 ORDER BY ordering ASC, id ASC
			 LIMIT $1`,
			limit+1)
	}
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	programmes := make([]*Programme, 0, limit+1)
	for rows.Next() {
		p, err := scanProgramme(rows)
		if err != nil {
			return nil, "", err
		}
		programmes = append(programmes, p)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	var next string
	if len(programmes) > limit {
		programmes = programmes[:limit]
		last := programmes[len(programmes)-1]
		next = EncodeCursor(last.Ordering, last.ID)
	}
	return programmes, next, nil
}

func (s *pgStore) GetProgrammeBySlug(ctx context.Context, slug string) (*ProgrammeDetail, error) {
	return s.programmeDetail(ctx, slug, true)
}

func (s *pgStore) GetProgrammeBySlugAdmin(ctx context.Context, slug string) (*ProgrammeDetail, error) {
	return s.programmeDetail(ctx, slug, false)
}

func (s *pgStore) GetProgrammeByID(ctx context.Context, id string) (*Programme, error) {
	p, err := scanProgramme(s.pool.QueryRow(ctx,
		`SELECT `+programmeSelect(false)+` FROM programmes WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (s *pgStore) CreateProgramme(ctx context.Context, in ProgrammeInput) (*Programme, error) {
	if in.Slug == "" || in.Title == "" {
		return nil, fmt.Errorf("catalogue: programme slug and title are required")
	}
	description := ""
	if in.Description != nil {
		description = *in.Description
	}
	price := 0.0
	if in.Price != nil {
		price = *in.Price
	}
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	ordering := 0
	if in.Ordering != nil {
		ordering = *in.Ordering
	}
	p, err := scanProgramme(s.pool.QueryRow(ctx,
		`INSERT INTO programmes (slug, title, description, price, published, ordering)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING `+programmeSelect(false),
		in.Slug, in.Title, description, priceToDB(price), published, ordering))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return p, nil
}

func (s *pgStore) UpdateProgramme(ctx context.Context, id string, in ProgrammeInput) (*Programme, error) {
	if in.Slug == "" || in.Title == "" {
		return nil, fmt.Errorf("catalogue: programme slug and title are required")
	}
	setClauses := []string{"slug = $1", "title = $2"}
	args := []any{in.Slug, in.Title}
	if in.Description != nil {
		args = append(args, *in.Description)
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", len(args)))
	}
	if in.Price != nil {
		args = append(args, priceToDB(*in.Price))
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", len(args)))
	}
	if in.Published != nil {
		args = append(args, *in.Published)
		setClauses = append(setClauses, fmt.Sprintf("published = $%d", len(args)))
	}
	if in.Ordering != nil {
		args = append(args, *in.Ordering)
		setClauses = append(setClauses, fmt.Sprintf("ordering = $%d", len(args)))
	}
	args = append(args, id)
	query := fmt.Sprintf(`UPDATE programmes SET %s WHERE id = $%d RETURNING %s`,
		strings.Join(setClauses, ", "), len(args), programmeSelect(false))
	var result *Programme
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		p, err := scanProgramme(tx.QueryRow(ctx, query, args...))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if isUniqueViolation(err) {
				return ErrConflict
			}
			return err
		}
		result = p
		return insertOutbox(ctx, tx, "programme", p.ID, "programme.updated", map[string]any{
			"programme_id": p.ID,
			"slug":         p.Slug,
			"title":        p.Title,
			"published":    p.Published,
		})
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// unpublishProgramme sets published=false and returns the row; shared
// by DeleteProgramme and SetProgrammePublished(false).
func (s *pgStore) setProgrammePublished(ctx context.Context, id string, published bool) (*Programme, error) {
	var result *Programme
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		p, err := scanProgramme(tx.QueryRow(ctx,
			`UPDATE programmes SET published = $1 WHERE id = $2 RETURNING `+programmeSelect(false),
			published, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		result = p
		return insertOutbox(ctx, tx, "programme", p.ID, "programme.updated", map[string]any{
			"programme_id": p.ID,
			"slug":         p.Slug,
			"title":        p.Title,
			"published":    p.Published,
		})
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *pgStore) DeleteProgramme(ctx context.Context, id string) (*Programme, error) {
	// Unpublish, never hard-delete (see store.go delete semantics).
	return s.setProgrammePublished(ctx, id, false)
}

func (s *pgStore) SetProgrammePublished(ctx context.Context, id string, published bool) (*Programme, error) {
	return s.setProgrammePublished(ctx, id, published)
}

// --- courses ---

func lessonCountExpr(publishedOnly bool) string {
	if publishedOnly {
		return `(SELECT COUNT(*) FROM lessons WHERE course_id = courses.id AND published)`
	}
	return `(SELECT COUNT(*) FROM lessons WHERE course_id = courses.id)`
}

// courseSelect returns the SELECT list for a course row, with the
// lesson-count expression for the given visibility.
func courseSelect(publishedOnly bool) string {
	return `id, programme_id, code, slug, title, description, topics, semester, block, slot, ordering, published, ` +
		lessonCountExpr(publishedOnly) + `, created_at, updated_at`
}

// courseSelectQualified is courseSelect with every column qualified
// with "courses." — required when the query joins another table that
// also has an id column (search).
func courseSelectQualified(publishedOnly bool) string {
	return `courses.id, courses.programme_id, courses.code, courses.slug, courses.title, courses.description, courses.topics, courses.semester, courses.block, courses.slot, courses.ordering, courses.published, ` +
		lessonCountExpr(publishedOnly) + `, courses.created_at, courses.updated_at`
}

// lessonColumnsQualified is lessonColumns with every column qualified
// with "lessons." — required for joined queries (search).
const lessonColumnsQualified = "lessons.id, lessons.course_id, lessons.number, lessons.title, lessons.body, lessons.videos, lessons.published, lessons.created_at"

func scanCourse(row pgx.Row) (*Course, error) {
	var c Course
	err := row.Scan(
		&c.ID, &c.ProgrammeID, &c.Code, &c.Slug, &c.Title, &c.Description,
		&c.Topics, &c.Semester, &c.Block, &c.Slot, &c.Ordering, &c.Published,
		&c.LessonCount, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	// ProgressSummary is always nil in Phase 2 (learning owns progress).
	return &c, nil
}

func (s *pgStore) listCoursesByProgramme(ctx context.Context, programmeID, cursor string, limit int, publishedOnly bool) ([]*Course, string, error) {
	limit = clampLimit(limit)
	filter := ""
	if publishedOnly {
		filter = " AND published"
	}
	var rows pgx.Rows
	var err error
	if ordering, id, cerr := DecodeCursor(cursor); cerr == nil {
		rows, err = s.pool.Query(ctx,
			`SELECT `+courseSelect(publishedOnly)+` FROM courses
			 WHERE programme_id = $1`+filter+` AND (ordering, id) > ($2, $3)
			 ORDER BY ordering ASC, id ASC
			 LIMIT $4`,
			programmeID, ordering, id, limit+1)
	} else {
		rows, err = s.pool.Query(ctx,
			`SELECT `+courseSelect(publishedOnly)+` FROM courses
			 WHERE programme_id = $1`+filter+`
			 ORDER BY ordering ASC, id ASC
			 LIMIT $2`,
			programmeID, limit+1)
	}
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	courses := make([]*Course, 0, limit+1)
	for rows.Next() {
		c, err := scanCourse(rows)
		if err != nil {
			return nil, "", err
		}
		courses = append(courses, c)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	var next string
	if len(courses) > limit {
		courses = courses[:limit]
		last := courses[len(courses)-1]
		next = EncodeCursor(last.Ordering, last.ID)
	}
	return courses, next, nil
}

func (s *pgStore) ListCoursesByProgramme(ctx context.Context, programmeID, cursor string, limit int, publishedOnly bool) ([]*Course, string, error) {
	return s.listCoursesByProgramme(ctx, programmeID, cursor, limit, publishedOnly)
}

func (s *pgStore) GetCourseBySlug(ctx context.Context, slug string) (*Course, error) {
	// A course is public only when its programme is published too —
	// otherwise an unpublished programme's modules would leak through
	// this getter while Search (which joins programmes.published)
	// hides them. Same join as the Search course query.
	c, err := scanCourse(s.pool.QueryRow(ctx,
		`SELECT `+courseSelectQualified(true)+` FROM courses
		 JOIN programmes ON programmes.id = courses.programme_id
		 WHERE courses.slug = $1 AND programmes.published`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !c.Published {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *pgStore) GetCourseBySlugAdmin(ctx context.Context, slug string) (*Course, error) {
	c, err := scanCourse(s.pool.QueryRow(ctx,
		`SELECT `+courseSelect(false)+` FROM courses WHERE slug = $1`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *pgStore) GetCourseByID(ctx context.Context, id string) (*Course, error) {
	c, err := scanCourse(s.pool.QueryRow(ctx,
		`SELECT `+courseSelect(false)+` FROM courses WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *pgStore) CreateCourse(ctx context.Context, in CourseInput) (*Course, error) {
	if in.ProgrammeID == "" || in.Code == "" || in.Slug == "" || in.Title == "" {
		return nil, fmt.Errorf("catalogue: course programme_id, code, slug and title are required")
	}
	description := ""
	if in.Description != nil {
		description = *in.Description
	}
	topics := ""
	if in.Topics != nil {
		topics = *in.Topics
	}
	semester, block, ordering := 1, 1, 0
	if in.Semester != nil {
		semester = *in.Semester
	}
	if in.Block != nil {
		block = *in.Block
	}
	if in.Ordering != nil {
		ordering = *in.Ordering
	}
	slot := "A"
	if in.Slot != nil {
		slot = *in.Slot
	}
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	c, err := scanCourse(s.pool.QueryRow(ctx,
		`INSERT INTO courses (programme_id, code, slug, title, description, topics, semester, block, slot, ordering, published)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING `+courseSelect(false),
		in.ProgrammeID, in.Code, in.Slug, in.Title, description, topics,
		semester, block, slot, ordering, published))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		if isForeignKeyViolation(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *pgStore) UpdateCourse(ctx context.Context, id string, in CourseInput) (*Course, error) {
	if in.ProgrammeID == "" || in.Code == "" || in.Slug == "" || in.Title == "" {
		return nil, fmt.Errorf("catalogue: course programme_id, code, slug and title are required")
	}
	setClauses := []string{
		"programme_id = $1", "code = $2", "slug = $3", "title = $4",
	}
	args := []any{in.ProgrammeID, in.Code, in.Slug, in.Title}
	if in.Description != nil {
		args = append(args, *in.Description)
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", len(args)))
	}
	if in.Topics != nil {
		args = append(args, *in.Topics)
		setClauses = append(setClauses, fmt.Sprintf("topics = $%d", len(args)))
	}
	if in.Semester != nil {
		args = append(args, *in.Semester)
		setClauses = append(setClauses, fmt.Sprintf("semester = $%d", len(args)))
	}
	if in.Block != nil {
		args = append(args, *in.Block)
		setClauses = append(setClauses, fmt.Sprintf("block = $%d", len(args)))
	}
	if in.Slot != nil {
		args = append(args, *in.Slot)
		setClauses = append(setClauses, fmt.Sprintf("slot = $%d", len(args)))
	}
	if in.Ordering != nil {
		args = append(args, *in.Ordering)
		setClauses = append(setClauses, fmt.Sprintf("ordering = $%d", len(args)))
	}
	if in.Published != nil {
		args = append(args, *in.Published)
		setClauses = append(setClauses, fmt.Sprintf("published = $%d", len(args)))
	}
	args = append(args, id)
	query := fmt.Sprintf(`UPDATE courses SET %s WHERE id = $%d RETURNING %s`,
		strings.Join(setClauses, ", "), len(args), courseSelect(false))
	c, err := scanCourse(s.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		if isForeignKeyViolation(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *pgStore) setCoursePublished(ctx context.Context, id string, published bool) (*Course, error) {
	c, err := scanCourse(s.pool.QueryRow(ctx,
		`UPDATE courses SET published = $1 WHERE id = $2 RETURNING `+courseSelect(false),
		published, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *pgStore) DeleteCourse(ctx context.Context, id string) (*Course, error) {
	// Unpublish, never hard-delete (see store.go delete semantics).
	return s.setCoursePublished(ctx, id, false)
}

func (s *pgStore) SetCoursePublished(ctx context.Context, id string, published bool) (*Course, error) {
	return s.setCoursePublished(ctx, id, published)
}

// --- lessons ---

const lessonColumns = "id, course_id, number, title, body, videos, published, created_at"

func scanLesson(row pgx.Row) (*Lesson, error) {
	var l Lesson
	var videos []byte
	err := row.Scan(
		&l.ID, &l.CourseID, &l.Number, &l.Title, &l.Body, &videos,
		&l.Published, &l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	l.Videos, err = decodeVideos(videos)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *pgStore) GetLesson(ctx context.Context, courseID string, number int) (*Lesson, error) {
	// No published filter: the handler enforces enrolment/preview
	// visibility (see Store).
	l, err := scanLesson(s.pool.QueryRow(ctx,
		`SELECT `+lessonColumns+` FROM lessons WHERE course_id = $1 AND number = $2`,
		courseID, number))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return l, nil
}

func (s *pgStore) CreateLesson(ctx context.Context, courseID string, in LessonInput) (*Lesson, error) {
	if in.Title == "" || in.Body == "" {
		return nil, fmt.Errorf("catalogue: lesson title and body are required")
	}
	videos := in.Videos
	if videos == nil {
		videos = []Video{}
	}
	videosJSON, err := json.Marshal(videos)
	if err != nil {
		return nil, err
	}
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	var result *Lesson
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		l, err := scanLesson(tx.QueryRow(ctx,
			`INSERT INTO lessons (course_id, number, title, body, videos, published)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+lessonColumns,
			courseID, in.Number, in.Title, in.Body, videosJSON, published))
		if err != nil {
			if isUniqueViolation(err) {
				return ErrConflict
			}
			if isForeignKeyViolation(err) {
				return ErrNotFound
			}
			return err
		}
		result = l
		if l.Published {
			return insertOutbox(ctx, tx, "lesson", l.ID, "lesson.published", map[string]any{
				"lesson_id": l.ID,
				"course_id": l.CourseID,
				"number":    l.Number,
				"title":     l.Title,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *pgStore) UpdateLesson(ctx context.Context, courseID string, number int, in LessonInput) (*Lesson, error) {
	if in.Title == "" || in.Body == "" {
		return nil, fmt.Errorf("catalogue: lesson title and body are required")
	}
	setClauses := []string{"number = $1", "title = $2", "body = $3"}
	args := []any{in.Number, in.Title, in.Body}
	if in.Videos != nil {
		videosJSON, err := json.Marshal(in.Videos)
		if err != nil {
			return nil, err
		}
		args = append(args, videosJSON)
		setClauses = append(setClauses, fmt.Sprintf("videos = $%d", len(args)))
	}
	if in.Published != nil {
		args = append(args, *in.Published)
		setClauses = append(setClauses, fmt.Sprintf("published = $%d", len(args)))
	}
	args = append(args, courseID, number)
	query := fmt.Sprintf(`UPDATE lessons SET %s WHERE course_id = $%d AND number = $%d RETURNING %s`,
		strings.Join(setClauses, ", "), len(args)-1, len(args), lessonColumns)
	var result *Lesson
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		l, err := scanLesson(tx.QueryRow(ctx, query, args...))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if isUniqueViolation(err) {
				return ErrConflict
			}
			return err
		}
		result = l
		if l.Published {
			return insertOutbox(ctx, tx, "lesson", l.ID, "lesson.published", map[string]any{
				"lesson_id": l.ID,
				"course_id": l.CourseID,
				"number":    l.Number,
				"title":     l.Title,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *pgStore) setLessonPublished(ctx context.Context, courseID string, number int, published bool) (*Lesson, error) {
	var result *Lesson
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		l, err := scanLesson(tx.QueryRow(ctx,
			`UPDATE lessons SET published = $1 WHERE course_id = $2 AND number = $3 RETURNING `+lessonColumns,
			published, courseID, number))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		result = l
		if l.Published {
			return insertOutbox(ctx, tx, "lesson", l.ID, "lesson.published", map[string]any{
				"lesson_id": l.ID,
				"course_id": l.CourseID,
				"number":    l.Number,
				"title":     l.Title,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *pgStore) DeleteLesson(ctx context.Context, courseID string, number int) (*Lesson, error) {
	// Unpublish, never hard-delete (see store.go delete semantics).
	return s.setLessonPublished(ctx, courseID, number, false)
}

func (s *pgStore) SetLessonPublished(ctx context.Context, courseID string, number int, published bool) (*Lesson, error) {
	return s.setLessonPublished(ctx, courseID, number, published)
}

// --- lesson lookups (learning service) ---

// lessonRefColumns is the SELECT list for a LessonRef: lesson fields
// plus the course/programme slugs, resolved by joining both tables.
const lessonRefColumns = "lessons.id, lessons.course_id, courses.slug, courses.programme_id, programmes.slug, lessons.number, lessons.title, lessons.published"

func scanLessonRef(row pgx.Row) (*LessonRef, error) {
	var ref LessonRef
	err := row.Scan(
		&ref.ID, &ref.CourseID, &ref.CourseSlug, &ref.ProgrammeID,
		&ref.ProgrammeSlug, &ref.Number, &ref.Title, &ref.Published,
	)
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

func (s *pgStore) GetLessonByID(ctx context.Context, id string) (*LessonRef, error) {
	// No published filter: the learning service enforces enrolment
	// itself, and needs the ref (including published) to do so.
	ref, err := scanLessonRef(s.pool.QueryRow(ctx,
		`SELECT `+lessonRefColumns+` FROM lessons
		 JOIN courses ON courses.id = lessons.course_id
		 JOIN programmes ON programmes.id = courses.programme_id
		 WHERE lessons.id = $1`,
		id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return ref, nil
}

func (s *pgStore) ListProgrammeLessons(ctx context.Context, programmeID string) ([]*LessonRef, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+lessonRefColumns+` FROM lessons
		 JOIN courses ON courses.id = lessons.course_id
		 JOIN programmes ON programmes.id = courses.programme_id
		 WHERE courses.programme_id = $1
		 ORDER BY courses.ordering ASC, lessons.number ASC`,
		programmeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	refs := make([]*LessonRef, 0)
	for rows.Next() {
		ref, err := scanLessonRef(rows)
		if err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return refs, nil
}

// --- documents ---

const courseDocumentColumns = "id, course_id, kind, title, body, ordering, published, created_at"

func scanCourseDocument(row pgx.Row) (*CourseDocument, error) {
	var d CourseDocument
	err := row.Scan(
		&d.ID, &d.CourseID, &d.Kind, &d.Title, &d.Body,
		&d.Ordering, &d.Published, &d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

const programmeDocumentColumns = "id, programme_id, slug, title, body, ordering, published, created_at"

func scanProgrammeDocument(row pgx.Row) (*ProgrammeDocument, error) {
	var d ProgrammeDocument
	err := row.Scan(
		&d.ID, &d.ProgrammeID, &d.Slug, &d.Title, &d.Body,
		&d.Ordering, &d.Published, &d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *pgStore) GetCourseDocument(ctx context.Context, courseID, kind string) (*CourseDocument, error) {
	d, err := scanCourseDocument(s.pool.QueryRow(ctx,
		`SELECT `+courseDocumentColumns+` FROM course_documents WHERE course_id = $1 AND kind = $2`,
		courseID, kind))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !d.Published {
		return nil, ErrNotFound
	}
	return d, nil
}

func (s *pgStore) GetCourseDocumentByID(ctx context.Context, id string) (*CourseDocument, error) {
	d, err := scanCourseDocument(s.pool.QueryRow(ctx,
		`SELECT `+courseDocumentColumns+` FROM course_documents WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

func (s *pgStore) CreateCourseDocument(ctx context.Context, courseID string, in DocumentInput) (*CourseDocument, error) {
	if in.Title == "" || in.Body == "" {
		return nil, fmt.Errorf("catalogue: document title and body are required")
	}
	kind := "overview"
	if in.Kind != nil {
		kind = *in.Kind
	}
	ordering := 0
	if in.Ordering != nil {
		ordering = *in.Ordering
	}
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	d, err := scanCourseDocument(s.pool.QueryRow(ctx,
		`INSERT INTO course_documents (course_id, kind, title, body, ordering, published)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING `+courseDocumentColumns,
		courseID, kind, in.Title, in.Body, ordering, published))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		if isForeignKeyViolation(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

func (s *pgStore) UpdateDocumentByID(ctx context.Context, id string, in DocumentInput) (*CourseDocument, error) {
	// Course documents only: programme documents have no update route
	// in Phase 2 (see Store). A programme-document id reads as
	// not-found here because it is not a course_documents row.
	if in.Title == "" || in.Body == "" {
		return nil, fmt.Errorf("catalogue: document title and body are required")
	}
	setClauses := []string{"title = $1", "body = $2"}
	args := []any{in.Title, in.Body}
	if in.Kind != nil {
		args = append(args, *in.Kind)
		setClauses = append(setClauses, fmt.Sprintf("kind = $%d", len(args)))
	}
	if in.Ordering != nil {
		args = append(args, *in.Ordering)
		setClauses = append(setClauses, fmt.Sprintf("ordering = $%d", len(args)))
	}
	if in.Published != nil {
		args = append(args, *in.Published)
		setClauses = append(setClauses, fmt.Sprintf("published = $%d", len(args)))
	}
	args = append(args, id)
	query := fmt.Sprintf(`UPDATE course_documents SET %s WHERE id = $%d RETURNING %s`,
		strings.Join(setClauses, ", "), len(args), courseDocumentColumns)
	d, err := scanCourseDocument(s.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return d, nil
}

func (s *pgStore) DeleteDocumentByID(ctx context.Context, id string) (*CourseDocument, error) {
	// Unpublish, never hard-delete (see store.go delete semantics).
	// Course documents only; programme documents have no delete route
	// in Phase 2.
	d, err := scanCourseDocument(s.pool.QueryRow(ctx,
		`UPDATE course_documents SET published = false WHERE id = $1 RETURNING `+courseDocumentColumns,
		id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

func (s *pgStore) GetProgrammeDocument(ctx context.Context, programmeID, slug string) (*ProgrammeDocument, error) {
	d, err := scanProgrammeDocument(s.pool.QueryRow(ctx,
		`SELECT `+programmeDocumentColumns+` FROM programme_documents WHERE programme_id = $1 AND slug = $2`,
		programmeID, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !d.Published {
		return nil, ErrNotFound
	}
	return d, nil
}

// --- pathways ---

const pathwayColumns = "id, slug, school, title, overview, outcomes, published, ordering, created_at, updated_at"

func scanPathway(row pgx.Row) (*Pathway, error) {
	var p Pathway
	var outcomes []byte
	err := row.Scan(
		&p.ID, &p.Slug, &p.School, &p.Title, &p.Overview, &outcomes,
		&p.Published, &p.Ordering, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.Outcomes, err = decodeOutcomes(outcomes)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *pgStore) ListPathways(ctx context.Context, cursor string, limit int) ([]*Pathway, string, error) {
	limit = clampLimit(limit)
	var rows pgx.Rows
	var err error
	if ordering, id, cerr := DecodeCursor(cursor); cerr == nil {
		rows, err = s.pool.Query(ctx,
			`SELECT `+pathwayColumns+` FROM pathways
			 WHERE published AND (ordering, id) > ($1, $2)
			 ORDER BY ordering ASC, id ASC
			 LIMIT $3`,
			ordering, id, limit+1)
	} else {
		rows, err = s.pool.Query(ctx,
			`SELECT `+pathwayColumns+` FROM pathways
			 WHERE published
			 ORDER BY ordering ASC, id ASC
			 LIMIT $1`,
			limit+1)
	}
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	pathways := make([]*Pathway, 0, limit+1)
	for rows.Next() {
		p, err := scanPathway(rows)
		if err != nil {
			return nil, "", err
		}
		pathways = append(pathways, p)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	var next string
	if len(pathways) > limit {
		pathways = pathways[:limit]
		last := pathways[len(pathways)-1]
		next = EncodeCursor(last.Ordering, last.ID)
	}
	return pathways, next, nil
}

func (s *pgStore) GetPathwayBySlug(ctx context.Context, slug string) (*Pathway, error) {
	p, err := scanPathway(s.pool.QueryRow(ctx,
		`SELECT `+pathwayColumns+` FROM pathways WHERE slug = $1`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !p.Published {
		return nil, ErrNotFound
	}
	return p, nil
}

// --- search ---

func (s *pgStore) Search(ctx context.Context, q string, limit int) (*SearchResults, error) {
	limit = clampLimit(limit)
	pattern := "%" + escapeLike(q) + "%"
	out := &SearchResults{
		Query:      q,
		Programmes: []Programme{},
		Courses:    []Course{},
		Lessons:    []Lesson{},
		Pathways:   []Pathway{},
		Articles:   []any{},
	}

	// Programmes (published only), ordered by ordering.
	rows, err := s.pool.Query(ctx,
		`SELECT `+programmeSelect(true)+` FROM programmes
		 WHERE published AND title ILIKE $1 ESCAPE '\'
		 ORDER BY ordering ASC, id ASC
		 LIMIT $2`,
		pattern, limit)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		p, err := scanProgramme(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out.Programmes = append(out.Programmes, *p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Courses (published course in a published programme).
	rows, err = s.pool.Query(ctx,
		`SELECT `+courseSelectQualified(true)+` FROM courses
		 JOIN programmes ON programmes.id = courses.programme_id
		 WHERE courses.published AND programmes.published AND courses.title ILIKE $1 ESCAPE '\'
		 ORDER BY courses.ordering ASC, courses.id ASC
		 LIMIT $2`,
		pattern, limit)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		c, err := scanCourse(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out.Courses = append(out.Courses, *c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Lessons (published lesson in a published course in a published
	// programme), ordered by course ordering then lesson number.
	rows, err = s.pool.Query(ctx,
		`SELECT `+lessonColumnsQualified+` FROM lessons
		 JOIN courses ON courses.id = lessons.course_id
		 JOIN programmes ON programmes.id = courses.programme_id
		 WHERE lessons.published AND courses.published AND programmes.published
		   AND lessons.title ILIKE $1 ESCAPE '\'
		 ORDER BY courses.ordering ASC, lessons.number ASC
		 LIMIT $2`,
		pattern, limit)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		l, err := scanLesson(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out.Lessons = append(out.Lessons, *l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Pathways (published only), ordered by ordering.
	rows, err = s.pool.Query(ctx,
		`SELECT `+pathwayColumns+` FROM pathways
		 WHERE published AND title ILIKE $1 ESCAPE '\'
		 ORDER BY ordering ASC, id ASC
		 LIMIT $2`,
		pattern, limit)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		p, err := scanPathway(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out.Pathways = append(out.Pathways, *p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// --- health ---

func (s *pgStore) Ping(ctx context.Context) error {
	var one int
	return s.pool.QueryRow(ctx, `SELECT 1`).Scan(&one)
}
