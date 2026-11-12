// Package main is the Ruqqi Academy catalogue service (Phase 2).
//
// It owns programmes, modules (courses), lessons, documents and
// pathways, per REBUILD-BACKEND-PLAN.md §4.3 and
// docs/REBUILD-DATABASE-SCHEMA.md §2. The gateway forwards the full
// path (/api/v1/catalogue/...), so routes are registered with that
// prefix. Direct local access uses the same paths on the service port
// (default 8082).
//
// This file holds the API types. JSON shapes match docs/api/catalogue.yaml.
// Money is NUMERIC(10,2) in the database and float64 in JSON (major
// units); the store converts exactly via a 2-decimal string round-trip,
// never via binary float arithmetic on the stored value.
package main

import "time"

// Video is one entry of a lesson's videos JSONB array.
type Video struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Programme is one row of the programmes table, plus computed counts.
// ModuleCount is the number of courses in the programme and
// SessionCount the number of lessons across those courses. Public
// reads count published rows only; admin reads count all rows.
type Programme struct {
	ID           string    `json:"id"`
	Slug         string    `json:"slug"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Price        float64   `json:"price"`
	Published    bool      `json:"published"`
	Ordering     int       `json:"ordering"`
	ModuleCount  int       `json:"module_count"`
	SessionCount int       `json:"session_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CapstoneSummary is the programme page's capstone summary (spec
// decision, Phase 2): the last module by ordering, with its
// title/description and lesson count. Milestone data is Phase 3 —
// there is no milestone count in this shape yet.
type CapstoneSummary struct {
	CourseID    string `json:"course_id"`
	Code        string `json:"code"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	LessonCount int    `json:"lesson_count"`
}

// ProgrammeDetail is the GET /programmes/{slug} response: the programme
// fields, the module list (each course with its lesson_count) and the
// capstone summary. Capstone is nil when the programme has no modules.
type ProgrammeDetail struct {
	Programme
	Modules  []Course         `json:"modules"`
	Capstone *CapstoneSummary `json:"capstone"`
}

// ProgressSummary is the inline progress summary for an enrolled user
// on a course (completed/total sessions, percent). It is nil until
// Phase 3 (learning service owns progress); the field exists now so
// the shape is stable, and handlers must leave it nil.
type ProgressSummary struct {
	Completed int     `json:"completed"`
	Total     int     `json:"total"`
	Percent   float64 `json:"percent"`
}

// Course is one row of the courses table (a module inside a programme),
// plus its computed lesson count. Public reads count published lessons
// only; admin reads count all lessons.
type Course struct {
	ID              string           `json:"id"`
	ProgrammeID     string           `json:"programme_id"`
	Code            string           `json:"code"`
	Slug            string           `json:"slug"`
	Title           string           `json:"title"`
	Description     string           `json:"description"`
	Topics          string           `json:"topics"`
	Semester        int              `json:"semester"`
	Block           int              `json:"block"`
	Slot            string           `json:"slot"`
	Ordering        int              `json:"ordering"`
	Published       bool             `json:"published"`
	LessonCount     int              `json:"lesson_count"`
	ProgressSummary *ProgressSummary `json:"progress_summary"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

// Lesson is one row of the lessons table. Videos is never nil in JSON
// (empty array when the lesson has no videos).
type Lesson struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"course_id"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Videos    []Video   `json:"videos"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
}

// LessonRef is a lesson's metadata WITHOUT its body, for
// service-to-service lookups (the learning service validates lesson
// ids and builds resume pointers from it). CourseSlug /
// ProgrammeSlug are resolved from the lesson's course/programme.
type LessonRef struct {
	ID            string `json:"id"`
	CourseID      string `json:"course_id"`
	CourseSlug    string `json:"course_slug"`
	ProgrammeID   string `json:"programme_id"`
	ProgrammeSlug string `json:"programme_slug"`
	Number        int    `json:"number"`
	Title         string `json:"title"`
	Published     bool   `json:"published"`
}

// CourseDocument is one row of the course_documents table. Kind is one
// of overview, quizzes, project, exam, appendices.
type CourseDocument struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"course_id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Ordering  int       `json:"ordering"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
}

// ProgrammeDocument is one row of the programme_documents table (the
// six programme docs, e.g. master-plan, study-calendar).
type ProgrammeDocument struct {
	ID          string    `json:"id"`
	ProgrammeID string    `json:"programme_id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	Ordering    int       `json:"ordering"`
	Published   bool      `json:"published"`
	CreatedAt   time.Time `json:"created_at"`
}

// Pathway is one row of the pathways table.
type Pathway struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	School    string    `json:"school"`
	Title     string    `json:"title"`
	Overview  string    `json:"overview"`
	Outcomes  []string  `json:"outcomes"`
	Published bool      `json:"published"`
	Ordering  int       `json:"ordering"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SearchResults is the grouped GET /search response. Groups are
// ordered by ordering/number within each group (no relevance ranking
// in Phase 2 — see Store.Search). Articles is always an empty array in
// Phase 2: blog-article hits belong to the content service (Phase 5);
// the catalogue must never read blog rows directly.
type SearchResults struct {
	Query      string      `json:"query"`
	Programmes []Programme `json:"programmes"`
	Courses    []Course    `json:"courses"`
	Lessons    []Lesson    `json:"lessons"`
	Pathways   []Pathway   `json:"pathways"`
	Articles   []any       `json:"articles"`
}

// --- Write inputs ---
//
// Input structs mirror the OpenAPI input schemas. Plain fields are
// required; pointer fields are optional: on create a nil optional
// takes its default (see each field), on update nil leaves the stored
// value unchanged. Handlers validate required fields before calling
// the store; the store never invents a slug, code or title.

// ProgrammeInput is the write shape for a programme.
type ProgrammeInput struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	Published   *bool    `json:"published,omitempty"`
	Ordering    *int     `json:"ordering,omitempty"`
}

// CourseInput is the write shape for a module (course).
type CourseInput struct {
	ProgrammeID string  `json:"programme_id"`
	Code        string  `json:"code"`
	Slug        string  `json:"slug"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	Topics      *string `json:"topics,omitempty"`
	Semester    *int    `json:"semester,omitempty"`
	Block       *int    `json:"block,omitempty"`
	Slot        *string `json:"slot,omitempty"`
	Ordering    *int    `json:"ordering,omitempty"`
	Published   *bool   `json:"published,omitempty"`
}

// LessonInput is the write shape for a lesson. Videos nil means
// "unchanged" on update and "[]" on create; a non-nil (even empty)
// slice replaces the stored videos.
type LessonInput struct {
	Number    int     `json:"number"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	Videos    []Video `json:"videos,omitempty"`
	Published *bool   `json:"published,omitempty"`
}

// DocumentInput is the write shape for a course document. CourseID is
// set by the handler from the URL on create; ProgrammeID/Slug are
// present for programme documents, which have NO write route in
// Phase 2 (see Store.UpdateDocumentByID) — the fields exist so the
// shape stays stable when that route lands.
type DocumentInput struct {
	Kind        *string `json:"kind,omitempty"`
	Title       string  `json:"title"`
	Body        string  `json:"body"`
	Ordering    *int    `json:"ordering,omitempty"`
	Published   *bool   `json:"published,omitempty"`
	CourseID    *string `json:"course_id,omitempty"`
	ProgrammeID *string `json:"programme_id,omitempty"`
	Slug        *string `json:"slug,omitempty"`
}
