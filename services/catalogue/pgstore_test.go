// Integration tests for pgStore against a real local PostgreSQL.
// They need TEST_DATABASE_URL (a scratch database on localhost) and
// skip when it is unset. The setup drops and recreates the database
// and applies migrations, so each run starts clean.
// NEVER point TEST_DATABASE_URL at Neon or any shared database.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqiacademy/shared/migrate"
)

// setupTestDB drops and recreates the TEST_DATABASE_URL database,
// applies migrations and returns a pgStore. It refuses non-localhost
// URLs so a test run can never wipe a remote database.
func setupTestDB(t *testing.T) *pgStore {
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
	return NewPGStore(pool).(*pgStore)
}

// countOutbox returns how many outbox rows of this type exist.
func countOutbox(t *testing.T, s *pgStore, typ string) int {
	t.Helper()
	var n int
	if err := s.pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM outbox WHERE type = $1`, typ).Scan(&n); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	return n
}

func strptr(s string) *string     { return &s }
func floatptr(f float64) *float64 { return &f }
func boolptr(b bool) *bool        { return &b }
func intptr(n int) *int           { return &n }

func mustProgramme(t *testing.T, s Store, slug string, ordering int) *Programme {
	t.Helper()
	p, err := s.CreateProgramme(context.Background(), ProgrammeInput{
		Slug: slug, Title: "Programme " + slug,
		Description: strptr("desc"), Price: floatptr(49.99),
		Ordering: intptr(ordering),
	})
	if err != nil {
		t.Fatalf("CreateProgramme: %v", err)
	}
	return p
}

func TestProgrammeCRUDAndPriceRoundTrip(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()

	p := mustProgramme(t, s, "go-backend-development", 1)
	if p.Price != 49.99 {
		t.Fatalf("price = %v, want 49.99 (NUMERIC round-trip)", p.Price)
	}
	if p.ModuleCount != 0 || p.SessionCount != 0 {
		t.Fatalf("counts = %d/%d, want 0/0", p.ModuleCount, p.SessionCount)
	}

	detail, err := s.GetProgrammeBySlug(ctx, p.Slug)
	if err != nil {
		t.Fatalf("GetProgrammeBySlug: %v", err)
	}
	if detail.Capstone != nil || len(detail.Modules) != 0 {
		t.Fatalf("empty programme detail: modules=%d capstone=%v", len(detail.Modules), detail.Capstone)
	}

	updated, err := s.UpdateProgramme(ctx, p.ID, ProgrammeInput{
		Slug: p.Slug, Title: "Go Backend Development",
		Price: floatptr(0),
	})
	if err != nil {
		t.Fatalf("UpdateProgramme: %v", err)
	}
	if updated.Price != 0 || updated.Title != "Go Backend Development" {
		t.Fatalf("updated programme: %+v", updated)
	}

	// Unpublish: public read 404s, admin read still works.
	if _, err := s.SetProgrammePublished(ctx, p.ID, false); err != nil {
		t.Fatalf("SetProgrammePublished: %v", err)
	}
	if _, err := s.GetProgrammeBySlug(ctx, p.Slug); err != ErrNotFound {
		t.Fatalf("GetProgrammeBySlug unpublished: err = %v, want ErrNotFound", err)
	}
	admin, err := s.GetProgrammeBySlugAdmin(ctx, p.Slug)
	if err != nil {
		t.Fatalf("GetProgrammeBySlugAdmin: %v", err)
	}
	if admin.Published {
		t.Fatal("admin view of unpublished programme still published")
	}

	// Delete = unpublish, never hard-delete: the row still exists.
	deleted, err := s.DeleteProgramme(ctx, p.ID)
	if err != nil {
		t.Fatalf("DeleteProgramme: %v", err)
	}
	if deleted.Published {
		t.Fatal("DeleteProgramme left published=true")
	}
	if _, err := s.GetProgrammeByID(ctx, p.ID); err != nil {
		t.Fatalf("GetProgrammeByID after delete: %v (row must survive)", err)
	}

	// Duplicate slug conflicts.
	if _, err := s.CreateProgramme(ctx, ProgrammeInput{Slug: "other", Title: "x"}); err != nil {
		t.Fatalf("CreateProgramme other: %v", err)
	}
	if _, err := s.CreateProgramme(ctx, ProgrammeInput{Slug: "other", Title: "y"}); err != ErrConflict {
		t.Fatalf("duplicate slug: err = %v, want ErrConflict", err)
	}
}

func TestCursorPagination(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	for i, slug := range []string{"p-a", "p-b", "p-c"} {
		mustProgramme(t, s, slug, i+1)
	}
	page1, next, err := s.ListProgrammes(ctx, "", 2)
	if err != nil {
		t.Fatalf("ListProgrammes: %v", err)
	}
	if len(page1) != 2 || next == "" {
		t.Fatalf("page1: len=%d next=%q, want 2 + cursor", len(page1), next)
	}
	if page1[0].Slug != "p-a" || page1[1].Slug != "p-b" {
		t.Fatalf("page1 order: %s, %s", page1[0].Slug, page1[1].Slug)
	}
	page2, next2, err := s.ListProgrammes(ctx, next, 2)
	if err != nil {
		t.Fatalf("ListProgrammes page2: %v", err)
	}
	if len(page2) != 1 || page2[0].Slug != "p-c" || next2 != "" {
		t.Fatalf("page2: len=%d slug=%v next=%q", len(page2), page2, next2)
	}
	// Malformed cursor is treated as the first page.
	pageX, _, err := s.ListProgrammes(ctx, "!!!not-a-cursor", 2)
	if err != nil || len(pageX) != 2 || pageX[0].Slug != "p-a" {
		t.Fatalf("malformed cursor: len=%d err=%v", len(pageX), err)
	}
}

func TestCourseLessonDetailAndCapstone(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	p := mustProgramme(t, s, "go-backend-development", 1)

	c1, err := s.CreateCourse(ctx, CourseInput{
		ProgrammeID: p.ID, Code: "GO101", Slug: "go101", Title: "Foundations",
		Description: strptr("first"), Ordering: intptr(1),
	})
	if err != nil {
		t.Fatalf("CreateCourse GO101: %v", err)
	}
	c2, err := s.CreateCourse(ctx, CourseInput{
		ProgrammeID: p.ID, Code: "GO206", Slug: "go206", Title: "Capstone",
		Ordering: intptr(2),
	})
	if err != nil {
		t.Fatalf("CreateCourse GO206: %v", err)
	}
	for n := 1; n <= 3; n++ {
		if _, err := s.CreateLesson(ctx, c1.ID, LessonInput{
			Number: n, Title: "Lesson", Body: "body",
		}); err != nil {
			t.Fatalf("CreateLesson %d: %v", n, err)
		}
	}
	if _, err := s.CreateLesson(ctx, c2.ID, LessonInput{
		Number: 1, Title: "Capstone lesson", Body: "body",
	}); err != nil {
		t.Fatalf("CreateLesson capstone: %v", err)
	}

	detail, err := s.GetProgrammeBySlug(ctx, p.Slug)
	if err != nil {
		t.Fatalf("GetProgrammeBySlug: %v", err)
	}
	if detail.ModuleCount != 2 || detail.SessionCount != 4 {
		t.Fatalf("counts = %d/%d, want 2/4", detail.ModuleCount, detail.SessionCount)
	}
	if len(detail.Modules) != 2 || detail.Modules[0].LessonCount != 3 || detail.Modules[1].LessonCount != 1 {
		t.Fatalf("modules lesson counts: %+v", detail.Modules)
	}
	// Capstone is the last module by ordering (GO206), with its
	// title/description — no invented milestone data.
	if detail.Capstone == nil || detail.Capstone.Code != "GO206" || detail.Capstone.Title != "Capstone" {
		t.Fatalf("capstone: %+v", detail.Capstone)
	}

	// Lesson lookup by course + number; delete unpublishes only.
	lesson, err := s.GetLesson(ctx, c1.ID, 2)
	if err != nil {
		t.Fatalf("GetLesson: %v", err)
	}
	if lesson.Number != 2 || lesson.Videos == nil {
		t.Fatalf("lesson: %+v (videos must be non-nil)", lesson)
	}
	deleted, err := s.DeleteLesson(ctx, c1.ID, 2)
	if err != nil || deleted.Published {
		t.Fatalf("DeleteLesson: %v published=%v", err, deleted.Published)
	}
	if _, err := s.GetLesson(ctx, c1.ID, 2); err != nil {
		t.Fatalf("GetLesson after unpublish: %v (store returns the row; handler gates visibility)", err)
	}
	// ... but the public course view no longer counts it.
	course, err := s.GetCourseBySlug(ctx, "go101")
	if err != nil {
		t.Fatalf("GetCourseBySlug: %v", err)
	}
	if course.LessonCount != 2 {
		t.Fatalf("public lesson_count = %d, want 2", course.LessonCount)
	}
	// Progress summary is always nil in Phase 2.
	if course.ProgressSummary != nil {
		t.Fatalf("progress_summary = %+v, want nil", course.ProgressSummary)
	}
}

func TestDocumentsAndPathways(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	p := mustProgramme(t, s, "go-backend-development", 1)
	c, err := s.CreateCourse(ctx, CourseInput{
		ProgrammeID: p.ID, Code: "GO101", Slug: "go101", Title: "Foundations",
	})
	if err != nil {
		t.Fatalf("CreateCourse: %v", err)
	}

	doc, err := s.CreateCourseDocument(ctx, c.ID, DocumentInput{
		Kind: strptr("overview"), Title: "Overview", Body: "body",
	})
	if err != nil {
		t.Fatalf("CreateCourseDocument: %v", err)
	}
	got, err := s.GetCourseDocument(ctx, c.ID, "overview")
	if err != nil || got.ID != doc.ID {
		t.Fatalf("GetCourseDocument: %v %+v", err, got)
	}
	updated, err := s.UpdateDocumentByID(ctx, doc.ID, DocumentInput{Title: "Overview v2", Body: "body2"})
	if err != nil || updated.Title != "Overview v2" {
		t.Fatalf("UpdateDocumentByID: %v %+v", err, updated)
	}
	deleted, err := s.DeleteDocumentByID(ctx, doc.ID)
	if err != nil || deleted.Published {
		t.Fatalf("DeleteDocumentByID: %v %+v", err, deleted)
	}
	if _, err := s.GetCourseDocument(ctx, c.ID, "overview"); err != ErrNotFound {
		t.Fatalf("GetCourseDocument after delete: err = %v, want ErrNotFound", err)
	}
	if _, err := s.GetCourseDocumentByID(ctx, doc.ID); err != nil {
		t.Fatalf("GetCourseDocumentByID after delete: %v (row must survive)", err)
	}

	// Pathways have no store create method in Phase 2 (no write route
	// in the spec); seed one directly and read it back.
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO pathways (slug, school, title, overview, outcomes, ordering)
		 VALUES ('facebook-ads-mastery', 'Marketing', 'Facebook Ads', 'overview', '["a","b"]'::jsonb, 1)`); err != nil {
		t.Fatalf("seed pathway: %v", err)
	}
	pathways, next, err := s.ListPathways(ctx, "", 20)
	if err != nil || len(pathways) != 1 || next != "" {
		t.Fatalf("ListPathways: %v len=%d next=%q", err, len(pathways), next)
	}
	if len(pathways[0].Outcomes) != 2 {
		t.Fatalf("pathway outcomes: %v", pathways[0].Outcomes)
	}
	pw, err := s.GetPathwayBySlug(ctx, "facebook-ads-mastery")
	if err != nil || pw.School != "Marketing" {
		t.Fatalf("GetPathwayBySlug: %v %+v", err, pw)
	}
	if _, err := s.GetPathwayBySlug(ctx, "nope"); err != ErrNotFound {
		t.Fatalf("GetPathwayBySlug missing: err = %v, want ErrNotFound", err)
	}
}

