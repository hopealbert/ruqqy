// Handler tests for the lesson lookup endpoints (Phase 3, learning
// service dependency). They run against the in-memory fake Store and
// the real HTTP stack (Server.Handler), so no database is needed.
package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestGetLessonByID covers GET /api/v1/catalogue/lessons/{id}:
// 401 without a token, 200 with metadata and NO body for a known
// lesson, 404 for an unknown UUID and for a malformed id.
func TestGetLessonByID(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	userTok := mintToken(t, "USER", []string{"go-backend-development"}, nil)

	// 401 without a token.
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/lessons/e1111111-1111-1111-1111-111111111111", nil, nil)
	mustCatalogueStatus(t, rec, 401)

	// 200 for a known lesson: metadata only, no body field.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/lessons/e1111111-1111-1111-1111-111111111111", nil, bearer(userTok))
	env := mustCatalogueStatus(t, rec, 200)
	var ref LessonRef
	if err := json.Unmarshal(env.Data, &ref); err != nil {
		t.Fatalf("decode LessonRef: %v", err)
	}
	if ref.ID != "e1111111-1111-1111-1111-111111111111" || ref.CourseID != courseGo101ID ||
		ref.CourseSlug != "go101" || ref.ProgrammeID != progAID ||
		ref.ProgrammeSlug != "go-backend-development" || ref.Number != 1 ||
		ref.Title != "Go Lesson One" || !ref.Published {
		t.Fatalf("unexpected LessonRef: %+v", ref)
	}
	var raw map[string]any
	if err := json.Unmarshal(env.Data, &raw); err != nil {
		t.Fatalf("decode raw ref: %v", err)
	}
	if _, ok := raw["body"]; ok {
		t.Fatalf("LessonRef must not include body, got keys %v", keysOf(raw))
	}

	// 404 for an unknown (well-formed) UUID.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/lessons/99999999-9999-9999-9999-999999999999", nil, bearer(userTok))
	mustCatalogueStatus(t, rec, 404)

	// 404 for a malformed id.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/lessons/not-a-uuid", nil, bearer(userTok))
	mustCatalogueStatus(t, rec, 404)
}

// TestListProgrammeLessons covers GET
// /api/v1/catalogue/programmes/{slug}/lessons: 401 without a token,
// 200 with the programme's lessons in catalogue order (course
// ordering, then lesson number) and no bodies, 404 for an unknown
// programme slug.
func TestListProgrammeLessons(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	userTok := mintToken(t, "USER", []string{"go-backend-development"}, nil)

	// 401 without a token.
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/go-backend-development/lessons", nil, nil)
	mustCatalogueStatus(t, rec, 401)

	// 200: GO101 lessons 1–3, then GO206 lessons 1 and 3.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/go-backend-development/lessons", nil, bearer(userTok))
	env := mustCatalogueStatus(t, rec, 200)
	var refs []*LessonRef
	if err := json.Unmarshal(env.Data, &refs); err != nil {
		t.Fatalf("decode LessonRefs: %v", err)
	}
	want := []struct {
		id, courseSlug string
		number         int
	}{
		{"e1111111-1111-1111-1111-111111111111", "go101", 1},
		{"e2222222-2222-2222-2222-222222222222", "go101", 2},
		{"e3333333-3333-3333-3333-333333333333", "go101", 3},
		{"e4444444-4444-4444-4444-444444444444", "go206", 1},
		{"e5555555-5555-5555-5555-555555555555", "go206", 3},
	}
	if len(refs) != len(want) {
		t.Fatalf("got %d lessons, want %d", len(refs), len(want))
	}
	for i, w := range want {
		if refs[i].ID != w.id || refs[i].CourseSlug != w.courseSlug || refs[i].Number != w.number {
			t.Fatalf("lesson %d = %+v, want id %s course %s number %d", i, refs[i], w.id, w.courseSlug, w.number)
		}
		if refs[i].ProgrammeSlug != "go-backend-development" {
			t.Fatalf("lesson %d programme_slug = %q", i, refs[i].ProgrammeSlug)
		}
	}
	if strings.Contains(string(env.Data), `"body"`) {
		t.Fatalf("lesson list must not include bodies: %s", string(env.Data))
	}

	// 404 for an unknown programme slug.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/no-such-programme/lessons", nil, bearer(userTok))
	mustCatalogueStatus(t, rec, 404)
}

// TestGetCourseByID covers GET /api/v1/catalogue/courses/by-id/{id}:
// 401 without a token, 200 with the course for a known id, 404 for an
// unknown UUID and for a malformed id.
func TestGetCourseByID(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	userTok := mintToken(t, "USER", nil, nil)

	// 401 without a token.
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/by-id/"+courseGo101ID, nil, nil)
	mustCatalogueStatus(t, rec, 401)

	// 200 for a known course.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/by-id/"+courseGo101ID, nil, bearer(userTok))
	env := mustCatalogueStatus(t, rec, 200)
	var course Course
	if err := json.Unmarshal(env.Data, &course); err != nil {
		t.Fatalf("decode Course: %v", err)
	}
	if course.ID != courseGo101ID || course.Slug != "go101" || course.ProgrammeID != progAID || course.Code != "GO101" {
		t.Fatalf("unexpected Course: %+v", course)
	}

	// 404 for an unknown (well-formed) UUID.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/by-id/99999999-9999-9999-9999-999999999999", nil, bearer(userTok))
	mustCatalogueStatus(t, rec, 404)

	// 404 for a malformed id.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/courses/by-id/not-a-uuid", nil, bearer(userTok))
	mustCatalogueStatus(t, rec, 404)
}

// TestGetProgrammeByID covers GET /api/v1/catalogue/programmes/by-id/{id}:
// 401 without a token, 200 with the programme for a known id (including
// an unpublished programme — an enrolment in one is still an
// enrolment), 404 for an unknown UUID and for a malformed id.
func TestGetProgrammeByID(t *testing.T) {
	srv, _ := newCatalogueTestServer()
	userTok := mintToken(t, "USER", nil, nil)

	// 401 without a token.
	rec := doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/by-id/"+progAID, nil, nil)
	mustCatalogueStatus(t, rec, 401)

	// 200 for a known programme.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/by-id/"+progAID, nil, bearer(userTok))
	env := mustCatalogueStatus(t, rec, 200)
	var prog Programme
	if err := json.Unmarshal(env.Data, &prog); err != nil {
		t.Fatalf("decode Programme: %v", err)
	}
	if prog.ID != progAID || prog.Slug != "go-backend-development" || prog.Title != "Go Backend Development" {
		t.Fatalf("unexpected Programme: %+v", prog)
	}

	// 200 for an unpublished programme too.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/by-id/"+progHiddenID, nil, bearer(userTok))
	env = mustCatalogueStatus(t, rec, 200)
	var hidden Programme
	if err := json.Unmarshal(env.Data, &hidden); err != nil {
		t.Fatalf("decode hidden Programme: %v", err)
	}
	if hidden.Slug != "hidden-programme" {
		t.Fatalf("unexpected hidden Programme: %+v", hidden)
	}

	// 404 for an unknown (well-formed) UUID.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/by-id/99999999-9999-9999-9999-999999999999", nil, bearer(userTok))
	mustCatalogueStatus(t, rec, 404)

	// 404 for a malformed id.
	rec = doCatalogueReq(t, srv, "GET", "/api/v1/catalogue/programmes/by-id/not-a-uuid", nil, bearer(userTok))
	mustCatalogueStatus(t, rec, 404)
}

func keysOf(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
