package main

import (
	"context"
	"errors"
)

// Sentinel errors. Handlers map these to the API error envelope; the
// store never writes HTTP responses.
var (
	ErrNotFound = errors.New("catalogue: not found")
	ErrConflict = errors.New("catalogue: conflict")
)

// Delete semantics (decided Phase 2, per docs/REBUILD-DATABASE-SCHEMA.md
// §0: "catalogue rows are unpublished, never deleted"):
// DeleteProgramme, DeleteCourse, DeleteLesson and DeleteDocumentByID do
// NOT hard-delete. Each sets published=false on the row and returns the
// row (HTTP 200). History stays intact; the row disappears from public
// reads because those filter published=true. There is no hard-delete
// method on this interface — if one is ever needed it is a new,
// explicitly reviewed addition, not a flag on these methods.

// Events: the plan (§4.3) names programme.updated and lesson.published
// as catalogue events, but the catalogue schema (migration 000001) has
// NO outbox table, and this interface must not invent tables. The pgx
// implementation therefore LOGS those events (structured log lines
// with type/aggregate/aggregate_id) instead of writing outbox rows.
// A catalogue outbox table + relay is a schema decision for a later
// phase (Phase 5, with the platform service); until then, consumers
// cannot subscribe to catalogue events.

// Store is the catalogue service's data layer.
//
// Visibility rules (enforced here, not only in handlers):
//   - "Public" getters (ListProgrammes, GetProgrammeBySlug,
//     GetCourseBySlug, GetLesson, GetProgrammeDocument,
//     GetCourseDocument, ListPathways, GetPathwayBySlug, Search) return
//     published rows only. A row that exists but is unpublished reads
//     as ErrNotFound to a public caller.
//   - "Admin" getters (GetProgrammeBySlugAdmin, GetCourseBySlugAdmin)
//     return the row regardless of published, for staff tooling.
//   - GetLesson returns the row regardless of published: lesson
//     visibility also depends on enrolment/preview rules the handler
//     enforces (plan §4.3), so the handler — not the store — decides
//     whether this caller may see it. GetLessonBySlug-style lookups go
//     through GetCourseBySlug first, then GetLesson(courseID, number).
//   - GetProgrammeByID / GetCourseByID / GetCourseDocumentByID return
//     the row regardless of published; they exist so handlers can load
//     a resource to check a programme-scoped grant before acting on it.
//
// Pagination: cursor is opaque ("" = first page); limit is clamped to
// 1..100 by the implementation (default 20). List methods return the
// next cursor, or "" when there is no further page. The cursor codec
// lives in pagination.go: base64url("<ordering>|<id>") — see that file
// for the scheme. A malformed cursor is treated as the first page
// (same convention as the identity service).
//
// Counts: Programme.ModuleCount/SessionCount and Course.LessonCount
// count published rows for public reads and all rows for admin reads.
// ProgressSummary is always nil in Phase 2 (learning owns progress).
type Store interface {
	// Programmes.
	// ListProgrammes lists published programmes ordered by ordering.
	ListProgrammes(ctx context.Context, cursor string, limit int) ([]*Programme, string, error)
	// GetProgrammeBySlug returns the programme detail (programme +
	// modules[] with lesson counts + capstone summary) for a published
	// programme.
	GetProgrammeBySlug(ctx context.Context, slug string) (*ProgrammeDetail, error)
	// GetProgrammeBySlugAdmin is GetProgrammeBySlug without the
	// published filter (counts include unpublished rows).
	GetProgrammeBySlugAdmin(ctx context.Context, slug string) (*ProgrammeDetail, error)
	// GetProgrammeByID loads a programme by id (any published state).
	GetProgrammeByID(ctx context.Context, id string) (*Programme, error)
	// CreateProgramme inserts a programme. Nil optionals take defaults:
	// description "", price 0, published true, ordering 0.
	CreateProgramme(ctx context.Context, in ProgrammeInput) (*Programme, error)
	// UpdateProgramme applies non-nil input fields. Slug and title are
	// required in the input (full-replace for those two); other nil
	// fields leave the stored value unchanged.
	UpdateProgramme(ctx context.Context, id string, in ProgrammeInput) (*Programme, error)
	// DeleteProgramme UNPUBLISHES the programme (published=false) and
	// returns it. It never hard-deletes.
	DeleteProgramme(ctx context.Context, id string) (*Programme, error)
	// SetProgrammePublished sets the published flag and returns the row.
	SetProgrammePublished(ctx context.Context, id string, published bool) (*Programme, error)

	// Courses (modules inside a programme).
	// ListCoursesByProgramme lists a programme's courses ordered by
	// ordering. publishedOnly=false is the admin view (all rows);
	// true is the public view (published rows only).
	ListCoursesByProgramme(ctx context.Context, programmeID, cursor string, limit int, publishedOnly bool) ([]*Course, string, error)
	// GetCourseBySlug returns a published course by slug.
	GetCourseBySlug(ctx context.Context, slug string) (*Course, error)
	// GetCourseBySlugAdmin is GetCourseBySlug without the published filter.
	GetCourseBySlugAdmin(ctx context.Context, slug string) (*Course, error)
	// GetCourseByID loads a course by id (any published state).
	GetCourseByID(ctx context.Context, id string) (*Course, error)
	// CreateCourse inserts a module. Nil optionals take defaults:
	// description "", topics "", semester 1, block 1, slot "A",
	// ordering 0, published true.
	CreateCourse(ctx context.Context, in CourseInput) (*Course, error)
	// UpdateCourse applies non-nil input fields. ProgrammeID, code,
	// slug and title are required in the input; other nil fields leave
	// the stored value unchanged.
	UpdateCourse(ctx context.Context, id string, in CourseInput) (*Course, error)
	// DeleteCourse UNPUBLISHES the course (published=false) and returns
	// it. It never hard-deletes.
	DeleteCourse(ctx context.Context, id string) (*Course, error)
	// SetCoursePublished sets the published flag and returns the row.
	SetCoursePublished(ctx context.Context, id string, published bool) (*Course, error)

	// Lessons.
	// GetLesson returns a lesson by course id + number, regardless of
	// published (the handler enforces enrolment/preview visibility).
	GetLesson(ctx context.Context, courseID string, number int) (*Lesson, error)
	// CreateLesson inserts a lesson. Videos nil becomes []. Published
	// nil defaults to true. A lesson created published logs a
	// lesson.published event (see the Events note above).
	CreateLesson(ctx context.Context, courseID string, in LessonInput) (*Lesson, error)
	// UpdateLesson applies the input: number/title/body are set as
	// given, videos replaced only when non-nil, published only when
	// non-nil.
	UpdateLesson(ctx context.Context, courseID string, number int, in LessonInput) (*Lesson, error)
	// DeleteLesson UNPUBLISHES the lesson (published=false) and returns
	// it. It never hard-deletes.
	DeleteLesson(ctx context.Context, courseID string, number int) (*Lesson, error)
	// SetLessonPublished sets the published flag and returns the row.
	// Setting published=true logs a lesson.published event.
	SetLessonPublished(ctx context.Context, courseID string, number int, published bool) (*Lesson, error)
	// GetLessonByID returns a lesson's metadata (no body) by lesson
	// id, regardless of published — the caller (learning service)
	// enforces enrolment/visibility itself. Returns ErrNotFound when
	// no lesson has that id.
	GetLessonByID(ctx context.Context, id string) (*LessonRef, error)
	// ListProgrammeLessons lists a programme's lessons as metadata
	// (no bodies), ordered by course ordering then lesson number.
	// Returns all lessons regardless of published.
	ListProgrammeLessons(ctx context.Context, programmeID string) ([]*LessonRef, error)

	// Documents.
	// GetCourseDocument returns a published course document by course
	// id + kind (overview, quizzes, project, exam, appendices).
	GetCourseDocument(ctx context.Context, courseID, kind string) (*CourseDocument, error)
	// GetCourseDocumentByID loads a course document by id (any
	// published state), for grant checks on PUT/DELETE /documents/{id}.
	GetCourseDocumentByID(ctx context.Context, id string) (*CourseDocument, error)
	// CreateCourseDocument inserts a course document for the course.
	// Kind nil defaults to "overview". Published nil defaults to true.
	CreateCourseDocument(ctx context.Context, courseID string, in DocumentInput) (*CourseDocument, error)
	// UpdateDocumentByID updates a COURSE document (PUT /documents/{id}
	// in the spec returns a CourseDocument). Programme documents have
	// NO update route in Phase 2 — this method returns ErrNotFound for
	// a programme-document id. Non-nil input fields are applied.
	UpdateDocumentByID(ctx context.Context, id string, in DocumentInput) (*CourseDocument, error)
	// DeleteDocumentByID UNPUBLISHES a course document
	// (published=false) and returns it. It never hard-deletes, and
	// programme documents have no delete route in Phase 2.
	DeleteDocumentByID(ctx context.Context, id string) (*CourseDocument, error)
	// GetProgrammeDocument returns a published programme document by
	// programme id + slug.
	GetProgrammeDocument(ctx context.Context, programmeID, slug string) (*ProgrammeDocument, error)

	// Pathways.
	// ListPathways lists published pathways ordered by ordering.
	ListPathways(ctx context.Context, cursor string, limit int) ([]*Pathway, string, error)
	// GetPathwayBySlug returns a published pathway by slug.
	GetPathwayBySlug(ctx context.Context, slug string) (*Pathway, error)

	// Search runs a title search across published programmes, courses,
	// lessons and pathways. q is matched case-insensitively (ILIKE)
	// against titles; LIKE wildcards in q are escaped. Results are
	// grouped (never interleaved) and ordered by ordering/number within
	// each group — there is no relevance ranking in Phase 2. limit
	// caps EACH group (default 20, max 100). Articles is always an
	// empty slice (content service owns articles, Phase 5).
	Search(ctx context.Context, q string, limit int) (*SearchResults, error)

	// Ping checks database reachability (used by /ready).
	Ping(ctx context.Context) error
}
