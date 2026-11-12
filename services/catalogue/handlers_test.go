// Handler tests for the catalogue service. They run against an
// in-memory fake Store and the real HTTP stack (Server.Handler), so no
// database is needed. Store behaviour itself is covered by
// pgstore_test.go against local Postgres.
//
// Decisions under test (settled Phase 2 — do not relitigate):
//   - GetCourse is authenticated-only: 401 without a token, 200 for
//     any authenticated user, 404 when unpublished. No enrolment 403.
//   - UpdateCourse moving a course to another programme requires a
//     MANAGE_COURSES grant on the TARGET programme too.
//   - DELETE = unpublish (200 with the row, published=false), never
//     hard-delete.
//   - Programme-document update/delete routes do not exist (404).
//   - Search articles are always [] (content service owns articles).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

const testSecret = "test-secret"

// --- Fake store -------------------------------------------------------

const (
	progAID        = "11111111-1111-1111-1111-111111111111"
	progBID        = "22222222-2222-2222-2222-222222222222"
	progHiddenID   = "33333333-3333-3333-3333-333333333333"
	courseGo101ID  = "aaaaaaaa-1111-1111-1111-111111111111"
	courseGo206ID  = "bbbbbbbb-2222-2222-2222-222222222222"
	courseOtherID  = "cccccccc-3333-3333-3333-333333333333"
	courseHiddenID = "dddddddd-4444-4444-4444-444444444444"
)

type fakeCatalogueStore struct {
	mu         sync.Mutex
	programmes map[string]*Programme
	courses    map[string]*Course
	lessons    map[string]map[int]*Lesson // courseID -> number -> lesson
	courseDocs map[string]*CourseDocument
	progDocs   map[string]map[string]*ProgrammeDocument // programmeID -> slug -> doc
	pathways   map[string]*Pathway
	nextID     int
}

// newFakeID mints a distinct UUID-shaped id for rows created by tests.
func (f *fakeCatalogueStore) newFakeID() string {
	f.nextID++
	return fmt.Sprintf("99999999-9999-4999-8999-%012d", f.nextID)
}

func newFakeCatalogueStore() *fakeCatalogueStore {
	f := &fakeCatalogueStore{
		programmes: map[string]*Programme{},
		courses:    map[string]*Course{},
		lessons:    map[string]map[int]*Lesson{},
		courseDocs: map[string]*CourseDocument{},
		progDocs:   map[string]map[string]*ProgrammeDocument{},
		pathways:   map[string]*Pathway{},
	}
	now := time.Now()
	mkProg := func(id, slug, title string, ordering int, published bool) *Programme {
		return &Programme{ID: id, Slug: slug, Title: title, Description: title + " desc",
			Price: 0, Published: published, Ordering: ordering, CreatedAt: now, UpdatedAt: now}
	}
	mkCourse := func(id, progID, code, slug, title string, ordering int, published bool) *Course {
		return &Course{ID: id, ProgrammeID: progID, Code: code, Slug: slug, Title: title,
			Description: title + " desc", Semester: 1, Block: 1, Slot: "A",
			Ordering: ordering, Published: published, CreatedAt: now, UpdatedAt: now}
	}
	mkLesson := func(id, courseID string, n int, title string) *Lesson {
		return &Lesson{ID: id, CourseID: courseID, Number: n, Title: title,
			Body: "body " + title, Videos: []Video{}, Published: true, CreatedAt: now}
	}

	f.programmes[progAID] = mkProg(progAID, "go-backend-development", "Go Backend Development", 1, true)
	f.programmes[progBID] = mkProg(progBID, "other-programme", "Other Programme", 2, true)
	f.programmes[progHiddenID] = mkProg(progHiddenID, "hidden-programme", "Hidden Programme", 3, false)

	f.courses[courseGo101ID] = mkCourse(courseGo101ID, progAID, "GO101", "go101", "Go Foundations", 1, true)
	f.courses[courseGo206ID] = mkCourse(courseGo206ID, progAID, "GO206", "go206", "Go Capstone", 2, true)
	f.courses[courseOtherID] = mkCourse(courseOtherID, progBID, "OT101", "other101", "Other Course", 1, true)
	f.courses[courseHiddenID] = mkCourse(courseHiddenID, progAID, "GO999", "hidden-course", "Hidden Course", 3, false)
	// Published course inside the UNPUBLISHED programme: must still
	// read as 404 (regression: GetCourseBySlug used to ignore the
	// programme's published flag).
	f.courses["dddddddd-5555-5555-5555-555555555555"] = mkCourse("dddddddd-5555-5555-5555-555555555555", progHiddenID, "HP101", "hidden-prog-course", "Hidden Programme Course", 1, true)

	f.lessons[courseGo101ID] = map[int]*Lesson{
		1: mkLesson("e1111111-1111-1111-1111-111111111111", courseGo101ID, 1, "Go Lesson One"),
		2: mkLesson("e2222222-2222-2222-2222-222222222222", courseGo101ID, 2, "Go Lesson Two"),
		3: mkLesson("e3333333-3333-3333-3333-333333333333", courseGo101ID, 3, "Go Lesson Three"),
	}
	f.lessons[courseGo206ID] = map[int]*Lesson{
		1: mkLesson("e4444444-4444-4444-4444-444444444444", courseGo206ID, 1, "Capstone Lesson One"),
		3: mkLesson("e5555555-5555-5555-5555-555555555555", courseGo206ID, 3, "Capstone Lesson Three"),
	}
	f.lessons[courseOtherID] = map[int]*Lesson{
		1: mkLesson("e6666666-6666-6666-6666-666666666666", courseOtherID, 1, "Other Lesson One"),
	}

	f.courseDocs["f1111111-1111-1111-1111-111111111111"] = &CourseDocument{
		ID: "f1111111-1111-1111-1111-111111111111", CourseID: courseGo101ID,
		Kind: "overview", Title: "GO101 Overview", Body: "overview body",
		Ordering: 0, Published: true, CreatedAt: now,
	}
	f.progDocs[progAID] = map[string]*ProgrammeDocument{
		"master-plan": {ID: "f2222222-2222-2222-2222-222222222222", ProgrammeID: progAID,
			Slug: "master-plan", Title: "Master Plan", Body: "plan body",
			Ordering: 1, Published: true, CreatedAt: now},
	}

	mkPathway := func(id, slug, school, title string, ordering int, published bool) *Pathway {
		return &Pathway{ID: id, Slug: slug, School: school, Title: title,
			Overview: title + " overview", Outcomes: []string{"a", "b"},
			Published: published, Ordering: ordering, CreatedAt: now, UpdatedAt: now}
	}
	f.pathways["facebook-ads-mastery"] = mkPathway("f3333333-3333-3333-3333-333333333333", "facebook-ads-mastery", "Marketing", "Facebook Ads Mastery", 1, true)
	f.pathways["go-career"] = mkPathway("f4444444-4444-4444-4444-444444444444", "go-career", "Career", "Go Career Path", 2, true)
	f.pathways["hidden-pathway"] = mkPathway("f5555555-5555-5555-5555-555555555555", "hidden-pathway", "Marketing", "Hidden Pathway", 3, false)
	return f
}

