// Command import loads the real catalogue content from the repo's files
// into the catalogue database, idempotently.
//
// Usage (from services/catalogue, or from the repo root):
//
//	DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_catalogue_dev go run ./cmd/import
//
// The repo root is found by walking up from the working directory (then
// from the executable) until src/data/curriculum.json is found; set
// REPO_ROOT to point at it explicitly instead.
//
// Sources (behaviour copied from prisma/seed.mjs — the authoritative
// import reference — plus the programme documents and pathways, which
// the seed does not cover):
//
//   - Programme: exactly one row, slug go-backend-development, insert-only.
//     An existing programme row (e.g. an admin-edited title or price) is
//     never touched.
//   - Courses (12): src/data/curriculum.json courses[], in file order.
//   - Lessons (288): content/courses/<CODE>/session-<NN>.md per session
//     (empty body when the file is missing, as in the seed); videos from
//     src/data/videos.json.
//   - Course documents (60): the seed's DOC_DEFS kinds, body from
//     content/courses/<CODE>/<file>; a kind is skipped when its file
//     does not exist.
//   - Programme documents (6): src/lib/catalogue.ts PROGRAMME_DOCS map,
//     files in content/programme/.
//   - Pathways (15): the pathways table in pathways.go, transcribed from
//     src/lib/pathways.ts.
//
// Upserts use the natural keys — programmes(slug), courses(code),
// lessons(course_id, number), course_documents(course_id, kind),
// programme_documents(programme_id, slug), pathways(slug) — and update
// only the file-derived columns when they differ. Published flags are
// never touched (a row unpublished by an admin stays unpublished) and
// rows are never deleted. The whole import runs in one transaction: any
// error fails the run and rolls everything back. A second run reports
// 0 created and 0 updated everywhere.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// Source-file shapes (prisma/seed.mjs behaviour)
// ---------------------------------------------------------------------------

type curriculumFile struct {
	Courses []courseMeta `json:"courses"`
}

