// Package main — PostgreSQL Store implementation for the learning service.
//
// pgStore is the pgx-backed implementation of Store, following the
// identity/catalogue services' pgStore pattern (same db interface,
// scan helpers, pgtype.UUID for nullable UUID columns).
//
// Idempotency is enforced by the database, not by read-then-write:
// CompleteSession / CompleteMilestone / UpsertScore use
// ON CONFLICT ... DO NOTHING / DO UPDATE on the UNIQUE constraints
// in migration 000001, so concurrent repeats cannot create duplicates.
package main

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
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

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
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

// nullableUUID converts an optional UUID pointer to a pgtype.UUID
// (NULL when the pointer is nil) for INSERT/UPDATE parameters.
func nullableUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{Valid: false}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

// uuidPtr converts a scanned pgtype.UUID back to a *uuid.UUID
// (nil when the column was NULL).
func uuidPtr(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	u := uuid.UUID(v.Bytes)
	return &u
}

// --- scan helpers ---

const enrolmentColumns = "id, user_id, programme_id, order_id, granted_by, created_at"

func scanEnrolment(row pgx.Row) (*Enrolment, error) {
	var e Enrolment
	var orderID, grantedBy pgtype.UUID
	err := row.Scan(&e.ID, &e.UserID, &e.ProgrammeID, &orderID, &grantedBy, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	e.OrderID = uuidPtr(orderID)
	e.GrantedBy = uuidPtr(grantedBy)
	return &e, nil
}

const sessionProgressColumns = "id, user_id, lesson_id, completed_at"

func scanSessionProgress(row pgx.Row) (*SessionProgress, error) {
	var p SessionProgress
	err := row.Scan(&p.ID, &p.UserID, &p.LessonID, &p.CompletedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

const milestoneProgressColumns = "id, user_id, milestone_key, done, updated_at"

func scanMilestoneProgress(row pgx.Row) (*MilestoneProgress, error) {
	var m MilestoneProgress
	err := row.Scan(&m.ID, &m.UserID, &m.Key, &m.Done, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

const courseScoreColumns = "id, user_id, course_id, exercises, quizzes, project, exam, weighted_total, passed, updated_at"

func scanCourseScore(row pgx.Row) (*CourseScore, error) {
	var s CourseScore
	err := row.Scan(&s.ID, &s.UserID, &s.CourseID,
		&s.Exercises, &s.Quizzes, &s.Project, &s.Exam,
		&s.WeightedTotal, &s.Passed, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	// CourseSlug is not a column; handlers fill it from the catalogue.
	return &s, nil
}

// --- enrolments ---

func (s *pgStore) CreateEnrolment(ctx context.Context, userID, programmeID uuid.UUID, orderID *uuid.UUID, grantedBy *uuid.UUID) (*Enrolment, error) {
	e, err := scanEnrolment(s.pool.QueryRow(ctx,
		`INSERT INTO enrolments (user_id, programme_id, order_id, granted_by)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, programme_id) DO NOTHING
		 RETURNING `+enrolmentColumns,
		userID, programmeID, nullableUUID(orderID), nullableUUID(grantedBy)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// The ON CONFLICT DO NOTHING swallowed the insert: the
			// user is already enrolled.
			return nil, ErrConflict
		}
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return e, nil
}

func (s *pgStore) GetEnrolment(ctx context.Context, userID, programmeID uuid.UUID) (*Enrolment, error) {
	e, err := scanEnrolment(s.pool.QueryRow(ctx,
		`SELECT `+enrolmentColumns+` FROM enrolments WHERE user_id = $1 AND programme_id = $2`,
		userID, programmeID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return e, nil
}

func (s *pgStore) ListEnrolmentsByUser(ctx context.Context, userID uuid.UUID) ([]*Enrolment, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+enrolmentColumns+` FROM enrolments WHERE user_id = $1 ORDER BY created_at ASC, id ASC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Enrolment, 0)
	for rows.Next() {
		e, err := scanEnrolment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// --- session progress ---

func (s *pgStore) CompleteSession(ctx context.Context, userID, lessonID uuid.UUID) (*SessionProgress, error) {
	var result *SessionProgress
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		p, err := scanSessionProgress(tx.QueryRow(ctx,
			`INSERT INTO session_progress (user_id, lesson_id) VALUES ($1, $2)
			 ON CONFLICT (user_id, lesson_id) DO NOTHING
			 RETURNING `+sessionProgressColumns,
			userID, lessonID))
		if err == nil {
			// Fresh completion: the lesson.completed event rides
			// in the same transaction as the progress row.
			result = p
			return insertOutbox(ctx, tx, "lesson", lessonID.String(), "lesson.completed", map[string]any{
				"user_id":   userID.String(),
				"lesson_id": lessonID.String(),
			})
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// Repeat completion: return the existing row and write no
		// second event.
		p, err = scanSessionProgress(tx.QueryRow(ctx,
			`SELECT `+sessionProgressColumns+` FROM session_progress WHERE user_id = $1 AND lesson_id = $2`,
			userID, lessonID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		result = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *pgStore) ListSessionProgress(ctx context.Context, userID uuid.UUID) ([]*SessionProgress, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+sessionProgressColumns+` FROM session_progress WHERE user_id = $1 ORDER BY completed_at ASC, id ASC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*SessionProgress, 0)
	for rows.Next() {
		p, err := scanSessionProgress(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// --- milestone progress ---

func (s *pgStore) CompleteMilestone(ctx context.Context, userID uuid.UUID, key string) (*MilestoneProgress, error) {
	var result *MilestoneProgress
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		m, err := scanMilestoneProgress(tx.QueryRow(ctx,
			`INSERT INTO milestone_progress (user_id, milestone_key, done) VALUES ($1, $2, TRUE)
			 ON CONFLICT (user_id, milestone_key) DO NOTHING
			 RETURNING `+milestoneProgressColumns,
			userID, key))
		if err == nil {
			// Fresh completion: the milestone.completed event
			// rides in the same transaction as the progress row.
			// The aggregate is the user: a milestone has no UUID
			// of its own (it is keyed by user + milestone_key).
			result = m
			return insertOutbox(ctx, tx, "user", userID.String(), "milestone.completed", map[string]any{
				"user_id":       userID.String(),
				"milestone_key": key,
			})
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// Repeat completion: return the existing row and write no
		// second event. (Rows are only ever created with done=TRUE,
		// so DO NOTHING — not DO UPDATE — is safe here.)
		m, err = scanMilestoneProgress(tx.QueryRow(ctx,
			`SELECT `+milestoneProgressColumns+` FROM milestone_progress WHERE user_id = $1 AND milestone_key = $2`,
			userID, key))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		result = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *pgStore) ListMilestones(ctx context.Context, userID uuid.UUID) ([]*MilestoneProgress, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+milestoneProgressColumns+` FROM milestone_progress WHERE user_id = $1 ORDER BY milestone_key ASC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*MilestoneProgress, 0)
	for rows.Next() {
		m, err := scanMilestoneProgress(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// --- scores ---

func (s *pgStore) UpsertScore(ctx context.Context, userID, courseID uuid.UUID, c ScoreComponents) (*CourseScore, error) {
	weightedTotal, passed := ComputeScore(c)
	var result *CourseScore
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		// The previous row decides whether this write is a pass
		// transition: course.passed fires once, when the stored
		// result becomes passed — not on every re-grade of an
		// already-passing score.
		var wasPassed bool
		var hadRow bool
		err := tx.QueryRow(ctx,
			`SELECT passed FROM course_scores WHERE user_id = $1 AND course_id = $2`,
			userID, courseID).Scan(&wasPassed)
		if err == nil {
			hadRow = true
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		score, err := scanCourseScore(tx.QueryRow(ctx,
			`INSERT INTO course_scores (user_id, course_id, exercises, quizzes, project, exam, weighted_total, passed)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 ON CONFLICT (user_id, course_id) DO UPDATE SET
			   exercises = EXCLUDED.exercises, quizzes = EXCLUDED.quizzes,
			   project = EXCLUDED.project, exam = EXCLUDED.exam,
			   weighted_total = EXCLUDED.weighted_total, passed = EXCLUDED.passed,
			   updated_at = now()
			 RETURNING `+courseScoreColumns,
			userID, courseID, c.Exercises, c.Quizzes, c.Project, c.Exam, weightedTotal, passed))
		if err != nil {
			return err
		}
		result = score
		if passed && !(hadRow && wasPassed) {
			return insertOutbox(ctx, tx, "course", courseID.String(), "course.passed", map[string]any{
				"user_id":        userID.String(),
				"course_id":      courseID.String(),
				"weighted_total": weightedTotal,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *pgStore) GetScore(ctx context.Context, userID, courseID uuid.UUID) (*CourseScore, error) {
	score, err := scanCourseScore(s.pool.QueryRow(ctx,
		`SELECT `+courseScoreColumns+` FROM course_scores WHERE user_id = $1 AND course_id = $2`,
		userID, courseID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return score, nil
}

func (s *pgStore) ListScores(ctx context.Context, userID uuid.UUID) ([]*CourseScore, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+courseScoreColumns+` FROM course_scores WHERE user_id = $1 ORDER BY updated_at DESC, id ASC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*CourseScore, 0)
	for rows.Next() {
		score, err := scanCourseScore(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, score)
	}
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