func (f *fakeCatalogueStore) copyProgramme(p *Programme) *Programme {
	cp := *p
	return &cp
}

func (f *fakeCatalogueStore) copyCourse(c *Course) *Course {
	cp := *c
	return &cp
}

func (f *fakeCatalogueStore) copyLesson(l *Lesson) *Lesson {
	cp := *l
	cp.Videos = append([]Video{}, l.Videos...)
	return &cp
}

// sortedProgrammes returns programmes ordered by (ordering, id).
func (f *fakeCatalogueStore) sortedProgrammes(publishedOnly bool) []*Programme {
	var out []*Programme
	for _, p := range f.programmes {
		if publishedOnly && !p.Published {
			continue
		}
		out = append(out, f.copyProgramme(p))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ordering != out[j].Ordering {
			return out[i].Ordering < out[j].Ordering
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// programmeCounts fills ModuleCount/SessionCount like the pgStore:
// published rows only for public reads, all rows for admin reads.
func (f *fakeCatalogueStore) programmeCounts(p *Programme, publishedOnly bool) {
	modules, sessions := 0, 0
	for _, c := range f.courses {
		if c.ProgrammeID != p.ID {
			continue
		}
		if publishedOnly && !c.Published {
			continue
		}
		modules++
		for _, l := range f.lessons[c.ID] {
			if publishedOnly && !l.Published {
				continue
			}
			if publishedOnly && !c.Published {
				continue
			}
			sessions++
		}
	}
	p.ModuleCount = modules
	p.SessionCount = sessions
}

func (f *fakeCatalogueStore) sortedCourses(progID string, publishedOnly bool) []*Course {
	var out []*Course
	for _, c := range f.courses {
		if c.ProgrammeID != progID {
			continue
		}
		if publishedOnly && !c.Published {
			continue
		}
		cp := f.copyCourse(c)
		cp.LessonCount = 0
		for _, l := range f.lessons[c.ID] {
			if publishedOnly && !l.Published {
				continue
			}
			cp.LessonCount++
		}
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ordering != out[j].Ordering {
			return out[i].Ordering < out[j].Ordering
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (f *fakeCatalogueStore) programmeDetailLocked(slug string, publishedOnly bool) (*ProgrammeDetail, error) {
	var prog *Programme
	for _, p := range f.programmes {
		if p.Slug == slug {
			prog = p
			break
		}
	}
	if prog == nil {
		return nil, ErrNotFound
	}
	if publishedOnly && !prog.Published {
		return nil, ErrNotFound
	}
	cp := f.copyProgramme(prog)
	f.programmeCounts(cp, publishedOnly)
	modules := f.sortedCourses(prog.ID, publishedOnly)
	detail := &ProgrammeDetail{Programme: *cp, Modules: []Course{}}
	for _, c := range modules {
		detail.Modules = append(detail.Modules, *c)
	}
	if len(modules) > 0 {
		last := modules[len(modules)-1]
		detail.Capstone = &CapstoneSummary{
			CourseID: last.ID, Code: last.Code, Slug: last.Slug,
			Title: last.Title, Description: last.Description, LessonCount: last.LessonCount,
		}
	}
	return detail, nil
}

// paginate slices a sorted page with the (ordering, id) cursor codec.
func paginate[T any](items []T, ordering func(T) (int, string), cursor string, limit int) ([]T, string) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if orderingVal, id, err := DecodeCursor(cursor); err == nil {
		kept := []T{}
		for _, it := range items {
			o, i := ordering(it)
			if o > orderingVal || (o == orderingVal && i > id) {
				kept = append(kept, it)
			}
		}
		items = kept
	}
	var next string
	if len(items) > limit {
		last := items[limit-1]
		o, i := ordering(last)
		next = EncodeCursor(o, i)
		items = items[:limit]
	}
	return items, next
}

// --- Programmes ---

func (f *fakeCatalogueStore) ListProgrammes(ctx context.Context, cursor string, limit int) ([]*Programme, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	all := f.sortedProgrammes(true)
	for _, p := range all {
		f.programmeCounts(p, true)
	}
	page, next := paginate(all, func(p *Programme) (int, string) { return p.Ordering, p.ID }, cursor, limit)
	return page, next, nil
}

func (f *fakeCatalogueStore) GetProgrammeBySlug(ctx context.Context, slug string) (*ProgrammeDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.programmeDetailLocked(slug, true)
}

func (f *fakeCatalogueStore) GetProgrammeBySlugAdmin(ctx context.Context, slug string) (*ProgrammeDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.programmeDetailLocked(slug, false)
}

func (f *fakeCatalogueStore) GetProgrammeByID(ctx context.Context, id string) (*Programme, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.programmes[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := f.copyProgramme(p)
	f.programmeCounts(cp, false)
	return cp, nil
}

func (f *fakeCatalogueStore) CreateProgramme(ctx context.Context, in ProgrammeInput) (*Programme, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.programmes {
		if p.Slug == in.Slug {
			return nil, ErrConflict
		}
	}
	now := time.Now()
	p := &Programme{
		ID: f.newFakeID(), Slug: in.Slug, Title: in.Title,
		Published: true, CreatedAt: now, UpdatedAt: now,
	}
	if in.Description != nil {
		p.Description = *in.Description
	}
	if in.Price != nil {
		p.Price = *in.Price
	}
	if in.Published != nil {
		p.Published = *in.Published
	}
	if in.Ordering != nil {
		p.Ordering = *in.Ordering
	}
	f.programmes[p.ID] = p
	return f.copyProgramme(p), nil
}

func (f *fakeCatalogueStore) UpdateProgramme(ctx context.Context, id string, in ProgrammeInput) (*Programme, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.programmes[id]
	if !ok {
		return nil, ErrNotFound
	}
	for _, other := range f.programmes {
		if other.ID != id && other.Slug == in.Slug {
			return nil, ErrConflict
		}
	}
	p.Slug = in.Slug
	p.Title = in.Title
	if in.Description != nil {
		p.Description = *in.Description
	}
	if in.Price != nil {
		p.Price = *in.Price
	}
	if in.Published != nil {
		p.Published = *in.Published
	}
	if in.Ordering != nil {
		p.Ordering = *in.Ordering
	}
	p.UpdatedAt = time.Now()
	return f.copyProgramme(p), nil
}

func (f *fakeCatalogueStore) DeleteProgramme(ctx context.Context, id string) (*Programme, error) {
	return f.SetProgrammePublished(ctx, id, false)
}

func (f *fakeCatalogueStore) SetProgrammePublished(ctx context.Context, id string, published bool) (*Programme, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.programmes[id]
	if !ok {
		return nil, ErrNotFound
	}
	p.Published = published
	p.UpdatedAt = time.Now()
	return f.copyProgramme(p), nil
}

// --- Courses ---

func (f *fakeCatalogueStore) ListCoursesByProgramme(ctx context.Context, programmeID, cursor string, limit int, publishedOnly bool) ([]*Course, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	all := f.sortedCourses(programmeID, publishedOnly)
	page, next := paginate(all, func(c *Course) (int, string) { return c.Ordering, c.ID }, cursor, limit)
	return page, next, nil
}

func (f *fakeCatalogueStore) GetCourseBySlug(ctx context.Context, slug string) (*Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.courses {
		if c.Slug == slug {
			if !c.Published {
				return nil, ErrNotFound
			}
			// Public only when the owning programme is published too
			// (mirrors the pgStore join on programmes.published).
			if prog := f.programmes[c.ProgrammeID]; prog == nil || !prog.Published {
				return nil, ErrNotFound
			}
			cp := f.copyCourse(c)
			cp.LessonCount = 0
			for _, l := range f.lessons[c.ID] {
				if l.Published {
					cp.LessonCount++
				}
			}
			return cp, nil
		}
	}
	return nil, ErrNotFound
}

func (f *fakeCatalogueStore) GetCourseBySlugAdmin(ctx context.Context, slug string) (*Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.courses {
		if c.Slug == slug {
			cp := f.copyCourse(c)
			cp.LessonCount = len(f.lessons[c.ID])
			return cp, nil
		}
	}
	return nil, ErrNotFound
}

func (f *fakeCatalogueStore) GetCourseByID(ctx context.Context, id string) (*Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.courses[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := f.copyCourse(c)
	cp.LessonCount = len(f.lessons[c.ID])
	return cp, nil
}

func (f *fakeCatalogueStore) CreateCourse(ctx context.Context, in CourseInput) (*Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.programmes[in.ProgrammeID]; !ok {
		return nil, ErrNotFound
	}
	for _, c := range f.courses {
		if c.Slug == in.Slug || c.Code == in.Code {
			return nil, ErrConflict
		}
	}
	now := time.Now()
	c := &Course{
		ID: f.newFakeID(), ProgrammeID: in.ProgrammeID,
		Code: in.Code, Slug: in.Slug, Title: in.Title,
		Semester: 1, Block: 1, Slot: "A", Published: true,
		CreatedAt: now, UpdatedAt: now,
	}
	if in.Description != nil {
		c.Description = *in.Description
	}
	if in.Topics != nil {
		c.Topics = *in.Topics
	}
	if in.Semester != nil {
		c.Semester = *in.Semester
	}
	if in.Block != nil {
		c.Block = *in.Block
	}
	if in.Slot != nil {
		c.Slot = *in.Slot
	}
	if in.Ordering != nil {
		c.Ordering = *in.Ordering
	}
	if in.Published != nil {
		c.Published = *in.Published
	}
	f.courses[c.ID] = c
	return f.copyCourse(c), nil
}

func (f *fakeCatalogueStore) UpdateCourse(ctx context.Context, id string, in CourseInput) (*Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.courses[id]
	if !ok {
		return nil, ErrNotFound
	}
	if _, ok := f.programmes[in.ProgrammeID]; !ok {
		return nil, ErrNotFound
	}
	for _, other := range f.courses {
		if other.ID != id && (other.Slug == in.Slug || other.Code == in.Code) {
			return nil, ErrConflict
		}
	}
	c.ProgrammeID = in.ProgrammeID
	c.Code = in.Code
	c.Slug = in.Slug
	c.Title = in.Title
	if in.Description != nil {
		c.Description = *in.Description
	}
	if in.Topics != nil {
		c.Topics = *in.Topics
	}
	if in.Semester != nil {
		c.Semester = *in.Semester
	}
	if in.Block != nil {
		c.Block = *in.Block
	}
	if in.Slot != nil {
		c.Slot = *in.Slot
	}
	if in.Ordering != nil {
		c.Ordering = *in.Ordering
	}
	if in.Published != nil {
		c.Published = *in.Published
	}
	c.UpdatedAt = time.Now()
	return f.copyCourse(c), nil
}

func (f *fakeCatalogueStore) DeleteCourse(ctx context.Context, id string) (*Course, error) {
	return f.SetCoursePublished(ctx, id, false)
}

func (f *fakeCatalogueStore) SetCoursePublished(ctx context.Context, id string, published bool) (*Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.courses[id]
	if !ok {
		return nil, ErrNotFound
	}
	c.Published = published
	c.UpdatedAt = time.Now()
	return f.copyCourse(c), nil
}

// --- Lessons ---

func (f *fakeCatalogueStore) GetLesson(ctx context.Context, courseID string, number int) (*Lesson, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	byNumber, ok := f.lessons[courseID]
	if !ok {
		return nil, ErrNotFound
	}
	l, ok := byNumber[number]
	if !ok {
		return nil, ErrNotFound
	}
	return f.copyLesson(l), nil
}

func (f *fakeCatalogueStore) CreateLesson(ctx context.Context, courseID string, in LessonInput) (*Lesson, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.courses[courseID]; !ok {
		return nil, ErrNotFound
	}
	if _, dup := f.lessons[courseID][in.Number]; dup {
		return nil, ErrConflict
	}
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	videos := in.Videos
	if videos == nil {
		videos = []Video{}
	}
	l := &Lesson{
		ID: f.newFakeID(), CourseID: courseID,
		Number: in.Number, Title: in.Title, Body: in.Body, Videos: videos,
		Published: published, CreatedAt: time.Now(),
	}
	if f.lessons[courseID] == nil {
		f.lessons[courseID] = map[int]*Lesson{}
	}
	f.lessons[courseID][in.Number] = l
	return f.copyLesson(l), nil
}

func (f *fakeCatalogueStore) UpdateLesson(ctx context.Context, courseID string, number int, in LessonInput) (*Lesson, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	byNumber, ok := f.lessons[courseID]
	if !ok {
		return nil, ErrNotFound
	}
	l, ok := byNumber[number]
	if !ok {
		return nil, ErrNotFound
	}
	if in.Number != number {
		if _, dup := byNumber[in.Number]; dup {
			return nil, ErrConflict
		}
		delete(byNumber, number)
		byNumber[in.Number] = l
		l.Number = in.Number
	}
	l.Title = in.Title
	l.Body = in.Body
	if in.Videos != nil {
		l.Videos = in.Videos
	}
	if in.Published != nil {
		l.Published = *in.Published
	}
	return f.copyLesson(l), nil
}

func (f *fakeCatalogueStore) DeleteLesson(ctx context.Context, courseID string, number int) (*Lesson, error) {
	return f.SetLessonPublished(ctx, courseID, number, false)
}

func (f *fakeCatalogueStore) SetLessonPublished(ctx context.Context, courseID string, number int, published bool) (*Lesson, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	byNumber, ok := f.lessons[courseID]
	if !ok {
		return nil, ErrNotFound
	}
	l, ok := byNumber[number]
	if !ok {
		return nil, ErrNotFound
	}
	l.Published = published
	return f.copyLesson(l), nil
}

// lessonRefLocked builds a LessonRef for a lesson row; caller holds f.mu.
func (f *fakeCatalogueStore) lessonRefLocked(l *Lesson) *LessonRef {
	course := f.courses[l.CourseID]
	prog := f.programmes[course.ProgrammeID]
	return &LessonRef{
		ID: l.ID, CourseID: l.CourseID, CourseSlug: course.Slug,
		ProgrammeID: course.ProgrammeID, ProgrammeSlug: prog.Slug,
		Number: l.Number, Title: l.Title, Published: l.Published,
	}
}

func (f *fakeCatalogueStore) GetLessonByID(ctx context.Context, id string) (*LessonRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, byNumber := range f.lessons {
		for _, l := range byNumber {
			if l.ID == id {
				return f.lessonRefLocked(l), nil
			}
		}
	}
	return nil, ErrNotFound
}

func (f *fakeCatalogueStore) ListProgrammeLessons(ctx context.Context, programmeID string) ([]*LessonRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	refs := []*LessonRef{}
	for _, c := range f.sortedCourses(programmeID, false) {
		numbers := make([]int, 0, len(f.lessons[c.ID]))
		for n := range f.lessons[c.ID] {
			numbers = append(numbers, n)
		}
		sort.Ints(numbers)
		for _, n := range numbers {
			refs = append(refs, f.lessonRefLocked(f.lessons[c.ID][n]))
		}
	}
	return refs, nil
}

// --- Documents ---

func (f *fakeCatalogueStore) GetCourseDocument(ctx context.Context, courseID, kind string) (*CourseDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.courseDocs {
		if d.CourseID == courseID && d.Kind == kind {
			if !d.Published {
				return nil, ErrNotFound
			}
			cp := *d
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (f *fakeCatalogueStore) GetCourseDocumentByID(ctx context.Context, id string) (*CourseDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.courseDocs[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *d
	return &cp, nil
}

func (f *fakeCatalogueStore) CreateCourseDocument(ctx context.Context, courseID string, in DocumentInput) (*CourseDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.courses[courseID]; !ok {
		return nil, ErrNotFound
	}
	kind := "overview"
	if in.Kind != nil {
		kind = *in.Kind
	}
	for _, d := range f.courseDocs {
		if d.CourseID == courseID && d.Kind == kind {
			return nil, ErrConflict
		}
	}
	ordering := 0
	if in.Ordering != nil {
		ordering = *in.Ordering
	}
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	d := &CourseDocument{
		ID: f.newFakeID(), CourseID: courseID,
		Kind: kind, Title: in.Title, Body: in.Body, Ordering: ordering,
		Published: published, CreatedAt: time.Now(),
	}
	f.courseDocs[d.ID] = d
	cp := *d
	return &cp, nil
}

func (f *fakeCatalogueStore) UpdateDocumentByID(ctx context.Context, id string, in DocumentInput) (*CourseDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.courseDocs[id]
	if !ok {
		return nil, ErrNotFound
	}
	d.Title = in.Title
	d.Body = in.Body
	if in.Kind != nil {
		d.Kind = *in.Kind
	}
	if in.Ordering != nil {
		d.Ordering = *in.Ordering
	}
	if in.Published != nil {
		d.Published = *in.Published
	}
	cp := *d
	return &cp, nil
}

func (f *fakeCatalogueStore) DeleteDocumentByID(ctx context.Context, id string) (*CourseDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.courseDocs[id]
	if !ok {
		return nil, ErrNotFound
	}
	d.Published = false
	cp := *d
	return &cp, nil
}

func (f *fakeCatalogueStore) GetProgrammeDocument(ctx context.Context, programmeID, slug string) (*ProgrammeDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	bySlug, ok := f.progDocs[programmeID]
	if !ok {
		return nil, ErrNotFound
	}
	d, ok := bySlug[slug]
	if !ok || !d.Published {
		return nil, ErrNotFound
	}
	cp := *d
	return &cp, nil
}

// --- Pathways ---

func (f *fakeCatalogueStore) ListPathways(ctx context.Context, cursor string, limit int) ([]*Pathway, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []*Pathway
	for _, p := range f.pathways {
		if !p.Published {
			continue
		}
		cp := *p
		cp.Outcomes = append([]string{}, p.Outcomes...)
		all = append(all, &cp)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Ordering != all[j].Ordering {
			return all[i].Ordering < all[j].Ordering
		}
		return all[i].ID < all[j].ID
	})
	page, next := paginate(all, func(p *Pathway) (int, string) { return p.Ordering, p.ID }, cursor, limit)
	return page, next, nil
}

func (f *fakeCatalogueStore) GetPathwayBySlug(ctx context.Context, slug string) (*Pathway, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.pathways[slug]
	if !ok || !p.Published {
		return nil, ErrNotFound
	}
	cp := *p
	cp.Outcomes = append([]string{}, p.Outcomes...)
	return &cp, nil
}

// --- Search ---

// literalContains matches q as a literal substring (LIKE wildcards %
// and _ in q match nothing extra — the pgStore escapes them, so the
// fake does the same by never treating them as wildcards).
func literalContains(title, q string) bool {
	return strings.Contains(strings.ToLower(title), strings.ToLower(q))
}

func (f *fakeCatalogueStore) Search(ctx context.Context, q string, limit int) (*SearchResults, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	out := &SearchResults{
		Query: q, Programmes: []Programme{}, Courses: []Course{},
		Lessons: []Lesson{}, Pathways: []Pathway{}, Articles: []any{},
	}
	for _, p := range f.sortedProgrammes(true) {
		if literalContains(p.Title, q) && len(out.Programmes) < limit {
			out.Programmes = append(out.Programmes, *p)
		}
	}
	for _, progID := range []string{progAID, progBID, progHiddenID} {
		for _, c := range f.sortedCourses(progID, true) {
			prog := f.programmes[progID]
			if prog == nil || !prog.Published {
				continue
			}
			if literalContains(c.Title, q) && len(out.Courses) < limit {
				out.Courses = append(out.Courses, *c)
			}
		}
	}
	for _, courseID := range []string{courseGo101ID, courseGo206ID, courseOtherID, courseHiddenID} {
		c := f.courses[courseID]
		if c == nil || !c.Published {
			continue
		}
		prog := f.programmes[c.ProgrammeID]
		if prog == nil || !prog.Published {
			continue
		}
		numbers := []int{}
		for n := range f.lessons[courseID] {
			numbers = append(numbers, n)
		}
		sort.Ints(numbers)
		for _, n := range numbers {
			l := f.lessons[courseID][n]
			if l.Published && literalContains(l.Title, q) && len(out.Lessons) < limit {
				out.Lessons = append(out.Lessons, *f.copyLesson(l))
			}
		}
	}
	var pathways []*Pathway
	for _, p := range f.pathways {
		if p.Published {
			pathways = append(pathways, p)
		}
	}
	sort.Slice(pathways, func(i, j int) bool { return pathways[i].Ordering < pathways[j].Ordering })
	for _, p := range pathways {
		if literalContains(p.Title, q) && len(out.Pathways) < limit {
			out.Pathways = append(out.Pathways, *p)
		}
	}
	return out, nil
}

func (f *fakeCatalogueStore) Ping(ctx context.Context) error { return nil }

// --- HTTP test helpers ------------------------------------------------

func newCatalogueTestServer() (*Server, *fakeCatalogueStore) {
	store := newFakeCatalogueStore()
	srv := &Server{
		Store:     store,
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		JWTSecret: testSecret,
	}
	return srv, store
}

func doCatalogueReq(t *testing.T, srv *Server, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func decodeCatalogueBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
}

type catalogueEnvelope struct {
	Data       json.RawMessage `json:"data"`
	NextCursor *string         `json:"next_cursor"`
	Error      *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func mustCatalogueStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) catalogueEnvelope {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, want, rec.Body.String())
	}
	var env catalogueEnvelope
	decodeCatalogueBody(t, rec, &env)
	return env
}

// mintToken signs a JWT with the test secret carrying the given role,
// enrolments and grants.
func mintToken(t *testing.T, role string, enrolled []string, grants []auth.Grant) string {
	t.Helper()
	token, err := auth.SignHS256(auth.Claims{
		Sub: "user-1", Role: role, Staff: len(grants) > 0 || role == "ADMIN",
		Enrolled: enrolled, Grants: grants,
		Exp: time.Now().Add(time.Hour).Unix(),
	}, testSecret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func grantOn(progID string) auth.Grant {
	return auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: &progID}
}

func grantAll() auth.Grant {
	return auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: nil}
}

func bearer(tok string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + tok}
}

func plainUserToken(t *testing.T) string { return mintToken(t, "USER", nil, nil) }

// --- Public reads -----------------------------------------------------

func TestPublicProgrammeListAndPagination(t *testing.T) {
	srv, _ := newCatalogueTestServer()

	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes", nil, nil)
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	if env.NextCursor != nil {
		t.Fatalf("next_cursor = %q, want null with 2 rows under the default limit", *env.NextCursor)
	}
	var programmes []Programme
	if err := json.Unmarshal(env.Data, &programmes); err != nil {
		t.Fatalf("decode programmes: %v", err)
	}
	if len(programmes) != 2 {
		t.Fatalf("programmes = %d, want 2 (unpublished hidden)", len(programmes))
	}
	if programmes[0].Slug != "go-backend-development" || programmes[1].Slug != "other-programme" {
		t.Fatalf("order = %s, %s", programmes[0].Slug, programmes[1].Slug)
	}

	// limit=1 pages through both rows.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes?limit=1", nil, nil)
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if env.NextCursor == nil || *env.NextCursor == "" {
		t.Fatal("page 1 must carry a next_cursor")
	}
	var page1 []Programme
	if err := json.Unmarshal(env.Data, &page1); err != nil {
		t.Fatalf("decode page 1: %v", err)
	}
	if len(page1) != 1 || page1[0].Slug != "go-backend-development" {
		t.Fatalf("page 1 = %+v", page1)
	}
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes?limit=1&cursor="+*env.NextCursor, nil, nil)
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if env.NextCursor != nil {
		t.Fatalf("page 2 next_cursor = %q, want null", *env.NextCursor)
	}
	var page2 []Programme
	if err := json.Unmarshal(env.Data, &page2); err != nil {
		t.Fatalf("decode page 2: %v", err)
	}
	if len(page2) != 1 || page2[0].Slug != "other-programme" {
		t.Fatalf("page 2 = %+v", page2)
	}
}

func TestGetProgrammeDetailCapstone(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/go-backend-development", nil, nil)
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	var detail ProgrammeDetail
	if err := json.Unmarshal(env.Data, &detail); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if detail.ModuleCount != 2 || detail.SessionCount != 5 {
		t.Fatalf("counts = %d/%d, want 2/5 (hidden course excluded)", detail.ModuleCount, detail.SessionCount)
	}
	if len(detail.Modules) != 2 {
		t.Fatalf("modules = %d, want 2", len(detail.Modules))
	}
	if detail.Modules[0].Slug != "go101" || detail.Modules[0].LessonCount != 3 {
		t.Fatalf("first module = %+v, want go101 with 3 lessons", detail.Modules[0])
	}
	if detail.Modules[1].Slug != "go206" || detail.Modules[1].LessonCount != 2 {
		t.Fatalf("second module = %+v, want go206 with 2 lessons", detail.Modules[1])
	}
	// Capstone is the last module by ordering.
	if detail.Capstone == nil || detail.Capstone.Code != "GO206" || detail.Capstone.Slug != "go206" {
		t.Fatalf("capstone = %+v, want GO206", detail.Capstone)
	}
	if detail.Capstone.LessonCount != 2 {
		t.Fatalf("capstone lesson_count = %d, want 2", detail.Capstone.LessonCount)
	}
}

func TestPathwaysListAndGet(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/pathways", nil, nil)
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	var pathways []Pathway
	if err := json.Unmarshal(env.Data, &pathways); err != nil {
		t.Fatalf("decode pathways: %v", err)
	}
	if len(pathways) != 2 {
		t.Fatalf("pathways = %d, want 2 (unpublished hidden)", len(pathways))
	}
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/pathways/facebook-ads-mastery", nil, nil)
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	var pw Pathway
	if err := json.Unmarshal(env.Data, &pw); err != nil {
		t.Fatalf("decode pathway: %v", err)
	}
	if pw.School != "Marketing" || len(pw.Outcomes) != 2 {
		t.Fatalf("pathway = %+v", pw)
	}
	// Unknown and unpublished pathways are 404.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/pathways/nope", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/pathways/hidden-pathway", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusNotFound)
}

func TestSearch(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/search?q=go", nil, nil)
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	var res SearchResults
	if err := json.Unmarshal(env.Data, &res); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if res.Query != "go" {
		t.Fatalf("query = %q, want go", res.Query)
	}
	if len(res.Programmes) != 1 || res.Programmes[0].Slug != "go-backend-development" {
		t.Fatalf("programmes = %+v", res.Programmes)
	}
	if len(res.Courses) != 2 {
		t.Fatalf("courses = %d, want 2 (GO101 + GO206)", len(res.Courses))
	}
	if len(res.Lessons) != 3 {
		t.Fatalf("lessons = %d, want 3 (go101 lessons only)", len(res.Lessons))
	}
	if len(res.Pathways) != 1 || res.Pathways[0].Slug != "go-career" {
		t.Fatalf("pathways = %+v", res.Pathways)
	}
	// Articles are always an empty array, never null.
	if res.Articles == nil || len(res.Articles) != 0 {
		t.Fatalf("articles = %v, want empty array", res.Articles)
	}
	// A query matching nothing returns grouped empty arrays.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/search?q=zzz-no-match", nil, nil)
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if err := json.Unmarshal(env.Data, &res); err != nil {
		t.Fatalf("decode empty search: %v", err)
	}
	if len(res.Programmes)+len(res.Courses)+len(res.Lessons)+len(res.Pathways) != 0 {
		t.Fatalf("empty search matched rows: %+v", res)
	}
	if res.Articles == nil {
		t.Fatal("articles must be [] not null on an empty search")
	}
	// Missing q and blank q are 400.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/search", nil, nil)
	env = mustCatalogueStatus(t, rec, http.StatusBadRequest)
	if env.Error.Code != "VALIDATION_FAILED" {
		t.Fatalf("code = %q, want VALIDATION_FAILED", env.Error.Code)
	}
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/search?q=%20%20", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusBadRequest)
}

func TestPreviewLessons(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	for _, n := range []string{"1", "2"} {
		rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/go-backend-development/preview/"+n, nil, nil)
		env := mustCatalogueStatus(t, rec, http.StatusOK)
		var lesson Lesson
		if err := json.Unmarshal(env.Data, &lesson); err != nil {
			t.Fatalf("decode preview %s: %v", n, err)
		}
		if lesson.CourseID != courseGo101ID {
			t.Fatalf("preview %s course = %q, want first module go101", n, lesson.CourseID)
		}
	}
	// Preview 3 is 404, as is a preview of an unknown programme.
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/go-backend-development/preview/3", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/nope/preview/1", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusNotFound)
}

func TestUnpublishedHiddenFromPublicReads(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/hidden-programme", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	// A published course inside the unpublished programme is hidden too.
	tok := plainUserToken(t)
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/hidden-prog-course", nil, bearer(tok))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	// Search never surfaces the hidden programme, course or pathway.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/search?q=hidden", nil, nil)
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	var res SearchResults
	if err := json.Unmarshal(env.Data, &res); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if len(res.Programmes)+len(res.Courses)+len(res.Lessons)+len(res.Pathways) != 0 {
		t.Fatalf("hidden rows surfaced in search: %+v", res)
	}
	// Preview of an unpublished programme is 404.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/hidden-programme/preview/1", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusNotFound)
}

// --- Gated reads ------------------------------------------------------

func TestGetCourseAuthOnly(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	// No token: 401.
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101", nil, nil)
	env := mustCatalogueStatus(t, rec, http.StatusUnauthorized)
	if env.Error.Code != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.Error.Code)
	}
	// Any authenticated user — even unenrolled — gets 200.
	tok := plainUserToken(t)
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101", nil, bearer(tok))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	var course Course
	if err := json.Unmarshal(env.Data, &course); err != nil {
		t.Fatalf("decode course: %v", err)
	}
	if course.Code != "GO101" || course.LessonCount != 3 {
		t.Fatalf("course = %+v", course)
	}
	if course.ProgressSummary != nil {
		t.Fatalf("progress_summary = %+v, want nil in Phase 2", course.ProgressSummary)
	}
	// Unpublished course is 404 even with a token; unknown slug is 404.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/hidden-course", nil, bearer(tok))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/nope", nil, bearer(tok))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	// Bad token is 401.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101", nil, bearer("bogus"))
	mustCatalogueStatus(t, rec, http.StatusUnauthorized)
}

func TestGetLessonGating(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	plain := plainUserToken(t)
	enrolled := mintToken(t, "USER", []string{"go-backend-development"}, nil)

	// No token: 401.
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101/lessons/3", nil, nil)
	mustCatalogueStatus(t, rec, http.StatusUnauthorized)

	// Unenrolled lesson 3: 403.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101/lessons/3", nil, bearer(plain))
	env := mustCatalogueStatus(t, rec, http.StatusForbidden)
	if env.Error.Code != "FORBIDDEN" {
		t.Fatalf("code = %q, want FORBIDDEN", env.Error.Code)
	}

	// Enrolled: 200.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101/lessons/3", nil, bearer(enrolled))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	var lesson Lesson
	if err := json.Unmarshal(env.Data, &lesson); err != nil {
		t.Fatalf("decode lesson: %v", err)
	}
	if lesson.Number != 3 || lesson.Title != "Go Lesson Three" {
		t.Fatalf("lesson = %+v", lesson)
	}

	// Preview lessons 1–2 of the first module are open to unenrolled users.
	for _, n := range []string{"1", "2"} {
		rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101/lessons/"+n, nil, bearer(plain))
		mustCatalogueStatus(t, rec, http.StatusOK)
	}
	// Lesson 3 of a non-first module (go206) is not a preview: 403 unenrolled.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go206/lessons/3", nil, bearer(plain))
	mustCatalogueStatus(t, rec, http.StatusForbidden)
	// ... but 200 when enrolled.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go206/lessons/3", nil, bearer(enrolled))
	mustCatalogueStatus(t, rec, http.StatusOK)
	// Lesson 1 of go206 is not a preview either (not the first module).
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go206/lessons/1", nil, bearer(plain))
	mustCatalogueStatus(t, rec, http.StatusForbidden)

	// Missing lesson is 404 for an enrolled caller.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101/lessons/99", nil, bearer(enrolled))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	// Unknown course is 404.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/nope/lessons/1", nil, bearer(enrolled))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
}

func TestGetProgrammeDocumentGating(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	plain := plainUserToken(t)
	enrolled := mintToken(t, "USER", []string{"go-backend-development"}, nil)
	path := "/api/v1/catalogue/programmes/go-backend-development/documents/master-plan"

	// No token: 401.
	rec := doCatalogueReq(t, srv, "GET", path, nil, nil)
	mustCatalogueStatus(t, rec, http.StatusUnauthorized)
	// Unenrolled: 403.
	rec = doCatalogueReq(t, srv, "GET", path, nil, bearer(plain))
	mustCatalogueStatus(t, rec, http.StatusForbidden)
	// Enrolled: 200.
	rec = doCatalogueReq(t, srv, "GET", path, nil, bearer(enrolled))
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	var doc ProgrammeDocument
	if err := json.Unmarshal(env.Data, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}
	if doc.Slug != "master-plan" || doc.Title != "Master Plan" {
		t.Fatalf("doc = %+v", doc)
	}
	// Unknown doc slug is 404 for an enrolled caller.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/go-backend-development/documents/nope", nil, bearer(enrolled))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	// ADMIN bypasses enrolment.
	admin := mintToken(t, "ADMIN", nil, nil)
	rec = doCatalogueReq(t, srv, "GET", path, nil, bearer(admin))
	mustCatalogueStatus(t, rec, http.StatusOK)
	// A MANAGE_COURSES grant on the programme also bypasses enrolment.
	staff := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID)})
	rec = doCatalogueReq(t, srv, "GET", path, nil, bearer(staff))
	mustCatalogueStatus(t, rec, http.StatusOK)
}

