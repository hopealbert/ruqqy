// Integration tests for pgStore against a real local PostgreSQL.
// They need TEST_DATABASE_URL (a scratch database on localhost) and
// skip when it is unset. The setup drops and recreates the database
// and applies migrations, so each run starts clean.
// NEVER point TEST_DATABASE_URL at Neon or any shared database.
package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqiacademy/shared/migrate"
)

// setupTestDB drops and recreates the TEST_DATABASE_URL database,
// applies migrations and returns a Store. It refuses non-localhost
// URLs so a test run can never wipe a remote database.
func setupTestDB(t *testing.T) Store {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping Postgres integration tests")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	host := u.Hostname()
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		t.Fatalf("refusing non-localhost TEST_DATABASE_URL host %q", host)
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		t.Fatal("TEST_DATABASE_URL has no database name")
	}

	ctx := context.Background()
	admin := *u
	admin.Path = "/postgres"
	adminPool, err := pgxpool.New(ctx, admin.String())
	if err != nil {
		t.Fatalf("admin connect: %v", err)
	}
	defer adminPool.Close()
	if _, err := adminPool.Exec(ctx, `DROP DATABASE IF EXISTS "`+strings.ReplaceAll(dbName, `"`, `""`)+`"`); err != nil {
		t.Fatalf("drop database: %v", err)
	}
	if err := migrate.EnsureDatabase(ctx, admin.String(), dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	applied, err := migrate.Apply(ctx, pool, "migrations")
	if err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if len(applied) != 2 {
		t.Fatalf("applied versions = %v, want [1 2] on a fresh database", applied)
	}
	return NewPGStore(pool)
}

