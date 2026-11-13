// Command import loads the content service's seed content from the
// repo's files into the content database, idempotently.
//
// Usage (from services/content, or from the repo root):
//
//	DATABASE_URL=<redacted>
//
// The repo root is found by walking up from the working directory (then
// from the executable) until content/blog/ is found; set REPO_ROOT to
// point at it explicitly instead.
//
// Sources:
//
//   - Blog posts (3): content/blog/*.md — Markdown with YAML
//     frontmatter (title, slug, date, category, excerpt, readMinutes;
//     author defaults to "Ruqqi Academy"). Imported as published
//     posts with published_at = the frontmatter date. Files remain
//     the authoring format; re-importing after an edit updates the
//     file-derived columns. The status is never touched on update
//     (a post unpublished by an admin stays unpublished) and rows
//     are never deleted.
//   - Marketing pages (4): the copy transcribed in seed_pages.go
//     from the live site (src/app/page.tsx FAQ + Why Ruqqi sections,
//     src/app/layout.tsx mission footer). Seeded idempotently by slug;
//     re-running updates title/blocks only when they differ from the
//     transcribed copy. See seed_pages.go for the per-page source
//     notes, including the contact page, for which no live copy
//     exists.
//
// Upserts use the natural keys — blog_posts(slug),
// site_pages(slug) — and update only the source-derived columns when
// they differ. The whole import runs in one transaction: any error
// fails the run and rolls everything back. A second run reports
// 0 created and 0 updated everywhere.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// Counts
// ---------------------------------------------------------------------------

type tableCounts struct {
	Created   int
	Updated   int
	Unchanged int
}

func (c *tableCounts) add(outcome string) {
	switch outcome {
	case "created":
		c.Created++
	case "updated":
		c.Updated++
	default:
		c.Unchanged++
	}
}

type importCounts struct {
	BlogPosts tableCounts
	SitePages tableCounts
}

func (c *importCounts) print() {
	fmt.Printf("blog_posts: %d created, %d updated, %d unchanged\n", c.BlogPosts.Created, c.BlogPosts.Updated, c.BlogPosts.Unchanged)
	fmt.Printf("site_pages: %d created, %d updated, %d unchanged\n", c.SitePages.Created, c.SitePages.Updated, c.SitePages.Unchanged)
}

// ---------------------------------------------------------------------------
// Repo root
// ---------------------------------------------------------------------------

// findRepoRoot walks up from the working directory (then from the
// executable) looking for content/blog/. REPO_ROOT overrides the search.
func findRepoRoot() (string, error) {
	if root := os.Getenv("REPO_ROOT"); root != "" {
		if _, err := os.Stat(filepath.Join(root, "content", "blog")); err != nil {
			return "", fmt.Errorf("REPO_ROOT %q has no content/blog: %w", root, err)
		}
		return root, nil
	}
	starts := []string{"."}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	for _, start := range starts {
		abs, err := filepath.Abs(start)
		if err != nil {
			continue
		}
		for dir := abs; ; dir = filepath.Dir(dir) {
			if _, err := os.Stat(filepath.Join(dir, "content", "blog")); err == nil {
				return dir, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
	return "", fmt.Errorf("could not find repo root (no content/blog above the working directory); set REPO_ROOT")
}

// ---------------------------------------------------------------------------
// Blog frontmatter
// ---------------------------------------------------------------------------

// blogPost is one parsed content/blog/*.md file: frontmatter fields
// plus the Markdown body after the closing ---.
type blogPost struct {
	Slug        string
	Title       string
	Excerpt     string
	Body        string
	Category    string
	Author      string
	ReadMinutes int
	Date        time.Time
}

// parseBlogFile parses one blog Markdown file. Frontmatter is the
// simple `key: value` YAML subset the three live posts use (values
// optionally double-quoted); the body is everything after the
// closing --- line, leading blank lines trimmed.
func parseBlogFile(path string) (*blogPost, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := string(b)
	if !strings.HasPrefix(text, "---\n") {
		return nil, fmt.Errorf("%s: missing frontmatter", path)
	}
	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return nil, fmt.Errorf("%s: unterminated frontmatter", path)
	}
	front := rest[:end]
	body := strings.TrimLeft(rest[end+len("\n---\n"):], "\n")

	post := &blogPost{Author: "Ruqqi Academy", ReadMinutes: 5}
	for _, line := range strings.Split(front, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("%s: bad frontmatter line %q", path, line)
		}
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"`)
		switch strings.TrimSpace(key) {
		case "title":
			post.Title = value
		case "slug":
			post.Slug = value
		case "date":
			d, err := time.Parse("2006-01-02", value)
			if err != nil {
				return nil, fmt.Errorf("%s: bad date %q: %w", path, value, err)
			}
			post.Date = d.UTC()
		case "category":
			post.Category = value
		case "excerpt":
			post.Excerpt = value
		case "readMinutes":
			n, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("%s: bad readMinutes %q: %w", path, value, err)
			}
			post.ReadMinutes = n
		case "author":
			post.Author = value
		}
	}
	if post.Slug == "" || post.Title == "" || post.Category == "" {
		return nil, fmt.Errorf("%s: frontmatter is missing slug, title or category", path)
	}
	if post.Date.IsZero() {
		return nil, fmt.Errorf("%s: frontmatter is missing date", path)
	}
	post.Body = body
	return post, nil
}