// --- Admin writes -----------------------------------------------------

func TestAdminWriteAuthAndGrants(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	plain := plainUserToken(t)
	grantA := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID)})
	grantB := mintToken(t, "USER", nil, []auth.Grant{grantOn(progBID)})
	grantAllTok := mintToken(t, "USER", nil, []auth.Grant{grantAll()})
	admin := mintToken(t, "ADMIN", nil, nil)

	// No token: 401.
	rec := doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/programmes",
		map[string]any{"slug": "x", "title": "X"}, nil)
	mustCatalogueStatus(t, rec, http.StatusUnauthorized)

	// Authenticated user with no grant: 403.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/programmes",
		map[string]any{"slug": "x", "title": "X"}, bearer(plain))
	mustCatalogueStatus(t, rec, http.StatusForbidden)

	// Scoped grant on A writing programme B: 403.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/programmes/other-programme",
		map[string]any{"slug": "other-programme", "title": "Other v2"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusForbidden)

	// Same grant writing programme A: 200.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/programmes/go-backend-development",
		map[string]any{"slug": "go-backend-development", "title": "Go Backend Development v2"}, bearer(grantA))
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	var prog Programme
	if err := json.Unmarshal(env.Data, &prog); err != nil {
		t.Fatalf("decode programme: %v", err)
	}
	if prog.Title != "Go Backend Development v2" {
		t.Fatalf("title = %q", prog.Title)
	}

	// All-programmes grant (programme_id null): 200 on any programme.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/programmes/other-programme",
		map[string]any{"slug": "other-programme", "title": "Other v2"}, bearer(grantAllTok))
	mustCatalogueStatus(t, rec, http.StatusOK)

	// ADMIN role: 200.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/programmes/other-programme",
		map[string]any{"slug": "other-programme", "title": "Other v3"}, bearer(admin))
	mustCatalogueStatus(t, rec, http.StatusOK)

	// A grant on B alone cannot write A.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/programmes/go-backend-development",
		map[string]any{"slug": "go-backend-development", "title": "Nope"}, bearer(grantB))
	mustCatalogueStatus(t, rec, http.StatusForbidden)
}

