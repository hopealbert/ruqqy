// Integration tests for pgStore against a real local PostgreSQL.
// They need TEST_DATABASE_URL (a scratch database on localhost) and
// skip when it is unset. The setup drops and recreates the database
// and applies migrations 000001+000002, so each run starts clean.
// NEVER point TEST_DATABASE_URL at Neon or any shared database.
package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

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
	if len(applied) != 2 || applied[0] != 1 || applied[1] != 2 {
		t.Fatalf("applied versions = %v, want [1 2] on a fresh database", applied)
	}
	return NewPGStore(pool)
}

func TestSettingsUpsertGetPG(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	if _, ok, err := s.GetSetting(ctx, "support_email"); err != nil || ok {
		t.Fatalf("GetSetting on empty table = %v, %v, want not-found", ok, err)
	}
	got, err := s.UpsertSettings(ctx, []SettingInput{
		{Key: "support_email", Value: "s@example.com"},
		{Key: "meta_pixel_id", Value: "pix1"},
	})
	if err != nil {
		t.Fatalf("UpsertSettings: %v", err)
	}
	if len(got) != 2 || got[0].Key != "meta_pixel_id" || got[1].Value != "s@example.com" {
		t.Fatalf("UpsertSettings returned %+v, want both rows ordered by key", got)
	}
	// Upsert replaces the value.
	if _, err := s.UpsertSettings(ctx, []SettingInput{{Key: "support_email", Value: "other@example.com"}}); err != nil {
		t.Fatalf("UpsertSettings replace: %v", err)
	}
	v, ok, err := s.GetSetting(ctx, "support_email")
	if err != nil || !ok || v != "other@example.com" {
		t.Fatalf("GetSetting after replace = %q %v %v, want other@example.com", v, ok, err)
	}
}

func TestIngestDedupePG(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	eventID := uuid.New()
	userID := uuid.New()
	meta := map[string]any{"event_id": eventID.String(), "consent": true, "payload": map[string]any{"total": 0}}
	first, deduped, err := s.IngestEvent(ctx, eventID, &userID, "order.completed", meta)
	if err != nil || deduped {
		t.Fatalf("first ingest = %+v deduped=%v err=%v, want fresh row", first, deduped, err)
	}
	second, deduped, err := s.IngestEvent(ctx, eventID, &userID, "order.completed", meta)
	if err != nil || !deduped {
		t.Fatalf("second ingest deduped=%v err=%v, want deduped=true", deduped, err)
	}
	if second.ID != first.ID {
		t.Fatalf("duplicate ingest returned a different row id: %v vs %v", second.ID, first.ID)
	}
	if n, err := s.CountActivityTotal(ctx); err != nil || n != 1 {
		t.Fatalf("activity total = %d err=%v, want 1", n, err)
	}
	// The CAPI outcome merge lands on the same row.
	if err := s.UpdateActivityMetadata(ctx, first.ID, map[string]any{"capi": map[string]any{"status": "sent"}}); err != nil {
		t.Fatalf("UpdateActivityMetadata: %v", err)
	}
	rows, err := s.ListActivity(ctx, ActivityFilter{})
	if err != nil || len(rows) != 1 {
		t.Fatalf("ListActivity = %d rows err=%v, want 1", len(rows), err)
	}
	capi, ok := rows[0].Metadata["capi"].(map[string]any)
	if !ok || capi["status"] != "sent" {
		t.Fatalf("metadata capi = %v, want {status: sent}", rows[0].Metadata["capi"])
	}
	if rows[0].EventID == nil || *rows[0].EventID != eventID {
		t.Fatalf("row event_id = %v, want %v", rows[0].EventID, eventID)
	}
}