func TestSearchGrouping(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	p := mustProgramme(t, s, "go-backend-development", 1)
	c, err := s.CreateCourse(ctx, CourseInput{
		ProgrammeID: p.ID, Code: "GO101", Slug: "go101", Title: "Go Foundations",
	})
	if err != nil {
		t.Fatalf("CreateCourse: %v", err)
	}
	if _, err := s.CreateLesson(ctx, c.ID, LessonInput{
		Number: 1, Title: "Go Variables", Body: "body",
	}); err != nil {
		t.Fatalf("CreateLesson: %v", err)
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO pathways (slug, school, title, overview, ordering)
		 VALUES ('go-career', 'Career', 'Go Engineer Path', 'overview', 1)`); err != nil {
		t.Fatalf("seed pathway: %v", err)
	}

	res, err := s.Search(ctx, "go", 20)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Programmes) != 1 || len(res.Courses) != 1 || len(res.Lessons) != 1 || len(res.Pathways) != 1 {
		t.Fatalf("search groups: programmes=%d courses=%d lessons=%d pathways=%d",
			len(res.Programmes), len(res.Courses), len(res.Lessons), len(res.Pathways))
	}
	if res.Articles == nil || len(res.Articles) != 0 {
		t.Fatalf("articles must be an empty array, got %v", res.Articles)
	}
	// LIKE wildcards in the query are escaped: "%" matches nothing.
	res2, err := s.Search(ctx, "%", 20)
	if err != nil {
		t.Fatalf("Search %%: %v", err)
	}
	if len(res2.Programmes)+len(res2.Courses)+len(res2.Lessons)+len(res2.Pathways) != 0 {
		t.Fatalf("wildcard search matched rows: %+v", res2)
	}
	// Unpublished rows never surface in search.
	if _, err := s.SetProgrammePublished(ctx, p.ID, false); err != nil {
		t.Fatalf("unpublish: %v", err)
	}
	res3, err := s.Search(ctx, "go", 20)
	if err != nil {
		t.Fatalf("Search after unpublish: %v", err)
	}
	if len(res3.Programmes) != 0 || len(res3.Courses) != 0 || len(res3.Lessons) != 0 {
		t.Fatalf("search after unpublish: %+v", res3)
	}
}

func TestStorePathwayPaginationAndUnpublishedInvisibility(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	p := mustProgramme(t, s, "go-backend-development", 1)
	c, err := s.CreateCourse(ctx, CourseInput{
		ProgrammeID: p.ID, Code: "GO101", Slug: "go101", Title: "Go Foundations",
	})
	if err != nil {
		t.Fatalf("CreateCourse: %v", err)
	}
	// Three published pathways + one unpublished; cursor pages of 2.
	for i, slug := range []string{"pw-a", "pw-b", "pw-c"} {
		if _, err := s.pool.Exec(ctx,
			`INSERT INTO pathways (slug, school, title, overview, ordering)
			 VALUES ($1, 'Marketing', $2, 'overview', $3)`, slug, "Pathway "+slug, i+1); err != nil {
			t.Fatalf("seed pathway %s: %v", slug, err)
		}
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO pathways (slug, school, title, overview, ordering, published)
		 VALUES ('pw-hidden', 'Marketing', 'Hidden Pathway', 'overview', 4, false)`); err != nil {
		t.Fatalf("seed hidden pathway: %v", err)
	}
	page1, next, err := s.ListPathways(ctx, "", 2)
	if err != nil {
		t.Fatalf("ListPathways page 1: %v", err)
	}
	if len(page1) != 2 || next == "" {
		t.Fatalf("page 1: len=%d next=%q, want 2 + cursor", len(page1), next)
	}
	if page1[0].Slug != "pw-a" || page1[1].Slug != "pw-b" {
		t.Fatalf("page 1 order: %s, %s", page1[0].Slug, page1[1].Slug)
	}
	page2, next2, err := s.ListPathways(ctx, next, 2)
	if err != nil {
		t.Fatalf("ListPathways page 2: %v", err)
	}
	if len(page2) != 1 || page2[0].Slug != "pw-c" || next2 != "" {
		t.Fatalf("page 2: len=%d slug=%v next=%q (hidden pathway must not appear)", len(page2), page2, next2)
	}
	if _, err := s.GetPathwayBySlug(ctx, "pw-hidden"); err != ErrNotFound {
		t.Fatalf("GetPathwayBySlug hidden: err = %v, want ErrNotFound", err)
	}

	// Unpublish the programme: it vanishes from every public read.
	if _, err := s.SetProgrammePublished(ctx, p.ID, false); err != nil {
		t.Fatalf("unpublish programme: %v", err)
	}
	progs, _, err := s.ListProgrammes(ctx, "", 20)
	if err != nil {
		t.Fatalf("ListProgrammes: %v", err)
	}
	if len(progs) != 0 {
		t.Fatalf("ListProgrammes after unpublish = %d, want 0", len(progs))
	}
	if _, err := s.GetProgrammeBySlug(ctx, p.Slug); err != ErrNotFound {
		t.Fatalf("GetProgrammeBySlug unpublished: err = %v, want ErrNotFound", err)
	}
	if _, err := s.GetCourseBySlug(ctx, "go101"); err != ErrNotFound {
		t.Fatalf("GetCourseBySlug in unpublished programme: err = %v, want ErrNotFound", err)
	}
	// Admin getters still see the rows.
	if _, err := s.GetProgrammeBySlugAdmin(ctx, p.Slug); err != nil {
		t.Fatalf("GetProgrammeBySlugAdmin: %v", err)
	}
	if _, err := s.GetCourseBySlugAdmin(ctx, "go101"); err != nil {
		t.Fatalf("GetCourseBySlugAdmin: %v", err)
	}
	_ = c
}