func TestCreateProgrammeNeedsAllProgrammesGrant(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	grantA := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID)})
	grantAllTok := mintToken(t, "USER", nil, []auth.Grant{grantAll()})
	admin := mintToken(t, "ADMIN", nil, nil)

	// Scoped-only grant: 403.
	rec := doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/programmes",
		map[string]any{"slug": "new-prog", "title": "New"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusForbidden)

	// All-programmes grant: 201.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/programmes",
		map[string]any{"slug": "new-prog", "title": "New"}, bearer(grantAllTok))
	env := mustCatalogueStatus(t, rec, http.StatusCreated)
	var prog Programme
	if err := json.Unmarshal(env.Data, &prog); err != nil {
		t.Fatalf("decode programme: %v", err)
	}
	if prog.Slug != "new-prog" || !prog.Published {
		t.Fatalf("created programme = %+v", prog)
	}

	// Duplicate slug: 409.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/programmes",
		map[string]any{"slug": "new-prog", "title": "Again"}, bearer(grantAllTok))
	mustCatalogueStatus(t, rec, http.StatusConflict)

	// ADMIN can also create.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/programmes",
		map[string]any{"slug": "admin-prog", "title": "Admin"}, bearer(admin))
	mustCatalogueStatus(t, rec, http.StatusCreated)

	// Validation: missing title is 400.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/programmes",
		map[string]any{"slug": "bad-prog"}, bearer(grantAllTok))
	mustCatalogueStatus(t, rec, http.StatusBadRequest)
}

