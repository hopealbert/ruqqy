// Integration tests for pgStore against a real local PostgreSQL.
// They need TEST_DATABASE_URL (a scratch database on localhost) and
// skip when it is unset. The setup drops and recreates the database
// and applies migrations 000001+000002, so each run starts clean.
// NEVER point TEST_DATABASE_URL at Neon or any shared database.
package main

import (
	"context"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqy/shared/migrate"
	"github.com/hopealbert/ruqqy/shared/tracking"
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
	if len(applied) != 2 || applied[0] != 1 || applied[1] != 2 {
		t.Fatalf("applied versions = %v, want [1 2] on a fresh database", applied)
	}
	return NewPGStore(pool, slog.Default()).(*pgStore)
}

func boolptr(b bool) *bool { return &b }
func intptr(n int) *int    { return &n }

func mustCreatePost(t *testing.T, s Store, slug string) *BlogPost {
	t.Helper()
	p, err := s.CreatePost(context.Background(), BlogPostInput{
		Slug: slug, Title: "Title " + slug, Excerpt: "Ex", Body: "Body", Category: "Engineering",
	})
	if err != nil {
		t.Fatalf("CreatePost %s: %v", slug, err)
	}
	return p
}

func mustPublish(t *testing.T, s Store, slug string) *BlogPost {
	t.Helper()
	p, err := s.UpdatePost(context.Background(), slug, BlogPostInput{Status: strptr("published")})
	if err != nil {
		t.Fatalf("publish %s: %v", slug, err)
	}
	return p
}

func TestPGStoreBlogWorkflow(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()

	// Draft is hidden from public reads.
	mustCreatePost(t, s, "draft-post")
	posts, next, err := s.ListPublishedPosts(ctx, "", 20)
	if err != nil {
		t.Fatalf("ListPublishedPosts: %v", err)
	}
	if len(posts) != 0 || next != "" {
		t.Fatalf("list with only a draft = %d posts, next %q, want 0/empty", len(posts), next)
	}
	if _, err := s.GetPublishedPostBySlug(ctx, "draft-post"); err == nil {
		t.Fatal("GetPublishedPostBySlug(draft) succeeded, want ErrNotFound")
	}

	// Publish: published_at set, one blog.published outbox row.
	p := mustPublish(t, s, "draft-post")
	if p.Status != "published" || p.PublishedAt == nil {
		t.Fatalf("published post = status %q published_at %v", p.Status, p.PublishedAt)
	}
	outbox, err := s.ListOutbox(ctx, 10)
	if err != nil {
		t.Fatalf("ListOutbox: %v", err)
	}
	if len(outbox) != 1 || outbox[0].Type != "blog.published" || outbox[0].Aggregate != "blog_post" {
		t.Fatalf("outbox after publish = %+v, want 1 blog.published", outbox)
	}

	// Public reads serve it.
	posts, _, err = s.ListPublishedPosts(ctx, "", 20)
	if err != nil || len(posts) != 1 {
		t.Fatalf("list after publish = %d posts, err %v, want 1", len(posts), err)
	}

	// Re-publish is a no-op: same published_at, no second event.
	first := *p.PublishedAt
	p2, err := s.UpdatePost(ctx, "draft-post", BlogPostInput{Status: strptr("published")})
	if err != nil {
		t.Fatalf("re-publish: %v", err)
	}
	if !p2.PublishedAt.Equal(first) {
		t.Fatalf("re-publish changed published_at: %v -> %v", first, *p2.PublishedAt)
	}
	outbox, _ = s.ListOutbox(ctx, 10)
	if len(outbox) != 1 {
		t.Fatalf("outbox after re-publish = %d rows, want still 1", len(outbox))
	}

	// Unpublish clears published_at and hides the post again.
	p3, err := s.UpdatePost(ctx, "draft-post", BlogPostInput{Status: strptr("draft")})
	if err != nil {
		t.Fatalf("unpublish: %v", err)
	}
	if p3.Status != "draft" || p3.PublishedAt != nil {
		t.Fatalf("unpublished post = status %q published_at %v", p3.Status, p3.PublishedAt)
	}
	posts, _, _ = s.ListPublishedPosts(ctx, "", 20)
	if len(posts) != 0 {
		t.Fatalf("list after unpublish = %d posts, want 0", len(posts))
	}
}