// loadBlogPosts reads every *.md file in content/blog/, in filename
// order.
func loadBlogPosts(root string) ([]*blogPost, error) {
	entries, err := os.ReadDir(filepath.Join(root, "content", "blog"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	posts := []*blogPost{}
	for _, name := range names {
		post, err := parseBlogFile(filepath.Join(root, "content", "blog", name))
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

// ---------------------------------------------------------------------------
// Upsert helpers
// ---------------------------------------------------------------------------

// upsert runs an INSERT ... ON CONFLICT ... DO UPDATE ... WHERE <changed>
// ... RETURNING id, (xmax = 0) query and reports "created", "updated" or
// "unchanged" (no row returned means the WHERE clause found nothing
// different). The query must return exactly (id, inserted).
func upsert(ctx context.Context, tx pgx.Tx, query string, args ...any) (string, string, error) {
	var id string
	var inserted bool
	err := tx.QueryRow(ctx, query, args...).Scan(&id, &inserted)
	if err == pgx.ErrNoRows {
		return "", "unchanged", nil
	}
	if err != nil {
		return "", "", err
	}
	if inserted {
		return id, "created", nil
	}
	return id, "updated", nil
}

// ---------------------------------------------------------------------------
// Import
// ---------------------------------------------------------------------------

func main() {
	log.SetFlags(0)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	root, err := findRepoRoot()
	if err != nil {
		log.Fatalf("repo root: %v", err)
	}
	fmt.Printf("import: repo root %s\n", root)

	posts, err := loadBlogPosts(root)
	if err != nil {
		log.Fatalf("load blog posts: %v", err)
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping: %v", err)
	}

	counts, err := runImport(ctx, pool, posts)
	if err != nil {
		log.Fatalf("import: %v", err)
	}
	counts.print()
	fmt.Println("import complete")
}

func runImport(ctx context.Context, pool *pgxpool.Pool, posts []*blogPost) (*importCounts, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	counts := &importCounts{}

	// --- Blog posts: upsert by slug; status is never touched, so a
	// post unpublished by an admin stays unpublished. published_at
	// follows the frontmatter date on insert; on update it follows
	// the date too (the file is the authoring format — an edit to
	// the date is an edit to the post).
	for _, p := range posts {
		_, outcome, err := upsert(ctx, tx, `
			INSERT INTO blog_posts (slug, title, excerpt, body, category, author, status, published_at, read_minutes)
			VALUES ($1, $2, $3, $4, $5, $6, 'published', $7, $8)
			ON CONFLICT (slug) DO UPDATE SET
				title = EXCLUDED.title,
				excerpt = EXCLUDED.excerpt,
				body = EXCLUDED.body,
				category = EXCLUDED.category,
				author = EXCLUDED.author,
				published_at = EXCLUDED.published_at,
				read_minutes = EXCLUDED.read_minutes
			WHERE blog_posts.title IS DISTINCT FROM EXCLUDED.title
			   OR blog_posts.excerpt IS DISTINCT FROM EXCLUDED.excerpt
			   OR blog_posts.body IS DISTINCT FROM EXCLUDED.body
			   OR blog_posts.category IS DISTINCT FROM EXCLUDED.category
			   OR blog_posts.author IS DISTINCT FROM EXCLUDED.author
			   OR blog_posts.published_at IS DISTINCT FROM EXCLUDED.published_at
			   OR blog_posts.read_minutes IS DISTINCT FROM EXCLUDED.read_minutes
			RETURNING id, (xmax = 0)`,
			p.Slug, p.Title, p.Excerpt, p.Body, p.Category, p.Author, p.Date, p.ReadMinutes)
		if err != nil {
			return nil, fmt.Errorf("blog post %s: %w", p.Slug, err)
		}
		counts.BlogPosts.add(outcome)
	}

	// --- Marketing pages: seed from the transcribed live copy
	// (seed_pages.go). Upsert by slug; an admin-edited title/blocks
	// is overwritten only when it differs from the transcribed copy
	// — the live site is the source of truth until Phase 6 cutover,
	// when the service becomes it.
	for _, page := range seedPages {
		blocksJSON, err := json.Marshal(page.Blocks)
		if err != nil {
			return nil, fmt.Errorf("site page %s: marshal blocks: %w", page.Slug, err)
		}
		_, outcome, err := upsert(ctx, tx, `
			INSERT INTO site_pages (slug, title, blocks)
			VALUES ($1, $2, $3::jsonb)
			ON CONFLICT (slug) DO UPDATE SET
				title = EXCLUDED.title,
				blocks = EXCLUDED.blocks
			WHERE site_pages.title IS DISTINCT FROM EXCLUDED.title
			   OR site_pages.blocks IS DISTINCT FROM EXCLUDED.blocks
			RETURNING id, (xmax = 0)`,
			page.Slug, page.Title, string(blocksJSON))
		if err != nil {
			return nil, fmt.Errorf("site page %s: %w", page.Slug, err)
		}
		counts.SitePages.add(outcome)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return counts, nil
}