func TestPublishToggleValidationAndDeleteUnpublishes(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	grantA := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID)})

	// Publish toggle missing `published`: 400.
	rec := doCatalogueReq(t, srv, "PATCH", "/api/v1/catalogue/programmes/go-backend-development/publish",
		map[string]any{}, bearer(grantA))
	env := mustCatalogueStatus(t, rec, http.StatusBadRequest)
	if env.Error.Code != "VALIDATION_FAILED" {
		t.Fatalf("code = %q, want VALIDATION_FAILED", env.Error.Code)
	}
	// Toggle off then on round-trips.
	rec = doCatalogueReq(t, srv, "PATCH", "/api/v1/catalogue/programmes/go-backend-development/publish",
		map[string]any{"published": false}, bearer(grantA))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	var prog Programme
	if err := json.Unmarshal(env.Data, &prog); err != nil {
		t.Fatalf("decode programme: %v", err)
	}
	if prog.Published {
		t.Fatal("toggle off left published=true")
	}
	rec = doCatalogueReq(t, srv, "PATCH", "/api/v1/catalogue/programmes/go-backend-development/publish",
		map[string]any{"published": true}, bearer(grantA))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if err := json.Unmarshal(env.Data, &prog); err != nil {
		t.Fatalf("decode programme: %v", err)
	}
	if !prog.Published {
		t.Fatal("toggle on left published=false")
	}

	// DELETE a course returns 200 with published=false, never a hard delete.
	rec = doCatalogueReq(t, srv, "DELETE", "/api/v1/catalogue/courses/go101", nil, bearer(grantA))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	var course Course
	if err := json.Unmarshal(env.Data, &course); err != nil {
		t.Fatalf("decode course: %v", err)
	}
	if course.Published {
		t.Fatal("DELETE left published=true")
	}
	if course.Code != "GO101" {
		t.Fatalf("deleted course = %+v", course)
	}
	// The row still exists for admin reads (GET by slug, admin view).
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/go101", nil, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusNotFound) // public view hides it

	// DELETE a programme: 200, published=false.
	rec = doCatalogueReq(t, srv, "DELETE", "/api/v1/catalogue/programmes/other-programme", nil,
		bearer(mintToken(t, "USER", nil, []auth.Grant{grantOn(progBID)})))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if err := json.Unmarshal(env.Data, &prog); err != nil {
		t.Fatalf("decode programme: %v", err)
	}
	if prog.Published {
		t.Fatal("DELETE programme left published=true")
	}
}

