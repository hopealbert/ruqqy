// Public and gated read handlers for the catalogue service (Phase 2).
//
// These replace the read stubs in handlers.go. Visibility rules:
//   - Public getters return published rows only (enforced by the store;
//     unpublished reads as ErrNotFound → 404).
//   - GetLesson returns a lesson regardless of published state, so the
//     handler enforces the published gate itself: unpublished → 404.
//   - Gated reads require an authenticated caller (401 when withAuth
//     let no claims through — the gateway's public group does not
//     enforce auth, so the service must). Enrolment is resolved from
//     the token's enrolled[] claim, which holds programme slugs.
//   - GetCourse is authenticated-only in Phase 2: any signed-in caller
//     may read a published module overview; progress_summary is always
//     null until Phase 3 (learning service owns progress).
//   - Lists answer {"data": [...], "next_cursor": <string|null>}:
//     next_cursor is null when there is no further page.
package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// pagedEnvelope is the success envelope for paginated lists: the spec
// puts next_cursor at the top level next to data (null when there is
// no further page). apierr.WriteData only writes {"data": ...}, so
// list handlers use this shape via apierr.WriteJSON instead.
type pagedEnvelope struct {
	Data       any     `json:"data"`
	NextCursor *string `json:"next_cursor"`
}

// writePaged writes a paginated list response. An empty next cursor
// from the store means "no further page" and is rendered as null.
func writePaged(w http.ResponseWriter, data any, nextCursor string) {
	var nc *string
	if nextCursor != "" {
		nc = &nextCursor
	}
	apierr.WriteJSON(w, http.StatusOK, pagedEnvelope{Data: data, NextCursor: nc})
}

// --- Public reads ---

