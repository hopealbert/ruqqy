// Package main is the Ruqqi Academy learning service (Phase 3).
//
// It owns enrolments, session/milestone progress and course scores,
// per REBUILD-BACKEND-PLAN.md §4.4 and
// docs/REBUILD-DATABASE-SCHEMA.md §3. The gateway forwards the full
// path (/api/v1/learning/...), so routes are registered with that
// prefix. Direct local access uses the same paths on the service port
// (default 8083).
//
// This file holds the API types. JSON shapes match docs/api/learning.yaml.
// Cross-service ids (user, programme, lesson, course, order) are
// plain UUID columns — no foreign keys across services (schema doc §0).
package main

import (
	"time"

	"github.com/google/uuid"
)

// Enrolment is one row of the enrolments table: a user's enrolment in
// a programme. OrderID is nil for manual (admin-granted) enrolments;
// GrantedBy is the admin who granted it, nil for order enrolments.
type Enrolment struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	ProgrammeID uuid.UUID  `json:"programme_id"`
	OrderID     *uuid.UUID `json:"order_id"`
	GrantedBy   *uuid.UUID `json:"granted_by"`
	CreatedAt   time.Time  `json:"created_at"`
}

// SessionProgress is one row of the session_progress table: a lesson
// the user has marked complete.
type SessionProgress struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	LessonID    uuid.UUID `json:"lesson_id"`
	CompletedAt time.Time `json:"completed_at"`
}

// MilestoneProgress is one row of the milestone_progress table: a
// capstone/programme milestone (e.g. 'go101-week-2') and whether it
// is done.
type MilestoneProgress struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Key       string    `json:"milestone_key"`
	Done      bool      `json:"done"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ScoreComponents is the four graded components of a course score.
// Each is a percentage (0–100).
type ScoreComponents struct {
	Exercises float64
	Quizzes   float64
	Project   float64
	Exam      float64
}

// CourseScore is one row of the course_scores table. CourseSlug is
// NOT a database column; handlers fill it from the catalogue when
// they return a score.
type CourseScore struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"user_id"`
	CourseID      uuid.UUID `json:"course_id"`
	CourseSlug    string    `json:"course_slug"`
	Exercises     float64   `json:"exercises"`
	Quizzes       float64   `json:"quizzes"`
	Project       float64   `json:"project"`
	Exam          float64   `json:"exam"`
	WeightedTotal float64   `json:"weighted_total"`
	Passed        bool      `json:"passed"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Score weights (schema doc §3, carried over from the old
// CourseScore maths): exercises 20, quizzes 15, project 35, exam 30.
// Pass threshold is a weighted total of 70. Probe: 80/70/90/60 → 76,
// pass.
//
// The maths itself lives in ComputeScore (scores.go, Worker B —
// ported from src/lib/progress.ts, where `passed` is computed from
// the UNROUNDED total); UpsertScore calls it.