func TestPGStoreBlogPagination(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	// Three published posts with distinct published_at values,
	// inserted directly so the ordering is deterministic.
	for i, slug := range []string{"oldest", "middle", "newest"} {
		ts := time.Date(2026, 11, 9+i, 12, 0, 0, 0, time.UTC)
		if _, err := s.pool.Exec(ctx,
			`INSERT INTO blog_posts (slug, title, excerpt, body, category, status, published_at, read_minutes)
			 VALUES ($1, $2, $3, $4, 'Engineering', 'published', $5, 5)`,
			slug, "Title "+slug, "Ex", "Body", ts); err != nil {
			t.Fatalf("insert %s: %v", slug, err)
		}
	}
	page1, next, err := s.ListPublishedPosts(ctx, "", 2)
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if len(page1) != 2 || page1[0].Slug != "newest" || page1[1].Slug != "middle" {
		t.Fatalf("page 1 = %v, want [newest middle]", slugsOf(page1))
	}
	if next == "" {
		t.Fatal("page 1 next_cursor is empty, want a cursor")
	}
	page2, next, err := s.ListPublishedPosts(ctx, next, 2)
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if len(page2) != 1 || page2[0].Slug != "oldest" {
		t.Fatalf("page 2 = %v, want [oldest]", slugsOf(page2))
	}
	if next != "" {
		t.Fatalf("page 2 next_cursor = %q, want empty", next)
	}
	// A malformed cursor is treated as the first page.
	pageAll, _, err := s.ListPublishedPosts(ctx, "not-a-cursor", 20)
	if err != nil || len(pageAll) != 3 {
		t.Fatalf("malformed cursor: %d posts, err %v, want 3", len(pageAll), err)
	}
}

func slugsOf(posts []*BlogPost) []string {
	out := make([]string, len(posts))
	for i, p := range posts {
		out[i] = p.Slug
	}
	return out
}

