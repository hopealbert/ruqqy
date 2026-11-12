package main

import (
	"errors"
	"net/http"
	"sort"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// SubmitScore handles POST /scores.
//
// Body is ALL FOUR components at once — NOT the spec's
// single-component ScoreInput:
//
//	{"course_id": "<uuid>", "exercises": 0-100, "quizzes": 0-100,
//	 "project": 0-100, "exam": 0-100}
//
// That is the current route's behaviour
// (src/app/api/progress/score/route.ts upserts all four at once), and
// the spec's TODO asked exactly this question. docs/api/learning.yaml
// is updated to match. Each component must be present and a number
// 0–100, else 400; course_id must parse as a UUID, else 400.
//
// The course is resolved by UUID via the catalogue (GetCourse):
// unknown course_id → 404; the caller must be enrolled in the
// course's programme (403 otherwise, unless ADMIN). The score is the
// caller's OWN score — learners self-report, as in the current app
// (the spec's "who may write scores" TODO is answered by the current
// behaviour; grader-only writes would be a product decision, not a
// Phase 3 change). UpsertScore is idempotent; success is 201 with
// the CourseScore, CourseSlug filled from the catalogue.
//
// Events: a structured `course.passed` log line is emitted when the
// pass state flips false→true (outbox deferred to Phase 5; log lines
// only).
func (s *Server) SubmitScore(w http.ResponseWriter, r *http.Request) {
	userID, claims, ok := s.currentUserID(w, r)
	if !ok {
		return
	}

	var body struct {
		CourseID  string   `json:"course_id"`
		Exercises *float64 `json:"exercises"`
		Quizzes   *float64 `json:"quizzes"`
		Project   *float64 `json:"project"`
		Exam      *float64 `json:"exam"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	courseID, err := uuid.Parse(body.CourseID)
	if err != nil {
		details = append(details, fieldError{Field: "course_id", Message: "course_id must be a uuid"})
	}
	components := map[string]*float64{
		"exercises": body.Exercises,
		"quizzes":   body.Quizzes,
		"project":   body.Project,
		"exam":      body.Exam,
	}
	for name, v := range components {
		switch {
		case v == nil:
			details = append(details, fieldError{Field: name, Message: name + " is required"})
		case *v < 0 || *v > 100:
			details = append(details, fieldError{Field: name, Message: name + " must be between 0 and 100"})
		}
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	course, err := s.Catalogue.GetCourse(r.Context(), courseID, r.Header.Get("Authorization"))
	if err != nil {
		s.writeCatalogueError(w, err, "course not found")
		return
	}

	allowed, err := s.hasProgrammeAccess(r.Context(), claims, userID, course.ProgrammeID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !allowed {
		apierr.WriteError(w, apierr.CodeForbidden, "enrolment in this programme is required", http.StatusForbidden, nil)
		return
	}

	// Previous pass state, for the course.passed flip log. A lookup
	// failure here must not block the write — the upsert is the
	// source of truth — so errors are logged and treated as "not
	// previously passed".
	prevPassed := false
	if prev, err := s.Store.GetScore(r.Context(), userID, courseID); err == nil {
		prevPassed = prev.Passed
	} else if !errors.Is(err, ErrNotFound) {
		s.Log.Error("previous score lookup failed", "error", err, "user_id", userID.String(), "course_id", courseID.String())
	}

	score, err := s.Store.UpsertScore(r.Context(), userID, courseID, ScoreComponents{
		Exercises: *body.Exercises,
		Quizzes:   *body.Quizzes,
		Project:   *body.Project,
		Exam:      *body.Exam,
	})
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	// The store cannot fill CourseSlug (it has no catalogue access);
	// the handler fills it from the resolved course for the response.
	score.CourseSlug = course.Slug
	if score.Passed && !prevPassed {
		s.Log.Info("course.passed",
			"user_id", userID.String(),
			"course_id", courseID.String(),
			"course_slug", course.Slug,
			"weighted_total", score.WeightedTotal,
		)
	}
	apierr.WriteData(w, http.StatusCreated, score)
}

// ListScores handles GET /scores.
//
// Returns the caller's scores (all courses, course_slug filled),
// sorted by course_slug, with cursor pagination (?cursor=&limit=,
// default 20, max 100). The cursor is the course_slug of the last
// item on the previous page; a malformed cursor is treated as the
// first page (catalogue convention). Pagination is done in the
// handler because the Store returns the full list — the list is
// small (one row per course the user has scored, at most the
// programme's 12 modules in practice).
//
// Course slugs are filled per score via the catalogue (GetCourse):
// a 404 there (course removed after scoring) leaves the slug empty
// and is logged; any other catalogue failure is a 503.
func (s *Server) ListScores(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := s.currentUserID(w, r)
	if !ok {
		return
	}
	cursor, limit, ok := parsePagination(w, r)
	if !ok {
		return
	}

	scores, err := s.Store.ListScores(r.Context(), userID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if scores == nil {
		scores = []*CourseScore{}
	}
	for _, score := range scores {
		course, err := s.Catalogue.GetCourse(r.Context(), score.CourseID, r.Header.Get("Authorization"))
		if err != nil {
			if status, hasStatus := catalogueStatus(err); hasStatus && status == http.StatusNotFound {
				s.Log.Error("score references a missing course", "course_id", score.CourseID.String(), "user_id", userID.String())
				continue
			}
			s.writeCatalogueError(w, err, "course not found")
			return
		}
		score.CourseSlug = course.Slug
	}

	sort.SliceStable(scores, func(i, j int) bool {
		if scores[i].CourseSlug == scores[j].CourseSlug {
			return scores[i].CourseID.String() < scores[j].CourseID.String()
		}
		return scores[i].CourseSlug < scores[j].CourseSlug
	})

	// Resume after the cursor slug.
	start := 0
	if cursor != "" {
		if after, err := decodeCursor(cursor); err == nil {
			for start < len(scores) && scores[start].CourseSlug <= after {
				start++
			}
		}
		// Malformed cursor: start stays 0 (first page).
	}
	end := start + limit
	if end > len(scores) {
		end = len(scores)
	}
	page := scores[start:end]
	if page == nil {
		page = []*CourseScore{}
	}
	var next *string
	if end < len(scores) {
		encoded := encodeCursor(page[len(page)-1].CourseSlug)
		next = &encoded
	}
	apierr.WriteJSON(w, http.StatusOK, map[string]any{
		"data":        page,
		"next_cursor": next,
	})
}
