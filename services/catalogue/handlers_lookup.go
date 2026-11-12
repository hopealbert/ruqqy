// Lesson lookup handlers for service-to-service use (Phase 3).
//
// The catalogue API exposes no lesson-by-UUID lookup and no lesson
// list, but the learning service cannot validate lesson ids or build
// a resume pointer without them. These two read-only, additive
// endpoints fill that gap:
//
//   - GET /api/v1/catalogue/lessons/{id} — one lesson's metadata,
//     WITHOUT the body.
//   - GET /api/v1/catalogue/programmes/{slug}/lessons — all lessons
//     of a programme in catalogue order (course ordering, then lesson
//     number), metadata without bodies.
//   - GET /api/v1/catalogue/courses/by-id/{id} — one course by UUID,
//     any published state (the learning service validates score
//     course ids against it, exactly like the current app, whose
//     course lookup had no published filter).
//
// All are authenticated-only (withAuth); enrolment is NOT enforced
// here — the learning service enforces it itself, and needs the
// metadata (including the published flag) to do so. A missing lesson,
// programme or course is 404; a malformed id is 404 as well.
package main

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// GetLessonByID handles GET /api/v1/catalogue/lessons/{id}.
func (s *Server) GetLessonByID(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	ref, err := s.Store.GetLessonByID(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, ref)
}

// ListProgrammeLessons handles GET /api/v1/catalogue/programmes/{slug}/lessons.
func (s *Server) ListProgrammeLessons(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	// Programme existence is checked with the admin view so an
	// unpublished programme still resolves for enrolled learners;
	// a missing slug is 404 either way.
	detail, err := s.Store.GetProgrammeBySlugAdmin(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	refs, err := s.Store.ListProgrammeLessons(r.Context(), detail.ID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if refs == nil {
		refs = []*LessonRef{}
	}
	apierr.WriteData(w, http.StatusOK, refs)
}

// GetProgrammeByID handles GET /api/v1/catalogue/programmes/by-id/{id}.
// Added for the learning service's internal enrolment listing (Phase 4,
// Worker B): identity asks learning for a user's enrolments, and learning
// stores programme_id only, so it resolves each id to a slug here.
// Returns the full Programme (any published state — an enrolment in an
// unpublished programme is still an enrolment). Authenticated-only; a
// malformed id is 404.
//
// Routing note: this path is NOT registered on the ServeMux in
// server.go — `GET /programmes/by-id/{id}` overlaps
// `GET /programmes/{slug}/lessons` (both match
// `/programmes/by-id/lessons`) and neither pattern is more specific,
// so the ServeMux panics at registration. Handler() dispatches it in
// front of the mux instead; the id is parsed from the URL path here,
// not from PathValue.
func (s *Server) GetProgrammeByID(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/catalogue/programmes/by-id/")
	if id == "" || strings.Contains(id, "/") {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	if _, err := uuid.Parse(id); err != nil {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	prog, err := s.Store.GetProgrammeByID(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, prog)
}

// GetCourseByID handles GET /api/v1/catalogue/courses/by-id/{id}.
// Added for the learning service's scores handlers (Phase 3, Worker
// B): a score write arrives with a course UUID, and the handler needs
// the course's programme id and slug. Returns the full Course; the
// caller decodes the subset it needs. Authenticated-only; a malformed
// id is 404.
func (s *Server) GetCourseByID(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	course, err := s.Store.GetCourseByID(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	// Phase 3 owns progress; the field must stay null.
	course.ProgressSummary = nil
	apierr.WriteData(w, http.StatusOK, course)
}