// countOutbox returns how many outbox rows of this type exist.
func countOutbox(t *testing.T, s Store, typ string) int {
	t.Helper()
	store := s.(*pgStore)
	var n int
	if err := store.pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM outbox WHERE type = $1`, typ).Scan(&n); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	return n
}

func TestEnrolmentCreateGetList(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID, progID := uuid.New(), uuid.New()

	// Unknown enrolment is ErrNotFound.
	if _, err := s.GetEnrolment(ctx, userID, progID); err == nil {
		t.Fatal("GetEnrolment on an unknown enrolment must error")
	} else if err != ErrNotFound {
		t.Fatalf("GetEnrolment error = %v, want ErrNotFound", err)
	}

	enr, err := s.CreateEnrolment(ctx, userID, progID, nil, nil)
	if err != nil {
		t.Fatalf("CreateEnrolment: %v", err)
	}
	if enr.UserID != userID || enr.ProgrammeID != progID || enr.OrderID != nil || enr.GrantedBy != nil {
		t.Fatalf("enrolment = %+v, want user/programme with nil order + grant", enr)
	}

	got, err := s.GetEnrolment(ctx, userID, progID)
	if err != nil {
		t.Fatalf("GetEnrolment: %v", err)
	}
	if got.ID != enr.ID {
		t.Fatalf("GetEnrolment id = %v, want %v", got.ID, enr.ID)
	}

	// A duplicate enrolment is a conflict, not a second row.
	if _, err := s.CreateEnrolment(ctx, userID, progID, nil, nil); err != ErrConflict {
		t.Fatalf("duplicate CreateEnrolment error = %v, want ErrConflict", err)
	}

	// A second programme enrols fine; list returns both, oldest first.
	prog2 := uuid.New()
	if _, err := s.CreateEnrolment(ctx, userID, prog2, nil, nil); err != nil {
		t.Fatalf("CreateEnrolment (second programme): %v", err)
	}
	// Another user enrolling in the same programme is independent.
	if _, err := s.CreateEnrolment(ctx, uuid.New(), progID, nil, nil); err != nil {
		t.Fatalf("CreateEnrolment (other user): %v", err)
	}
	list, err := s.ListEnrolmentsByUser(ctx, userID)
	if err != nil {
		t.Fatalf("ListEnrolmentsByUser: %v", err)
	}
	if len(list) != 2 || list[0].ProgrammeID != progID || list[1].ProgrammeID != prog2 {
		t.Fatalf("enrolments = %+v, want [prog, prog2] oldest first", list)
	}
}

func TestSessionProgressIdempotent(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID, lessonID := uuid.New(), uuid.New()

	first, err := s.CompleteSession(ctx, userID, lessonID)
	if err != nil {
		t.Fatalf("CompleteSession: %v", err)
	}
	second, err := s.CompleteSession(ctx, userID, lessonID)
	if err != nil {
		t.Fatalf("CompleteSession (repeat): %v", err)
	}
	if first.ID != second.ID || !first.CompletedAt.Equal(second.CompletedAt) {
		t.Fatalf("first = %+v, second = %+v, want the same row", first, second)
	}
	rows, err := s.ListSessionProgress(ctx, userID)
	if err != nil {
		t.Fatalf("ListSessionProgress: %v", err)
	}
	if len(rows) != 1 || rows[0].LessonID != lessonID {
		t.Fatalf("session rows = %+v, want exactly the one lesson", rows)
	}
	// Another lesson completes independently.
	if _, err := s.CompleteSession(ctx, userID, uuid.New()); err != nil {
		t.Fatalf("CompleteSession (second lesson): %v", err)
	}
	rows, err = s.ListSessionProgress(ctx, userID)
	if err != nil {
		t.Fatalf("ListSessionProgress: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("session rows = %d, want 2", len(rows))
	}
}

func TestMilestoneUpsert(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID := uuid.New()

	first, err := s.CompleteMilestone(ctx, userID, "m1-data")
	if err != nil {
		t.Fatalf("CompleteMilestone: %v", err)
	}
	if first.Key != "m1-data" || !first.Done {
		t.Fatalf("milestone = %+v, want key m1-data done true", first)
	}
	second, err := s.CompleteMilestone(ctx, userID, "m1-data")
	if err != nil {
		t.Fatalf("CompleteMilestone (repeat): %v", err)
	}
	if first.ID != second.ID || !second.Done {
		t.Fatalf("first = %+v, second = %+v, want the same done row", first, second)
	}
	if _, err := s.CompleteMilestone(ctx, userID, "m2-security"); err != nil {
		t.Fatalf("CompleteMilestone (m2): %v", err)
	}
	rows, err := s.ListMilestones(ctx, userID)
	if err != nil {
		t.Fatalf("ListMilestones: %v", err)
	}
	if len(rows) != 2 || rows[0].Key != "m1-data" || rows[1].Key != "m2-security" {
		t.Fatalf("milestones = %+v, want [m1-data m2-security] ordered by key", rows)
	}
}

func TestScoreUpsertWeightedMaths(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID, courseID := uuid.New(), uuid.New()

	// Unknown score is ErrNotFound.
	if _, err := s.GetScore(ctx, userID, courseID); err != ErrNotFound {
		t.Fatalf("GetScore error = %v, want ErrNotFound", err)
	}

	// The spec probe, through the DB path: 80/70/90/60 -> 76, pass.
	score, err := s.UpsertScore(ctx, userID, courseID, ScoreComponents{Exercises: 80, Quizzes: 70, Project: 90, Exam: 60})
	if err != nil {
		t.Fatalf("UpsertScore: %v", err)
	}
	if score.WeightedTotal != 76 || !score.Passed {
		t.Fatalf("score = %+v, want weighted_total 76 passed true", score)
	}
	if score.Exercises != 80 || score.Quizzes != 70 || score.Project != 90 || score.Exam != 60 {
		t.Fatalf("score components = %+v, want 80/70/90/60", score)
	}

	// A second upsert for the same user+course replaces the row
	// (unique constraint), recomputing the weighted total.
	again, err := s.UpsertScore(ctx, userID, courseID, ScoreComponents{Exercises: 50, Quizzes: 50, Project: 50, Exam: 50})
	if err != nil {
		t.Fatalf("UpsertScore (replace): %v", err)
	}
	if again.ID != score.ID {
		t.Fatalf("replaced score id = %v, want the same row %v", again.ID, score.ID)
	}
	if again.WeightedTotal != 50 || again.Passed {
		t.Fatalf("replaced score = %+v, want weighted_total 50 passed false", again)
	}
	got, err := s.GetScore(ctx, userID, courseID)
	if err != nil {
		t.Fatalf("GetScore: %v", err)
	}
	if got.WeightedTotal != 50 || got.Passed {
		t.Fatalf("GetScore = %+v, want the replaced values", got)
	}

	// Boundaries through the DB path: 69.9 fails, 70 passes.
	low, err := s.UpsertScore(ctx, userID, uuid.New(), ScoreComponents{69.9, 69.9, 69.9, 69.9})
	if err != nil {
		t.Fatalf("UpsertScore (69.9): %v", err)
	}
	if low.WeightedTotal != 69.9 || low.Passed {
		t.Fatalf("69.9 score = %+v, want 69.9 passed false", low)
	}
	ok, err := s.UpsertScore(ctx, userID, uuid.New(), ScoreComponents{70, 70, 70, 70})
	if err != nil {
		t.Fatalf("UpsertScore (70): %v", err)
	}
	if ok.WeightedTotal != 70 || !ok.Passed {
		t.Fatalf("70 score = %+v, want 70 passed true", ok)
	}

	rows, err := s.ListScores(ctx, userID)
	if err != nil {
		t.Fatalf("ListScores: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("score rows = %d, want 3", len(rows))
	}
}

func TestCompleteSessionWritesOneLessonCompletedOutboxRow(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID, lessonID := uuid.New(), uuid.New()

	if _, err := s.CompleteSession(ctx, userID, lessonID); err != nil {
		t.Fatalf("CompleteSession: %v", err)
	}
	if got := countOutbox(t, s, "lesson.completed"); got != 1 {
		t.Fatalf("lesson.completed outbox rows = %d, want exactly 1", got)
	}
	// Repeat completion returns the existing row and writes no
	// second event.
	if _, err := s.CompleteSession(ctx, userID, lessonID); err != nil {
		t.Fatalf("repeat CompleteSession: %v", err)
	}
	if got := countOutbox(t, s, "lesson.completed"); got != 1 {
		t.Fatalf("lesson.completed outbox rows after repeat = %d, want still 1", got)
	}
}

func TestCompleteMilestoneWritesOneMilestoneCompletedOutboxRow(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID := uuid.New()

	if _, err := s.CompleteMilestone(ctx, userID, "m1-demo"); err != nil {
		t.Fatalf("CompleteMilestone: %v", err)
	}
	if got := countOutbox(t, s, "milestone.completed"); got != 1 {
		t.Fatalf("milestone.completed outbox rows = %d, want exactly 1", got)
	}
	if _, err := s.CompleteMilestone(ctx, userID, "m1-demo"); err != nil {
		t.Fatalf("repeat CompleteMilestone: %v", err)
	}
	if got := countOutbox(t, s, "milestone.completed"); got != 1 {
		t.Fatalf("milestone.completed outbox rows after repeat = %d, want still 1", got)
	}
	// A different milestone is a different event.
	if _, err := s.CompleteMilestone(ctx, userID, "m2-api"); err != nil {
		t.Fatalf("second CompleteMilestone: %v", err)
	}
	if got := countOutbox(t, s, "milestone.completed"); got != 2 {
		t.Fatalf("milestone.completed outbox rows after second key = %d, want 2", got)
	}
}

func TestUpsertScoreWritesCoursePassedOnlyOnPassTransition(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userID, courseID := uuid.New(), uuid.New()

	// Failing score: no event.
	if _, err := s.UpsertScore(ctx, userID, courseID, ScoreComponents{50, 50, 50, 50}); err != nil {
		t.Fatalf("failing UpsertScore: %v", err)
	}
	if got := countOutbox(t, s, "course.passed"); got != 0 {
		t.Fatalf("course.passed outbox rows after fail = %d, want 0", got)
	}
	// Fail -> pass transition: exactly one event.
	if _, err := s.UpsertScore(ctx, userID, courseID, ScoreComponents{80, 70, 90, 60}); err != nil {
		t.Fatalf("passing UpsertScore: %v", err)
	}
	if got := countOutbox(t, s, "course.passed"); got != 1 {
		t.Fatalf("course.passed outbox rows after pass = %d, want exactly 1", got)
	}
	// Re-grade of an already-passing score: no second event.
	if _, err := s.UpsertScore(ctx, userID, courseID, ScoreComponents{90, 90, 90, 90}); err != nil {
		t.Fatalf("re-grade UpsertScore: %v", err)
	}
	if got := countOutbox(t, s, "course.passed"); got != 1 {
		t.Fatalf("course.passed outbox rows after re-grade = %d, want still 1", got)
	}
}
