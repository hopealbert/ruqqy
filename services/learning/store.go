package main

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Sentinel errors. Handlers map these to the API error envelope; the
// store never writes HTTP responses.
var (
	// ErrNotFound is returned when the requested row does not exist
	// (GetEnrolment with no enrolment, GetScore with no score).
	ErrNotFound = errors.New("learning: not found")
	// ErrConflict is returned by CreateEnrolment when the user is
	// already enrolled in the programme (→ 409 CONFLICT).
	ErrConflict = errors.New("learning: already enrolled")
)

// Events: the plan (§4.4) names lesson.completed,
// milestone.completed, course.passed and capstone.graded as learning
// events. The first three are written to the outbox table (migration
// 000002) in the same transaction as the state change, and the shared
// relay (shared/relay, one goroutine in the service process) delivers
// them to the platform service's POST /events. lesson.completed and
// milestone.completed fire once per fresh completion (a repeat call
// returns the existing row and writes no second event); course.passed
// fires once per pass transition (a re-grade of an already-passing
// score writes no second event). capstone.graded has no writer yet:
// no store method grades a capstone today.

// Store is the learning service's data layer.
//
// Pagination: cursor is opaque ("" = first page) and limit is
// clamped to 1..100 by the implementation (default 20) — see
// pagination.go. List methods return the caller's full set
// (enrolments, progress, milestones and scores are small per user)
// and take no cursor; handlers slice pages from them when the spec
// asks for cursor pagination.
type Store interface {
	// CreateEnrolment inserts an enrolment. orderID/grantedBy are nil
	// for manual grants (grantedBy is the granting admin). Returns
	// ErrConflict when the user is already enrolled in the programme.
	CreateEnrolment(ctx context.Context, userID, programmeID uuid.UUID, orderID *uuid.UUID, grantedBy *uuid.UUID) (*Enrolment, error)
	// GetEnrolment returns the user's enrolment in the programme, or
	// ErrNotFound when there is none.
	GetEnrolment(ctx context.Context, userID, programmeID uuid.UUID) (*Enrolment, error)
	// ListEnrolmentsByUser lists the user's enrolments, oldest first.
	ListEnrolmentsByUser(ctx context.Context, userID uuid.UUID) ([]*Enrolment, error)

	// CompleteSession marks a lesson complete. Idempotent: a repeat
	// call returns the existing row (same completed_at), it never
	// errors and never creates a second row.
	CompleteSession(ctx context.Context, userID, lessonID uuid.UUID) (*SessionProgress, error)
	// ListSessionProgress lists the user's completed sessions,
	// oldest first.
	ListSessionProgress(ctx context.Context, userID uuid.UUID) ([]*SessionProgress, error)

	// CompleteMilestone marks a milestone done. Idempotent: a repeat
	// call returns the existing row with done=true.
	CompleteMilestone(ctx context.Context, userID uuid.UUID, key string) (*MilestoneProgress, error)
	// ListMilestones lists the user's milestones, ordered by key.
	ListMilestones(ctx context.Context, userID uuid.UUID) ([]*MilestoneProgress, error)

	// UpsertScore stores the four components for a course, recomputing
	// the weighted total and pass state with ComputeScore (20/15/35/30,
	// pass at 70). A second call for the same user+course replaces the
	// components. Returns the stored row.
	UpsertScore(ctx context.Context, userID, courseID uuid.UUID, c ScoreComponents) (*CourseScore, error)
	// GetScore returns the user's score for a course, or ErrNotFound
	// when there is none.
	GetScore(ctx context.Context, userID, courseID uuid.UUID) (*CourseScore, error)
	// ListScores lists the user's scores, most recently updated first.
	ListScores(ctx context.Context, userID uuid.UUID) ([]*CourseScore, error)

	// Ping checks database reachability (used by /ready).
	Ping(ctx context.Context) error
}