type courseMeta struct {
	Code        string `json:"code"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Topics      string `json:"topics"`
	Semester    int    `json:"semester"`
	Block       int    `json:"block"`
	Slot        string `json:"slot"`
	Sessions    []struct {
		No    int    `json:"no"`
		Title string `json:"title"`
	} `json:"sessions"`
}

// docDef is one of the seed's DOC_DEFS: file -> kind, title, ordering.
type docDef struct {
	File     string
	Kind     string
	Title    string
	Ordering int
}

var courseDocDefs = []docDef{
	{File: "overview.md", Kind: "overview", Title: "Course overview", Ordering: 0},
	{File: "quizzes.md", Kind: "quizzes", Title: "Checkpoint quizzes", Ordering: 1},
	{File: "project.md", Kind: "project", Title: "Course project", Ordering: 2},
	{File: "exam.md", Kind: "exam", Title: "Final exam & marking scheme", Ordering: 3},
	{File: "appendices.md", Kind: "appendices", Title: "Appendices & exercise solutions", Ordering: 4},
}

// programmeDocDef is one entry of the PROGRAMME_DOCS map in
// src/lib/catalogue.ts, in map order.
type programmeDocDef struct {
	Slug     string
	Title    string
	File     string
	Ordering int
}

var programmeDocDefs = []programmeDocDef{
	{Slug: "master-plan", Title: "Master Plan", File: "master-plan.md", Ordering: 0},
	{Slug: "outlines", Title: "Course Outlines", File: "outlines.md", Ordering: 1},
	{Slug: "study-calendar", Title: "Study Calendar", File: "study-calendar.md", Ordering: 2},
	{Slug: "capstone-brief", Title: "Capstone Brief", File: "capstone-brief.md", Ordering: 3},
	{Slug: "video-index", Title: "Video Index", File: "video-index.md", Ordering: 4},
	{Slug: "readme", Title: "Programme README", File: "readme.md", Ordering: 5},
}

const (
	programmeSlug        = "go-backend-development"
	programmeTitle       = "Go Backend Development"
	programmeDescription = "The flagship programme: a complete six-month curriculum that takes experienced developers to production-ready Go backend engineering, across twelve modules from language fundamentals to observability and reliability."
	programmeOrdering    = 1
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
	Programmes         tableCounts
	Courses            tableCounts
	Lessons            tableCounts
	CourseDocuments    tableCounts
	ProgrammeDocuments tableCounts
	Pathways           tableCounts
}

func (c *importCounts) print() {
	fmt.Printf("programmes:         %d created, %d updated, %d unchanged\n", c.Programmes.Created, c.Programmes.Updated, c.Programmes.Unchanged)
	fmt.Printf("courses:            %d created, %d updated, %d unchanged\n", c.Courses.Created, c.Courses.Updated, c.Courses.Unchanged)
	fmt.Printf("lessons:            %d created, %d updated, %d unchanged\n", c.Lessons.Created, c.Lessons.Updated, c.Lessons.Unchanged)
	fmt.Printf("course_documents:   %d created, %d updated, %d unchanged\n", c.CourseDocuments.Created, c.CourseDocuments.Updated, c.CourseDocuments.Unchanged)
	fmt.Printf("programme_documents: %d created, %d updated, %d unchanged\n", c.ProgrammeDocuments.Created, c.ProgrammeDocuments.Updated, c.ProgrammeDocuments.Unchanged)
	fmt.Printf("pathways:           %d created, %d updated, %d unchanged\n", c.Pathways.Created, c.Pathways.Updated, c.Pathways.Unchanged)
}

// ---------------------------------------------------------------------------
// Repo root
// ---------------------------------------------------------------------------

// findRepoRoot walks up from start (then from the executable) looking for
// src/data/curriculum.json. REPO_ROOT overrides the search.
func findRepoRoot() (string, error) {
	if root := os.Getenv("REPO_ROOT"); root != "" {
		if _, err := os.Stat(filepath.Join(root, "src", "data", "curriculum.json")); err != nil {
			return "", fmt.Errorf("REPO_ROOT %q has no src/data/curriculum.json: %w", root, err)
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
			if _, err := os.Stat(filepath.Join(dir, "src", "data", "curriculum.json")); err == nil {
				return dir, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
	return "", fmt.Errorf("could not find repo root (no src/data/curriculum.json above the working directory); set REPO_ROOT")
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

	curriculum, videos, err := loadSources(root)
	if err != nil {
		log.Fatalf("load sources: %v", err)
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping: %v", err)
	}

	counts, err := runImport(ctx, pool, root, curriculum, videos)
	if err != nil {
		log.Fatalf("import: %v", err)
	}
	counts.print()
	fmt.Println("import complete")
}

// loadSources reads curriculum.json and videos.json.
func loadSources(root string) (*curriculumFile, map[string]map[string][]json.RawMessage, error) {
	curriculumBytes, err := os.ReadFile(filepath.Join(root, "src", "data", "curriculum.json"))
	if err != nil {
		return nil, nil, fmt.Errorf("read curriculum.json: %w", err)
	}
	var curriculum curriculumFile
	if err := json.Unmarshal(curriculumBytes, &curriculum); err != nil {
		return nil, nil, fmt.Errorf("parse curriculum.json: %w", err)
	}
	videosBytes, err := os.ReadFile(filepath.Join(root, "src", "data", "videos.json"))
	if err != nil {
		return nil, nil, fmt.Errorf("read videos.json: %w", err)
	}
	var videos map[string]map[string][]json.RawMessage
	if err := json.Unmarshal(videosBytes, &videos); err != nil {
		return nil, nil, fmt.Errorf("parse videos.json: %w", err)
	}
	return &curriculum, videos, nil
}

// readFileOrEmpty returns the file's content, or "" when it does not exist
// (the seed's rule for lesson bodies). Other read errors fail.
func readFileOrEmpty(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(b), nil
}

func runImport(ctx context.Context, pool *pgxpool.Pool, root string, curriculum *curriculumFile, videos map[string]map[string][]json.RawMessage) (*importCounts, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	counts := &importCounts{}

	// --- Programme: insert-only (never touch an existing row). ---
	programmeID, err := importProgramme(ctx, tx, &counts.Programmes)
	if err != nil {
		return nil, fmt.Errorf("programme: %w", err)
	}

	// --- Courses, lessons, course documents. ---
	for i, meta := range curriculum.Courses {
		ordering := i + 1
		slot := meta.Slot
		if slot == "" {
			slot = "A"
		}
		courseID, outcome, err := upsert(ctx, tx, `
			INSERT INTO courses (programme_id, code, slug, title, description, topics, semester, block, slot, ordering, published)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, TRUE)
			ON CONFLICT (code) DO UPDATE SET
				programme_id = EXCLUDED.programme_id,
				slug = EXCLUDED.slug,
				title = EXCLUDED.title,
				description = EXCLUDED.description,
				topics = EXCLUDED.topics,
				semester = EXCLUDED.semester,
				block = EXCLUDED.block,
				slot = EXCLUDED.slot,
				ordering = EXCLUDED.ordering
			WHERE courses.programme_id IS DISTINCT FROM EXCLUDED.programme_id
			   OR courses.slug IS DISTINCT FROM EXCLUDED.slug
			   OR courses.title IS DISTINCT FROM EXCLUDED.title
			   OR courses.description IS DISTINCT FROM EXCLUDED.description
			   OR courses.topics IS DISTINCT FROM EXCLUDED.topics
			   OR courses.semester IS DISTINCT FROM EXCLUDED.semester
			   OR courses.block IS DISTINCT FROM EXCLUDED.block
			   OR courses.slot IS DISTINCT FROM EXCLUDED.slot
			   OR courses.ordering IS DISTINCT FROM EXCLUDED.ordering
			RETURNING id, (xmax = 0)`,
			programmeID, meta.Code, strings.ToLower(meta.Code), meta.Title, meta.Description, meta.Topics, meta.Semester, meta.Block, slot, ordering)
		if err != nil {
			return nil, fmt.Errorf("course %s: %w", meta.Code, err)
		}
		if outcome == "unchanged" {
			// The upsert returns no row when nothing changed, so the id
			// must be looked up by natural key for the lessons/documents below.
			if err := tx.QueryRow(ctx, `SELECT id FROM courses WHERE code = $1`, meta.Code).Scan(&courseID); err != nil {
				return nil, fmt.Errorf("course %s: lookup id: %w", meta.Code, err)
			}
		}
		counts.Courses.add(outcome)

		for _, s := range meta.Sessions {
			body, err := readFileOrEmpty(filepath.Join(root, "content", "courses", meta.Code, fmt.Sprintf("session-%02d.md", s.No)))
			if err != nil {
				return nil, fmt.Errorf("course %s lesson %d: %w", meta.Code, s.No, err)
			}
			lessonVideos := []json.RawMessage{}
			if byCourse, ok := videos[meta.Code]; ok {
				if v, ok := byCourse[fmt.Sprintf("%d", s.No)]; ok {
					lessonVideos = v
				}
			}
			videosJSON, err := json.Marshal(lessonVideos)
			if err != nil {
				return nil, fmt.Errorf("course %s lesson %d: marshal videos: %w", meta.Code, s.No, err)
			}
			_, outcome, err := upsert(ctx, tx, `
				INSERT INTO lessons (course_id, number, title, body, videos, published)
				VALUES ($1, $2, $3, $4, $5::jsonb, TRUE)
				ON CONFLICT (course_id, number) DO UPDATE SET
					title = EXCLUDED.title,
					body = EXCLUDED.body,
					videos = EXCLUDED.videos
				WHERE lessons.title IS DISTINCT FROM EXCLUDED.title
				   OR lessons.body IS DISTINCT FROM EXCLUDED.body
				   OR lessons.videos IS DISTINCT FROM EXCLUDED.videos
				RETURNING id, (xmax = 0)`,
				courseID, s.No, s.Title, body, string(videosJSON))
			if err != nil {
				return nil, fmt.Errorf("course %s lesson %d: %w", meta.Code, s.No, err)
			}
			counts.Lessons.add(outcome)
		}

		for _, def := range courseDocDefs {
			docPath := filepath.Join(root, "content", "courses", meta.Code, def.File)
			bodyBytes, err := os.ReadFile(docPath)
			if err != nil {
				if os.IsNotExist(err) {
					continue // skip a kind whose file does not exist (seed rule)
				}
				return nil, fmt.Errorf("course %s document %s: %w", meta.Code, def.Kind, err)
			}
			_, outcome, err := upsert(ctx, tx, `
				INSERT INTO course_documents (course_id, kind, title, body, ordering, published)
				VALUES ($1, $2, $3, $4, $5, TRUE)
				ON CONFLICT (course_id, kind) DO UPDATE SET
					title = EXCLUDED.title,
					body = EXCLUDED.body,
					ordering = EXCLUDED.ordering
				WHERE course_documents.title IS DISTINCT FROM EXCLUDED.title
				   OR course_documents.body IS DISTINCT FROM EXCLUDED.body
				   OR course_documents.ordering IS DISTINCT FROM EXCLUDED.ordering
				RETURNING id, (xmax = 0)`,
				courseID, def.Kind, def.Title, string(bodyBytes), def.Ordering)
			if err != nil {
				return nil, fmt.Errorf("course %s document %s: %w", meta.Code, def.Kind, err)
			}
			counts.CourseDocuments.add(outcome)
		}
	}

	// --- Programme documents. ---
	for _, def := range programmeDocDefs {
		bodyBytes, err := os.ReadFile(filepath.Join(root, "content", "programme", def.File))
		if err != nil {
			return nil, fmt.Errorf("programme document %s: %w", def.Slug, err)
		}
		_, outcome, err := upsert(ctx, tx, `
			INSERT INTO programme_documents (programme_id, slug, title, body, ordering, published)
			VALUES ($1, $2, $3, $4, $5, TRUE)
			ON CONFLICT (programme_id, slug) DO UPDATE SET
				title = EXCLUDED.title,
				body = EXCLUDED.body,
				ordering = EXCLUDED.ordering
			WHERE programme_documents.title IS DISTINCT FROM EXCLUDED.title
			   OR programme_documents.body IS DISTINCT FROM EXCLUDED.body
			   OR programme_documents.ordering IS DISTINCT FROM EXCLUDED.ordering
			RETURNING id, (xmax = 0)`,
			programmeID, def.Slug, def.Title, string(bodyBytes), def.Ordering)
		if err != nil {
			return nil, fmt.Errorf("programme document %s: %w", def.Slug, err)
		}
		counts.ProgrammeDocuments.add(outcome)
	}

	// --- Pathways (transcribed from src/lib/pathways.ts; see pathways.go). ---
	for i, p := range pathways {
		outcomesJSON, err := json.Marshal(p.Outcomes)
		if err != nil {
			return nil, fmt.Errorf("pathway %s: marshal outcomes: %w", p.Slug, err)
		}
		_, outcome, err := upsert(ctx, tx, `
			INSERT INTO pathways (slug, school, title, overview, outcomes, published, ordering)
			VALUES ($1, $2, $3, $4, $5::jsonb, TRUE, $6)
			ON CONFLICT (slug) DO UPDATE SET
				school = EXCLUDED.school,
				title = EXCLUDED.title,
				overview = EXCLUDED.overview,
				outcomes = EXCLUDED.outcomes,
				ordering = EXCLUDED.ordering
			WHERE pathways.school IS DISTINCT FROM EXCLUDED.school
			   OR pathways.title IS DISTINCT FROM EXCLUDED.title
			   OR pathways.overview IS DISTINCT FROM EXCLUDED.overview
			   OR pathways.outcomes IS DISTINCT FROM EXCLUDED.outcomes
			   OR pathways.ordering IS DISTINCT FROM EXCLUDED.ordering
			RETURNING id, (xmax = 0)`,
			p.Slug, p.School, p.Title, p.Overview, string(outcomesJSON), i)
		if err != nil {
			return nil, fmt.Errorf("pathway %s: %w", p.Slug, err)
		}
		counts.Pathways.add(outcome)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return counts, nil
}

// importProgramme inserts the flagship programme only when its slug is
// absent; an existing row is never touched (insert-missing-only, as in
// the seed). Returns the programme id.
func importProgramme(ctx context.Context, tx pgx.Tx, counts *tableCounts) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO programmes (slug, title, description, price, published, ordering)
		VALUES ($1, $2, $3, 0, TRUE, $4)
		ON CONFLICT (slug) DO NOTHING
		RETURNING id`,
		programmeSlug, programmeTitle, programmeDescription, programmeOrdering).Scan(&id)
	if err == nil {
		counts.add("created")
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return "", err
	}
	if err := tx.QueryRow(ctx, `SELECT id FROM programmes WHERE slug = $1`, programmeSlug).Scan(&id); err != nil {
		return "", err
	}
	counts.add("unchanged")
	return id, nil
}