func TestPGStoreBoards(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()
	progID := "11111111-1111-1111-1111-111111111111"
	otherID := "22222222-2222-2222-2222-222222222222"

	general, err := s.CreateAnnouncement(ctx, nil, AnnouncementInput{Title: "General", Body: "G"})
	if err != nil {
		t.Fatalf("create general: %v", err)
	}
	if general.PublishedAt == nil {
		t.Fatal("created published announcement has nil published_at")
	}
	progAnn, err := s.CreateAnnouncement(ctx, &progID, AnnouncementInput{Title: "Programme", Body: "P"})
	if err != nil {
		t.Fatalf("create programme: %v", err)
	}
	if _, err := s.CreateAnnouncement(ctx, &otherID, AnnouncementInput{Title: "Other", Body: "O"}); err != nil {
		t.Fatalf("create other programme: %v", err)
	}

	// Boards are isolated: the general board holds only the general
	// announcement, each programme board only its own.
	generalBoard, _, err := s.ListBoard(ctx, nil, "", 20)
	if err != nil || len(generalBoard) != 1 || generalBoard[0].ID != general.ID {
		t.Fatalf("general board = %d items, err %v, want 1 (the general announcement)", len(generalBoard), err)
	}
	progBoard, _, err := s.ListBoard(ctx, &progID, "", 20)
	if err != nil || len(progBoard) != 1 || progBoard[0].ID != progAnn.ID {
		t.Fatalf("programme board = %d items, err %v, want 1 (the programme announcement)", len(progBoard), err)
	}

	// DELETE unpublishes: the row leaves the board but still exists.
	deleted, err := s.DeleteAnnouncement(ctx, progAnn.ID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if deleted.Published || deleted.PublishedAt != nil {
		t.Fatalf("deleted announcement = published %v published_at %v, want false/nil", deleted.Published, deleted.PublishedAt)
	}
	progBoard, _, _ = s.ListBoard(ctx, &progID, "", 20)
	if len(progBoard) != 0 {
		t.Fatalf("programme board after delete = %d items, want 0", len(progBoard))
	}
	if _, err := s.GetAnnouncementByID(ctx, progAnn.ID); err != nil {
		t.Fatalf("GetAnnouncementByID after delete: %v (the row must still exist)", err)
	}

	// Publish/unpublish transitions on PUT.
	draft, err := s.CreateAnnouncement(ctx, nil, AnnouncementInput{Title: "Draft", Body: "D", Published: boolptr(false)})
	if err != nil {
		t.Fatalf("create unpublished: %v", err)
	}
	if draft.PublishedAt != nil {
		t.Fatal("created unpublished announcement has non-nil published_at")
	}
	generalBoard, _, _ = s.ListBoard(ctx, nil, "", 20)
	if len(generalBoard) != 1 {
		t.Fatalf("general board with an unpublished row = %d items, want 1", len(generalBoard))
	}
	published, err := s.UpdateAnnouncement(ctx, draft.ID, AnnouncementInput{Published: boolptr(true)})
	if err != nil {
		t.Fatalf("publish announcement: %v", err)
	}
	if !published.Published || published.PublishedAt == nil {
		t.Fatalf("published announcement = published %v published_at %v", published.Published, published.PublishedAt)
	}
}

func TestPGStoreWaitlistDuplicate(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()

	first, created, err := s.CreateWaitlistSignup(ctx, "learner@example.com", "go-backend-development", tracking.Context{})
	if err != nil || !created {
		t.Fatalf("first signup: created=%v err=%v, want true/nil", created, err)
	}
	dup, created, err := s.CreateWaitlistSignup(ctx, "learner@example.com", "go-backend-development", tracking.Context{})
	if err != nil || created {
		t.Fatalf("duplicate signup: created=%v err=%v, want false/nil", created, err)
	}
	if dup.ID != first.ID {
		t.Fatalf("duplicate id = %q, want %q", dup.ID, first.ID)
	}
	other, created, err := s.CreateWaitlistSignup(ctx, "learner@example.com", "youtube-automation", tracking.Context{})
	if err != nil || !created || other.ID == first.ID {
		t.Fatalf("other programme signup: created=%v id=%q, want a new row", created, other.ID)
	}
	// Exactly two waitlist.signed_up outbox rows (one per created signup).
	outbox, err := s.ListOutbox(ctx, 10)
	if err != nil {
		t.Fatalf("ListOutbox: %v", err)
	}
	if len(outbox) != 2 {
		t.Fatalf("outbox = %d rows, want 2", len(outbox))
	}
	for _, e := range outbox {
		if e.Type != "waitlist.signed_up" {
			t.Fatalf("outbox event type = %q, want waitlist.signed_up", e.Type)
		}
	}
	// List is newest first.
	signups, next, err := s.ListWaitlistSignups(ctx, "", 20)
	if err != nil || len(signups) != 2 || next != "" {
		t.Fatalf("list waitlist = %d items, next %q, err %v, want 2/empty/nil", len(signups), next, err)
	}
}

func TestPGStoreSitePages(t *testing.T) {
	s := setupTestDB(t)
	ctx := context.Background()

	// Upsert creates, re-upsert with the same values keeps the row.
	page, err := s.UpsertSitePage(ctx, "faq", SitePageInput{
		Title:  strptr("Frequently asked questions"),
		Blocks: &[]SitePageBlock{{Heading: "Q?", Body: "A."}},
	})
	if err != nil {
		t.Fatalf("upsert faq: %v", err)
	}
	if page.Blocks == nil || len(page.Blocks) != 1 {
		t.Fatalf("faq blocks = %v, want 1 block", page.Blocks)
	}
	again, err := s.UpsertSitePage(ctx, "faq", SitePageInput{
		Title:  strptr("Frequently asked questions"),
		Blocks: &[]SitePageBlock{{Heading: "Q?", Body: "A."}},
	})
	if err != nil {
		t.Fatalf("re-upsert faq: %v", err)
	}
	if again.ID != page.ID {
		t.Fatalf("re-upsert created a new row: %q vs %q", again.ID, page.ID)
	}
	// Partial update: title only, blocks untouched.
	updated, err := s.UpsertSitePage(ctx, "faq", SitePageInput{Title: strptr("FAQ")})
	if err != nil {
		t.Fatalf("upsert faq title: %v", err)
	}
	if updated.Title != "FAQ" || len(updated.Blocks) != 1 || updated.Blocks[0].Heading != "Q?" {
		t.Fatalf("partial upsert = %+v, want title FAQ with blocks kept", updated)
	}
	if _, err := s.GetSitePage(ctx, "missing"); err == nil {
		t.Fatal("GetSitePage(missing) succeeded, want ErrNotFound")
	}
}