// ListProgrammes handles GET /api/v1/catalogue/programmes.
func (s *Server) ListProgrammes(w http.ResponseWriter, r *http.Request) {
	cursor, limit := parsePagination(r)
	programmes, nextCursor, err := s.Store.ListProgrammes(r.Context(), cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if programmes == nil {
		programmes = []*Programme{}
	}
	writePaged(w, programmes, nextCursor)
}

// GetProgramme handles GET /api/v1/catalogue/programmes/{slug}.
func (s *Server) GetProgramme(w http.ResponseWriter, r *http.Request) {
	detail, err := s.Store.GetProgrammeBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if detail.Modules == nil {
		detail.Modules = []Course{}
	}
	apierr.WriteData(w, http.StatusOK, detail)
}

// GetPreviewLesson handles GET /api/v1/catalogue/programmes/{slug}/preview/{n}.
// Only n = 1 or 2 of the programme's first module (lowest ordering)
// are public; anything else is 404.
func (s *Server) GetPreviewLesson(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 || n > 2 {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	detail, err := s.Store.GetProgrammeBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if len(detail.Modules) == 0 {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	lesson, err := s.Store.GetLesson(r.Context(), detail.Modules[0].ID, n)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !lesson.Published {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	apierr.WriteData(w, http.StatusOK, lesson)
}

// Search handles GET /api/v1/catalogue/search?q=. q is required.
func (s *Server) Search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		apierr.WriteError(w, apierr.CodeValidationFailed, "q query parameter is required", http.StatusBadRequest, nil)
		return
	}
	_, limit := parsePagination(r)
	results, err := s.Store.Search(r.Context(), q, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	// Normalise nil groups to empty arrays so the shape is stable.
	if results.Programmes == nil {
		results.Programmes = []Programme{}
	}
	if results.Courses == nil {
		results.Courses = []Course{}
	}
	if results.Lessons == nil {
		results.Lessons = []Lesson{}
	}
	if results.Pathways == nil {
		results.Pathways = []Pathway{}
	}
	if results.Articles == nil {
		results.Articles = []any{}
	}
	apierr.WriteData(w, http.StatusOK, results)
}

// ListPathways handles GET /api/v1/catalogue/pathways.
func (s *Server) ListPathways(w http.ResponseWriter, r *http.Request) {
	cursor, limit := parsePagination(r)
	pathways, nextCursor, err := s.Store.ListPathways(r.Context(), cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if pathways == nil {
		pathways = []*Pathway{}
	}
	writePaged(w, pathways, nextCursor)
}

// GetPathway handles GET /api/v1/catalogue/pathways/{slug}.
func (s *Server) GetPathway(w http.ResponseWriter, r *http.Request) {
	pathway, err := s.Store.GetPathwayBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, pathway)
}

// --- Gated reads ---

// GetProgrammeDocument handles GET /api/v1/catalogue/programmes/{slug}/documents/{docSlug}.
// Allowed when the caller is ADMIN, holds a MANAGE_COURSES grant for
// the programme, or is enrolled in the programme. An unpublished
// programme reads as 404 to anyone who is not allowed in (so its
// existence is not leaked); allowed callers still get 404 for an
// unknown doc slug or an unpublished document.
func (s *Server) GetProgrammeDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	slug := r.PathValue("slug")
	detail, err := s.Store.GetProgrammeBySlugAdmin(r.Context(), slug)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	allowed := claims.Role == "ADMIN" ||
		requireGrant(claims, "MANAGE_COURSES", detail.ID) ||
		enrolledContains(claims.Enrolled, slug)
	if !detail.Published && !allowed {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	if !allowed {
		apierr.WriteError(w, apierr.CodeForbidden, "enrolment required", http.StatusForbidden, nil)
		return
	}
	doc, err := s.Store.GetProgrammeDocument(r.Context(), detail.ID, r.PathValue("docSlug"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, doc)
}

// GetCourse handles GET /api/v1/catalogue/courses/{slug}.
// Authenticated-only in Phase 2; progress_summary stays null.
func (s *Server) GetCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	course, err := s.Store.GetCourseBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	// Phase 3 owns progress; the field must stay null.
	course.ProgressSummary = nil
	apierr.WriteData(w, http.StatusOK, course)
}

// GetLesson handles GET /api/v1/catalogue/courses/{slug}/lessons/{n}.
// Allowed when the caller is enrolled in the course's programme, is
// ADMIN / holds a MANAGE_COURSES grant for the programme, or the
// lesson is a public preview (n in {1,2} of the programme's first
// module). Otherwise 403. A missing or unpublished lesson is 404.
func (s *Server) GetLesson(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	course, err := s.Store.GetCourseBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	programme, err := s.Store.GetProgrammeByID(r.Context(), course.ProgrammeID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	lesson, err := s.Store.GetLesson(r.Context(), course.ID, n)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !lesson.Published {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	if claims.Role == "ADMIN" ||
		requireGrant(claims, "MANAGE_COURSES", course.ProgrammeID) ||
		enrolledContains(claims.Enrolled, programme.Slug) ||
		isPreviewLesson(s, r, programme.Slug, course.ID, n) {
		apierr.WriteData(w, http.StatusOK, lesson)
		return
	}
	apierr.WriteError(w, apierr.CodeForbidden, "enrolment required", http.StatusForbidden, nil)
}

// enrolledContains reports whether slugs contains slug.
func enrolledContains(slugs []string, slug string) bool {
	for _, s := range slugs {
		if s == slug {
			return true
		}
	}
	return false
}

// isPreviewLesson reports whether lesson n of courseID is a public
// preview: n in {1,2} and the course is the first module (lowest
// ordering) of its programme. A programme that cannot be loaded as a
// published programme is not previewable.
func isPreviewLesson(s *Server, r *http.Request, programmeSlug, courseID string, n int) bool {
	if n != 1 && n != 2 {
		return false
	}
	detail, err := s.Store.GetProgrammeBySlug(r.Context(), programmeSlug)
	if err != nil {
		return false
	}
	return len(detail.Modules) > 0 && detail.Modules[0].ID == courseID
}
