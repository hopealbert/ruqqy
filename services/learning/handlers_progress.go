package main

import (
	"math"
	"net/http"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// CompleteSession handles POST /sessions/{lessonId}/complete.
//
// Steps, in order:
//  1. lessonId must parse as a UUID, else 400.
//  2. The lesson is validated via the catalogue (GetLesson), with the
//     incoming Authorization header forwarded: catalogue 404 → 404
//     "lesson not found"; catalogue unreachable → 503.
//  3. Enrolment check: the lesson's programme must have an enrolment
//     row for the user (ErrNotFound → 403), or the caller is ADMIN.
//     The platform override (User.access) is handled at migration
//     time — the Phase 6 migrator builds enrolment rows for
//     access=true users (schema doc §3) — so there is no separate
//     override path here.
//  4. CompleteSession (idempotent); 201 with the SessionProgress.
//
// An Idempotency-Key header is accepted and otherwise ignored:
// duplicate completes are naturally idempotent via the store's
// UNIQUE (user_id, lesson_id) constraint, so no key store is built.
func (s *Server) CompleteSession(w http.ResponseWriter, r *http.Request) {
	userID, claims, ok := s.currentUserID(w, r)
	if !ok {
		return
	}
	lessonID, err := uuid.Parse(r.PathValue("lessonId"))
	if err != nil {
		writeValidationError(w, []fieldError{{Field: "lessonId", Message: "lessonId must be a uuid"}})
		return
	}

	lesson, err := s.Catalogue.GetLesson(r.Context(), lessonID, r.Header.Get("Authorization"))
	if err != nil {
		s.writeCatalogueError(w, err, "lesson not found")
		return
	}

	allowed, err := s.hasProgrammeAccess(r.Context(), claims, userID, lesson.ProgrammeID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !allowed {
		apierr.WriteError(w, apierr.CodeForbidden, "enrolment in this programme is required", http.StatusForbidden, nil)
		return
	}

	progress, err := s.Store.CompleteSession(r.Context(), userID, lessonID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	// Event (structured log only; the outbox is deferred to Phase 5,
	// same as the catalogue service in Phase 2).
	s.Log.Info("lesson.completed",
		"user_id", userID.String(),
		"lesson_id", lessonID.String(),
		"course_id", lesson.CourseID.String(),
		"programme_id", lesson.ProgrammeID.String(),
		"lesson_number", lesson.Number,
	)
	apierr.WriteData(w, http.StatusCreated, progress)
}

// CompleteMilestone handles POST /milestones/{id}/complete.
//
// The {id} path segment is the milestone KEY (e.g. go101-week-2),
// not a UUID — ported from src/app/api/progress/milestone/route.ts,
// where the body key is the milestoneKey. Any signed-in user marks
// their OWN milestone; the call is idempotent; success is 201 with
// the MilestoneProgress.
//
// DIVERGENCE FROM THE BRIEF (verified from the route file): the brief
// says "no enrolment check (matches the current app)", but the
// current app DOES gate this route — it returns 403 unless
// userHasAccess (any completed order, or the ADMIN/access platform
// override). This handler ports the current app faithfully: the
// caller needs at least one enrolment row (or ADMIN). hasAnyEnrolment
// is the post-migration equivalent of userHasAccess, since the
// migrator builds enrolment rows for access=true users. If the
// coordinator decides milestones should be ungated, delete the
// hasAnyEnrolment block below — it is the only gate.
func (s *Server) CompleteMilestone(w http.ResponseWriter, r *http.Request) {
	userID, claims, ok := s.currentUserID(w, r)
	if !ok {
		return
	}
	key := r.PathValue("id")
	if key == "" {
		writeValidationError(w, []fieldError{{Field: "id", Message: "milestone key is required"}})
		return
	}

	allowed, err := s.hasAnyEnrolment(r.Context(), claims, userID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !allowed {
		apierr.WriteError(w, apierr.CodeForbidden, "enrolment required", http.StatusForbidden, nil)
		return
	}

	progress, err := s.Store.CompleteMilestone(r.Context(), userID, key)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	// Event (structured log only; outbox deferred to Phase 5).
	s.Log.Info("milestone.completed",
		"user_id", userID.String(),
		"milestone_key", key,
	)
	apierr.WriteData(w, http.StatusCreated, progress)
}

// moduleProgress is one row of a GetProgrammeProgress response.
type moduleProgress struct {
	CourseSlug        string  `json:"course_slug"`
	CourseTitle       string  `json:"course_title"`
	CompletedSessions int     `json:"completed_sessions"`
	TotalSessions     int     `json:"total_sessions"`
	ProgressPercent   float64 `json:"progress_percent"`
}

// programmeProgressResponse is the GET /programmes/{slug}/progress
// response: the spec's ProgrammeProgress shape.
type programmeProgressResponse struct {
	ProgrammeSlug string           `json:"programme_slug"`
	Modules       []moduleProgress `json:"modules"`
}

// GetProgrammeProgress handles GET /programmes/{slug}/progress.
//
// The programme is resolved via the catalogue (404 when missing);
// the caller must be enrolled in it (403 otherwise, unless ADMIN).
// Per-module progress comes from the catalogue's lesson list
// (totals) and the user's session progress (completed). Only
// published lessons count toward totals — an unpublished lesson is
// not learnable — and a completed session counts only when its
// lesson is among the programme's published lessons. Module order
// follows the catalogue's lesson order (course ordering, then
// lesson number). Course titles come from the programme's module
// list, already fetched with the programme (a missing title falls
// back to the course slug).
func (s *Server) GetProgrammeProgress(w http.ResponseWriter, r *http.Request) {
	userID, claims, ok := s.currentUserID(w, r)
	if !ok {
		return
	}
	slug := r.PathValue("slug")
	if slug == "" {
		apierr.WriteError(w, apierr.CodeNotFound, "programme not found", http.StatusNotFound, nil)
		return
	}

	programme, err := s.Catalogue.GetProgramme(r.Context(), slug, r.Header.Get("Authorization"))
	if err != nil {
		s.writeCatalogueError(w, err, "programme not found")
		return
	}

	allowed, err := s.hasProgrammeAccess(r.Context(), claims, userID, programme.ID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !allowed {
		apierr.WriteError(w, apierr.CodeForbidden, "enrolment in this programme is required", http.StatusForbidden, nil)
		return
	}

	lessons, err := s.Catalogue.ListProgrammeLessons(r.Context(), slug, r.Header.Get("Authorization"))
	if err != nil {
		s.writeCatalogueError(w, err, "programme not found")
		return
	}
	completed, err := s.Store.ListSessionProgress(r.Context(), userID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	completedIDs := make(map[uuid.UUID]struct{}, len(completed))
	for _, c := range completed {
		completedIDs[c.LessonID] = struct{}{}
	}

	// Group published lessons by course, preserving the catalogue's
	// first-seen course order.
	type moduleAcc struct {
		courseID   uuid.UUID
		courseSlug string
		total      int
		completed  int
	}
	var order []uuid.UUID
	byCourse := make(map[uuid.UUID]*moduleAcc)
	for _, l := range lessons {
		if !l.Published {
			continue
		}
		acc, seen := byCourse[l.CourseID]
		if !seen {
			acc = &moduleAcc{courseID: l.CourseID, courseSlug: l.CourseSlug}
			byCourse[l.CourseID] = acc
			order = append(order, l.CourseID)
		}
		acc.total++
		if _, done := completedIDs[l.ID]; done {
			acc.completed++
		}
	}

	modules := make([]moduleProgress, 0, len(order))
	titles := make(map[uuid.UUID]string, len(programme.Modules))
	for _, m := range programme.Modules {
		titles[m.ID] = m.Title
	}
	for _, courseID := range order {
		acc := byCourse[courseID]
		percent := 0.0
		if acc.total > 0 {
			percent = math.Round(float64(acc.completed)/float64(acc.total)*100*100) / 100
		}
		title := acc.courseSlug
		if t, ok := titles[courseID]; ok && t != "" {
			title = t
		}
		modules = append(modules, moduleProgress{
			CourseSlug:        acc.courseSlug,
			CourseTitle:       title,
			CompletedSessions: acc.completed,
			TotalSessions:     acc.total,
			ProgressPercent:   percent,
		})
	}

	apierr.WriteData(w, http.StatusOK, programmeProgressResponse{
		ProgrammeSlug: slug,
		Modules:       modules,
	})
}