func TestStoreSearchUnderscoreEscaping(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	p := mustProgramme(t, s, "go-backend-development", 1)
	c, err := s.CreateCourse(ctx, CourseInput{
		ProgrammeID: p.ID, Code: "GO101", Slug: "go101", Title: "Go Foundations",
	})
	if err != nil {
		t.Fatalf("CreateCourse: %v", err)
	}
	if _, err := s.CreateLesson(ctx, c.ID, LessonInput{
		Number: 1, Title: "Go Variables", Body: "body",
	}); err != nil {
		t.Fatalf("CreateLesson: %v", err)
	}
	// "_" is a LIKE wildcard for one character; escaped, it must match
	// nothing (no title contains a literal underscore).
	res, err := s.Search(ctx, "_", 20)
	if err != nil {
		t.Fatalf("Search _: %v", err)
	}
	if len(res.Programmes)+len(res.Courses)+len(res.Lessons)+len(res.Pathways) != 0 {
		t.Fatalf("underscore search matched rows: %+v", res)
	}
	// A backslash in the query is literal too.
	res, err = s.Search(ctx, `\`, 20)
	if err != nil {
		t.Fatalf("Search backslash: %v", err)
	}
	if len(res.Programmes)+len(res.Courses)+len(res.Lessons)+len(res.Pathways) != 0 {
		t.Fatalf("backslash search matched rows: %+v", res)
	}
	// Case-insensitive: "GO" finds the same rows as "go".
	res, err = s.Search(ctx, "GO", 20)
	if err != nil {
		t.Fatalf("Search GO: %v", err)
	}
	if len(res.Programmes) != 1 || len(res.Courses) != 1 || len(res.Lessons) != 1 {
		t.Fatalf("case-insensitive search: programmes=%d courses=%d lessons=%d, want 1/1/1",
			len(res.Programmes), len(res.Courses), len(res.Lessons))
	}
	// Per-group limit: limit=1 caps each group at 1 (not the total).
	if _, err := s.CreateLesson(ctx, c.ID, LessonInput{
		Number: 2, Title: "Go Functions", Body: "body",
	}); err != nil {
		t.Fatalf("CreateLesson 2: %v", err)
	}
	res, err = s.Search(ctx, "go", 1)
	if err != nil {
		t.Fatalf("Search limit 1: %v", err)
	}
	if len(res.Lessons) != 1 {
		t.Fatalf("limit=1 lessons = %d, want 1 (per-group cap)", len(res.Lessons))
	}
}

// TestServerWiring proves the route table and auth middleware: /health
// and /ready are live, public reads answer on the fresh (empty) test
// database, and auth-gated routes reject unauthenticated callers with
// 401 before reaching a handler.
func TestServerWiring(t *testing.T) {
	s := setupTestDB(t)
	srv := &Server{Store: s, Log: slog.Default(), JWTSecret: "test-secret"}
	h := srv.Handler()

	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := get("/health"); rec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want 200", rec.Code)
	}
	if rec := get("/ready"); rec.Code != http.StatusOK {
		t.Fatalf("GET /ready = %d, want 200", rec.Code)
	}
	// Public read routes answer 200 on the empty database (empty list
	// envelope), proving the route exists and the handler runs.
	if rec := get("/api/v1/catalogue/programmes"); rec.Code != http.StatusOK {
		t.Fatalf("GET /programmes = %d, want 200", rec.Code)
	}
	if rec := get("/api/v1/catalogue/search?q=go"); rec.Code != http.StatusOK {
		t.Fatalf("GET /search = %d, want 200", rec.Code)
	}
	// Unknown pathway is 404, not a stub 501.
	if rec := get("/api/v1/catalogue/pathways/x"); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /pathways/x = %d, want 404", rec.Code)
	}
	// Gated read without a token: 401, not the handler.
	if rec := get("/api/v1/catalogue/courses/go101"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /courses without token = %d, want 401", rec.Code)
	}
	// Write without a token: 401.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/catalogue/programmes", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /programmes without token = %d, want 401", rec.Code)
	}
	// Bad token: 401.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/catalogue/courses/go101", nil)
	req.Header.Set("Authorization", "Bearer bogus")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /courses with bad token = %d, want 401", rec.Code)
	}
	// Programme-document update/delete routes do not exist: the path
	// matches the GET route, so the mux answers 405.
	req = httptest.NewRequest(http.MethodPut, "/api/v1/catalogue/programmes/x/documents/y", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT programme document = %d, want 405", rec.Code)
	}
}

func TestProgrammeUpdatedOutbox(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()

	// Create writes no event: programme.updated is an update, not a
	// create.
	p := mustProgramme(t, s, "go-backend-development", 1)
	if got := countOutbox(t, s, "programme.updated"); got != 0 {
		t.Fatalf("programme.updated outbox rows after create = %d, want 0", got)
	}
	if _, err := s.UpdateProgramme(ctx, p.ID, ProgrammeInput{
		Slug: p.Slug, Title: "Go Backend Development", Price: floatptr(0),
	}); err != nil {
		t.Fatalf("UpdateProgramme: %v", err)
	}
	if got := countOutbox(t, s, "programme.updated"); got != 1 {
		t.Fatalf("programme.updated outbox rows after update = %d, want 1", got)
	}
	// A publish toggle is a programme update too.
	if _, err := s.SetProgrammePublished(ctx, p.ID, false); err != nil {
		t.Fatalf("SetProgrammePublished: %v", err)
	}
	if got := countOutbox(t, s, "programme.updated"); got != 2 {
		t.Fatalf("programme.updated outbox rows after toggle = %d, want 2", got)
	}
}

func TestLessonPublishedOutbox(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	p := mustProgramme(t, s, "go-backend-development", 1)
	c, err := s.CreateCourse(ctx, CourseInput{
		ProgrammeID: p.ID, Code: "GO101", Slug: "go101", Title: "Foundations",
	})
	if err != nil {
		t.Fatalf("CreateCourse: %v", err)
	}

	// Created published: one lesson.published.
	if _, err := s.CreateLesson(ctx, c.ID, LessonInput{Number: 1, Title: "L1", Body: "body"}); err != nil {
		t.Fatalf("CreateLesson published: %v", err)
	}
	if got := countOutbox(t, s, "lesson.published"); got != 1 {
		t.Fatalf("lesson.published outbox rows after create = %d, want 1", got)
	}
	// Created unpublished: no event.
	if _, err := s.CreateLesson(ctx, c.ID, LessonInput{
		Number: 2, Title: "L2", Body: "body", Published: boolptr(false),
	}); err != nil {
		t.Fatalf("CreateLesson unpublished: %v", err)
	}
	if got := countOutbox(t, s, "lesson.published"); got != 1 {
		t.Fatalf("lesson.published outbox rows after unpublished create = %d, want still 1", got)
	}
	// Publishing the second lesson: one more event.
	if _, err := s.SetLessonPublished(ctx, c.ID, 2, true); err != nil {
		t.Fatalf("SetLessonPublished true: %v", err)
	}
	if got := countOutbox(t, s, "lesson.published"); got != 2 {
		t.Fatalf("lesson.published outbox rows after publish toggle = %d, want 2", got)
	}
	// Unpublishing writes no event.
	if _, err := s.SetLessonPublished(ctx, c.ID, 2, false); err != nil {
		t.Fatalf("SetLessonPublished false: %v", err)
	}
	if got := countOutbox(t, s, "lesson.published"); got != 2 {
		t.Fatalf("lesson.published outbox rows after unpublish = %d, want still 2", got)
	}
	// Updating a published lesson writes another lesson.published.
	if _, err := s.UpdateLesson(ctx, c.ID, 1, LessonInput{Number: 1, Title: "L1 revised", Body: "body"}); err != nil {
		t.Fatalf("UpdateLesson: %v", err)
	}
	if got := countOutbox(t, s, "lesson.published"); got != 3 {
		t.Fatalf("lesson.published outbox rows after update = %d, want 3", got)
	}
}