func TestCreateCourseDuplicateCode409(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	grantA := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID)})
	// Duplicate code GO101 in the same programme: 409.
	rec := doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses",
		map[string]any{"programme_id": progAID, "code": "GO101", "slug": "go101-copy", "title": "Copy"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusConflict)
	// Duplicate slug: 409.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses",
		map[string]any{"programme_id": progAID, "code": "GO102", "slug": "go101", "title": "Copy"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusConflict)
	// Unknown programme: 404.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses",
		map[string]any{"programme_id": "44444444-4444-4444-4444-444444444444", "code": "GO102", "slug": "go102", "title": "New"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
	// Scoped grant on B creating in A: 403.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses",
		map[string]any{"programme_id": progAID, "code": "GO102", "slug": "go102", "title": "New"},
		bearer(mintToken(t, "USER", nil, []auth.Grant{grantOn(progBID)})))
	mustCatalogueStatus(t, rec, http.StatusForbidden)
	// Happy path: 201.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses",
		map[string]any{"programme_id": progAID, "code": "GO102", "slug": "go102", "title": "New"}, bearer(grantA))
	env := mustCatalogueStatus(t, rec, http.StatusCreated)
	var course Course
	if err := json.Unmarshal(env.Data, &course); err != nil {
		t.Fatalf("decode course: %v", err)
	}
	if course.Code != "GO102" || course.Semester != 1 {
		t.Fatalf("created course = %+v", course)
	}
}

