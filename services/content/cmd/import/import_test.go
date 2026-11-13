// Import tests for the content service (Phase 5).
//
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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqiacademy/shared/migrate"
)

// setupImportTestDB drops and recreates a scratch database for the
// import tests and applies migrations. It uses its OWN database
// (ruqqi_content_import_test, derived from TEST_DATABASE_URL's
// server), not TEST_DATABASE_URL itself: `go test ./...` runs
// packages in parallel, and the content package's pgStore tests drop
// and recreate TEST_DATABASE_URL, so sharing it would race.
func setupImportTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping import integration tests")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	host := u.Hostname()
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		t.Fatalf("refusing non-localhost TEST_DATABASE_URL host %q", host)
	}
	dbName := "ruqqi_content_import_test"
	u.Path = "/" + dbName
	dsn = u.String()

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
	if _, err := migrate.Apply(ctx, pool, "../../migrations"); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return pool
}

func TestParseBlogFile(t *testing.T) {
	root, err := findRepoRoot()
	if err != nil {
		t.Fatalf("findRepoRoot: %v", err)
	}
	posts, err := loadBlogPosts(root)
	if err != nil {
		t.Fatalf("loadBlogPosts: %v", err)
	}
	if len(posts) != 3 {
		t.Fatalf("loaded %d blog posts, want 3", len(posts))
	}
	want := map[string]struct {
		title, category string
		readMinutes     int
		date            string
	}{
		"your-first-week-of-go":                  {"From Hello World to HTTP Server: Your First Week of Go", "Engineering", 6, "2026-11-11"},
		"five-automations-small-business":        {"Five Automations Every Small Business Should Be Running", "Business", 5, "2026-11-09"},
		"anatomy-of-a-video-first-million-views": {"The Anatomy of a Video That Earns Its First Million Views", "Creator", 6, "2026-11-10"},
	}
	for _, p := range posts {
		w, ok := want[p.Slug]
		if !ok {
			t.Fatalf("unexpected post slug %q", p.Slug)
		}
		if p.Title != w.title || p.Category != w.category || p.ReadMinutes != w.readMinutes {
			t.Fatalf("post %s = title %q category %q readMinutes %d, want %q/%q/%d",
				p.Slug, p.Title, p.Category, p.ReadMinutes, w.title, w.category, w.readMinutes)
		}
		if p.Date.Format("2006-01-02") != w.date {
			t.Fatalf("post %s date = %s, want %s", p.Slug, p.Date.Format("2006-01-02"), w.date)
		}
		if p.Author != "Ruqqi Academy" {
			t.Fatalf("post %s author = %q, want Ruqqi Academy (frontmatter default)", p.Slug, p.Author)
		}
		if p.Body == "" || !strings.HasPrefix(p.Body, "# ") {
			t.Fatalf("post %s body is empty or has no Markdown heading", p.Slug)
		}
		if !strings.Contains(p.Excerpt, " ") {
			t.Fatalf("post %s excerpt looks empty: %q", p.Slug, p.Excerpt)
		}
	}
}

func TestImportIdempotency(t *testing.T) {
	pool := setupImportTestDB(t)
	ctx := context.Background()
	root, err := findRepoRoot()
	if err != nil {
		t.Fatalf("findRepoRoot: %v", err)
	}
	posts, err := loadBlogPosts(root)
	if err != nil {
		t.Fatalf("loadBlogPosts: %v", err)
	}

	// First run: 3 posts + 4 pages created.
	counts, err := runImport(ctx, pool, posts)
	if err != nil {
		t.Fatalf("first import: %v", err)
	}
	if counts.BlogPosts.Created != 3 || counts.BlogPosts.Updated != 0 || counts.BlogPosts.Unchanged != 0 {
		t.Fatalf("first import blog_posts = %+v, want 3 created", counts.BlogPosts)
	}
	if counts.SitePages.Created != 4 || counts.SitePages.Updated != 0 || counts.SitePages.Unchanged != 0 {
		t.Fatalf("first import site_pages = %+v, want 4 created", counts.SitePages)
	}

	// Second run: 0 created, 0 updated everywhere.
	counts, err = runImport(ctx, pool, posts)
	if err != nil {
		t.Fatalf("second import: %v", err)
	}
	if counts.BlogPosts.Created != 0 || counts.BlogPosts.Updated != 0 || counts.BlogPosts.Unchanged != 3 {
		t.Fatalf("second import blog_posts = %+v, want 0/0/3", counts.BlogPosts)
	}
	if counts.SitePages.Created != 0 || counts.SitePages.Updated != 0 || counts.SitePages.Unchanged != 4 {
		t.Fatalf("second import site_pages = %+v, want 0/0/4", counts.SitePages)
	}

	// The imported rows are what the service serves: published posts
	// with published_at = the frontmatter date.
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM blog_posts WHERE status = 'published'`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("published blog_posts = %d, err %v, want 3", n, err)
	}
	var publishedAt string
	if err := pool.QueryRow(ctx, `SELECT published_at::date::text FROM blog_posts WHERE slug = 'your-first-week-of-go'`).Scan(&publishedAt); err != nil || publishedAt != "2026-11-11" {
		t.Fatalf("your-first-week-of-go published_at = %q, err %v, want 2026-11-11", publishedAt, err)
	}
	// Seeded pages: faq carries the 3 live questions + sign-off.
	var blocksJSON string
	if err := pool.QueryRow(ctx, `SELECT blocks::text FROM site_pages WHERE slug = 'faq'`).Scan(&blocksJSON); err != nil {
		t.Fatalf("faq blocks: %v", err)
	}
	for _, q := range []string{
		"How do I earn a Ruqqi certification?",
		"Is Ruqqi Academy really free to start?",
		"I am a beginner. Where should I start?",
		"Happy learning!",
	} {
		if !strings.Contains(blocksJSON, q) {
			t.Fatalf("faq blocks missing %q: %s", q, blocksJSON)
		}
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM site_pages`).Scan(&n); err != nil || n != 4 {
		t.Fatalf("site_pages = %d, err %v, want 4", n, err)
	}
}