func TestActivityListFiltersPaginationPG(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	userA, userB := uuid.New(), uuid.New()
	for i, tc := range []struct {
		user uuid.UUID
		typ  string
	}{
		{userA, "lesson.completed"},
		{userB, "order.completed"},
		{userA, "lesson.completed"},
	} {
		_ = i
		if _, _, err := s.IngestEvent(ctx, uuid.New(), &tc.user, tc.typ, map[string]any{}); err != nil {
			t.Fatalf("ingest: %v", err)
		}
	}
	rows, err := s.ListActivity(ctx, ActivityFilter{Type: "lesson.completed"})
	if err != nil || len(rows) != 2 {
		t.Fatalf("type filter = %d rows err=%v, want 2", len(rows), err)
	}
	rows, err = s.ListActivity(ctx, ActivityFilter{UserID: &userB})
	if err != nil || len(rows) != 1 || rows[0].Type != "order.completed" {
		t.Fatalf("user filter = %+v err=%v, want 1 order.completed row", rows, err)
	}
	// Cursor pagination, limit 1: three pages, newest first, no repeats.
	// Pages 1–2 carry the extra (limit+1) row; the last page has just
	// its one row and no extra.
	var cursor string
	seen := map[uuid.UUID]bool{}
	for page := 0; page < 3; page++ {
		rows, err := s.ListActivity(ctx, ActivityFilter{Cursor: cursor, Limit: 1})
		if err != nil {
			t.Fatalf("page %d: %v", page, err)
		}
		want := 2
		if page == 2 {
			want = 1
		}
		if len(rows) != want {
			t.Fatalf("page %d: %d rows, want %d", page, len(rows), want)
		}
		if seen[rows[0].ID] {
			t.Fatalf("page %d repeated row %v", page, rows[0].ID)
		}
		seen[rows[0].ID] = true
		cursor = EncodeCursor(rows[0].CreatedAt, rows[0].ID.String())
	}
	if len(seen) != 3 {
		t.Fatalf("paginated ids = %d, want 3 distinct rows", len(seen))
	}
}

func TestAtRiskPG(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	// Seed directly so created_at can be set in the past: ingest
	// now, then backdate through SQL is overkill — instead the
	// store's AtRiskStudents takes `since`, so ingest recent rows
	// and call it with a `since` in the future for the at-risk case
	// and in the past for the safe case.
	userA, userB := uuid.New(), uuid.New()
	if _, _, err := s.IngestEvent(ctx, uuid.New(), &userA, "order.completed", map[string]any{}); err != nil {
		t.Fatalf("ingest A: %v", err)
	}
	if _, _, err := s.IngestEvent(ctx, uuid.New(), &userB, "order.completed", map[string]any{}); err != nil {
		t.Fatalf("ingest B order: %v", err)
	}
	if _, _, err := s.IngestEvent(ctx, uuid.New(), &userB, "lesson.completed", map[string]any{}); err != nil {
		t.Fatalf("ingest B lesson: %v", err)
	}
	// since = now + 1h: no lesson is that recent, so both are at risk.
	atRisk, err := s.AtRiskStudents(ctx, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("AtRiskStudents: %v", err)
	}
	if len(atRisk) != 2 {
		t.Fatalf("at-risk (future since) = %d, want 2", len(atRisk))
	}
	// since = a year ago: B's lesson is within the window, so only A.
	atRisk, err = s.AtRiskStudents(ctx, time.Now().AddDate(-1, 0, 0))
	if err != nil {
		t.Fatalf("AtRiskStudents: %v", err)
	}
	if len(atRisk) != 1 || atRisk[0].UserID != userA {
		t.Fatalf("at-risk (past since) = %+v, want only user A", atRisk)
	}
	if atRisk[0].LastLessonCompletedAt != nil {
		t.Fatalf("user A last lesson = %v, want nil (never completed)", atRisk[0].LastLessonCompletedAt)
	}
}

func TestContactAuditCountsPG(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	if n, err := s.CountContactSubmissions(ctx); err != nil || n != 0 {
		t.Fatalf("contact count = %d err=%v, want 0", n, err)
	}
	sub, err := s.CreateContactSubmission(ctx, "N", "n@example.com", "hello")
	if err != nil || sub.ID == uuid.Nil {
		t.Fatalf("CreateContactSubmission = %+v err=%v", sub, err)
	}
	if n, err := s.CountContactSubmissions(ctx); err != nil || n != 1 {
		t.Fatalf("contact count = %d err=%v, want 1", n, err)
	}
	actor := uuid.New()
	if err := s.InsertAuditLog(ctx, actor, "settings.updated", "settings", nil, map[string]any{"keys": []string{"support_email"}}); err != nil {
		t.Fatalf("InsertAuditLog: %v", err)
	}
	byType, err := s.CountActivityByType(ctx)
	if err != nil || len(byType) != 0 {
		t.Fatalf("CountActivityByType on empty log = %v err=%v, want empty", byType, err)
	}
	if _, _, err := s.IngestEvent(ctx, uuid.New(), nil, "waitlist.signed_up", map[string]any{}); err != nil {
		t.Fatalf("ingest waitlist: %v", err)
	}
	if n, err := s.CountWaitlistSignups(ctx); err != nil || n != 1 {
		t.Fatalf("waitlist count = %d err=%v, want 1", n, err)
	}
	if n, err := s.CountActivityTotal(ctx); err != nil || n != 1 {
		t.Fatalf("activity total = %d err=%v, want 1", n, err)
	}
}