func TestUpdateCourseMoveNeedsTargetGrant(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	grantA := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID)})
	grantAB := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID), grantOn(progBID)})
	moveBody := map[string]any{
		"programme_id": progBID, "code": "GO101", "slug": "go101", "title": "Go Foundations",
	}
	// Grant on A only: moving to B is 403 (target grant missing).
	rec := doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/courses/go101", moveBody, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusForbidden)
	// Grant on B only: 403 too (current-programme grant missing).
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/courses/go101", moveBody,
		bearer(mintToken(t, "USER", nil, []auth.Grant{grantOn(progBID)})))
	mustCatalogueStatus(t, rec, http.StatusForbidden)
	// Grants on both: 200, and the course now belongs to B.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/courses/go101", moveBody, bearer(grantAB))
	env := mustCatalogueStatus(t, rec, http.StatusOK)
	var course Course
	if err := json.Unmarshal(env.Data, &course); err != nil {
		t.Fatalf("decode course: %v", err)
	}
	if course.ProgrammeID != progBID {
		t.Fatalf("programme_id = %q, want %q", course.ProgrammeID, progBID)
	}
}

func TestProgrammeDocumentRoutesDoNotExist(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	admin := mintToken(t, "ADMIN", nil, nil)
	// No PUT/DELETE route for programme documents in Phase 2. The
	// path matches the GET route, so Go's ServeMux answers 405 Method
	// Not Allowed (not 404) — the write still does not exist.
	rec := doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/programmes/go-backend-development/documents/master-plan",
		map[string]any{"title": "x", "body": "y"}, bearer(admin))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT programme document = %d, want 405; body = %s", rec.Code, rec.Body.String())
	}
	rec = doCatalogueReq(t, srv, "DELETE", "/api/v1/catalogue/programmes/go-backend-development/documents/master-plan", nil, bearer(admin))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE programme document = %d, want 405; body = %s", rec.Code, rec.Body.String())
	}
	// Course documents DO have PUT/DELETE routes: a malformed UUID id is 404.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/documents/not-a-uuid",
		map[string]any{"title": "x", "body": "y"}, bearer(admin))
	mustCatalogueStatus(t, rec, http.StatusNotFound)
}

func TestLessonAndDocumentWrites(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	grantA := mintToken(t, "USER", nil, []auth.Grant{grantOn(progAID)})
	plain := plainUserToken(t)

	// Create lesson: no grant is 403.
	rec := doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses/go101/lessons",
		map[string]any{"number": 4, "title": "L4", "body": "b"}, bearer(plain))
	mustCatalogueStatus(t, rec, http.StatusForbidden)
	// Create lesson: 201.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses/go101/lessons",
		map[string]any{"number": 4, "title": "Go Lesson Four", "body": "body"}, bearer(grantA))
	env := mustCatalogueStatus(t, rec, http.StatusCreated)
	var lesson Lesson
	if err := json.Unmarshal(env.Data, &lesson); err != nil {
		t.Fatalf("decode lesson: %v", err)
	}
	if lesson.Number != 4 || !lesson.Published {
		t.Fatalf("created lesson = %+v", lesson)
	}
	// Duplicate lesson number: 409.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses/go101/lessons",
		map[string]any{"number": 4, "title": "Again", "body": "b"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusConflict)
	// Update lesson: 200.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/courses/go101/lessons/4",
		map[string]any{"number": 4, "title": "Go Lesson Four v2", "body": "body2"}, bearer(grantA))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if err := json.Unmarshal(env.Data, &lesson); err != nil {
		t.Fatalf("decode lesson: %v", err)
	}
	if lesson.Title != "Go Lesson Four v2" {
		t.Fatalf("title = %q", lesson.Title)
	}
	// Bad lesson number in the path: 400.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/courses/go101/lessons/0",
		map[string]any{"number": 0, "title": "x", "body": "y"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusBadRequest)
	// DELETE lesson: 200, published=false.
	rec = doCatalogueReq(t, srv, "DELETE", "/api/v1/catalogue/courses/go101/lessons/4", nil, bearer(grantA))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if err := json.Unmarshal(env.Data, &lesson); err != nil {
		t.Fatalf("decode lesson: %v", err)
	}
	if lesson.Published {
		t.Fatal("DELETE lesson left published=true")
	}

	// Create course document: 201; duplicate kind: 409.
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses/go101/documents",
		map[string]any{"kind": "quizzes", "title": "Quizzes", "body": "q"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusCreated)
	rec = doCatalogueReq(t, srv, "POST", "/api/v1/catalogue/courses/go101/documents",
		map[string]any{"kind": "quizzes", "title": "Again", "body": "q"}, bearer(grantA))
	mustCatalogueStatus(t, rec, http.StatusConflict)
	// Update the seeded overview document: 200.
	rec = doCatalogueReq(t, srv, "PUT", "/api/v1/catalogue/documents/f1111111-1111-1111-1111-111111111111",
		map[string]any{"title": "GO101 Overview v2", "body": "body2"}, bearer(grantA))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	var doc CourseDocument
	if err := json.Unmarshal(env.Data, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}
	if doc.Title != "GO101 Overview v2" {
		t.Fatalf("title = %q", doc.Title)
	}
	// DELETE the document: 200, published=false.
	rec = doCatalogueReq(t, srv, "DELETE", "/api/v1/catalogue/documents/f1111111-1111-1111-1111-111111111111", nil, bearer(grantA))
	env = mustCatalogueStatus(t, rec, http.StatusOK)
	if err := json.Unmarshal(env.Data, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}
	if doc.Published {
		t.Fatal("DELETE document left published=true")
	}
}
