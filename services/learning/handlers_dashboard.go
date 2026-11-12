// Dashboard handler (Worker C, Phase 3).
//
// GET /api/v1/learning/dashboard: resume target (next incomplete
// session across enrolled programmes), per-programme progress, and
// capstone + certificate state. JSON shapes match
// docs/api/learning.yaml (Dashboard, ResumeTarget,
// ProgrammeProgressSummary, CapstoneState, CertificateState).
package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// ResumeTarget is the next incomplete lesson for a programme (or for
// the whole dashboard): the lesson to continue with, with the
// frontend route that opens it.
type ResumeTarget struct {
	ProgrammeSlug string `json:"programme_slug"`
	CourseSlug    string `json:"course_slug"`
	LessonNumber  int    `json:"lesson_number"`
	LessonTitle   string `json:"lesson_title"`
	LessonURL     string `json:"lesson_url"`
}

// ProgrammeProgressSummary is one enrolled programme's progress on
// the dashboard. CurrentLesson is the programme's own resume target,
// or null when every session in the programme is complete.
type ProgrammeProgressSummary struct {
	ProgrammeSlug     string        `json:"programme_slug"`
	ProgressPercent   float64       `json:"progress_percent"`
	CompletedSessions int           `json:"completed_sessions"`
	TotalSessions     int           `json:"total_sessions"`
	CurrentLesson     *ResumeTarget `json:"current_lesson"`
}

// CapstoneState is the dashboard's capstone summary for the first
// enrolled programme that has modules. The capstone is the
// programme's last module by ordering (the catalogue's
// CapstoneSummary convention). CapstoneScore is null until the
// capstone course has been graded; CapstonePassed applies the
// capstone's 75% threshold, not the usual 70%.
type CapstoneState struct {
	CourseSlug      string   `json:"course_slug"`
	MilestonesDone  int      `json:"milestones_done"`
	MilestonesTotal int      `json:"milestones_total"`
	CapstoneScore   *float64 `json:"capstone_score"`
	CapstonePassed  bool     `json:"capstone_passed"`
	Graded          bool     `json:"graded"`
}

// CertificateState is a placeholder ONLY. Certificates are a
// post-launch feature: this field must never be read as saying a
// certificate exists or is available.
type CertificateState struct {
	Available bool   `json:"available"`
	Note      string `json:"note"`
}

// DashboardResponse is the GET /dashboard data envelope. ResumeTarget
// and CapstoneState are null when there is nothing to resume / no
// enrolled programme with modules; Programmes is [] (never null)
// when the caller has no enrolments.
type DashboardResponse struct {
	ResumeTarget     *ResumeTarget              `json:"resume_target"`
	Programmes       []ProgrammeProgressSummary `json:"programmes"`
	CapstoneState    *CapstoneState             `json:"capstone_state"`
	CertificateState CertificateState           `json:"certificate_state"`
}

// lessonURL is the frontend route that opens a lesson, matching the
// current app's /courses/{course_slug}/sessions/{number} shape.
func lessonURL(l *LessonRef) string {
	return fmt.Sprintf("/courses/%s/sessions/%d", l.CourseSlug, l.Number)
}

// isCatalogueNotFound reports whether err is a catalogue 404 (the
// programme/lesson does not exist or is not visible to the caller).
func isCatalogueNotFound(err error) bool {
	var ce *CatalogueError
	return errors.As(err, &ce) && ce.Status == http.StatusNotFound
}

// enrolledProgramme is one of the caller's enrolments resolved to its
// catalogue programme and lesson list, in catalogue order.
type enrolledProgramme struct {
	enrolment *Enrolment
	ref       *ProgrammeRef
	lessons   []*LessonRef
}

// loadEnrolledProgrammes resolves the caller's enrolments (oldest
// first) to catalogue programmes + lessons. Enrolments are returned
// in enrolment creation order, earliest first — the resume target
// scans them in that order.
//
// Programme slugs come from the access token's enrolled[] claim (the
// plan's cached copy, §5): the learning service stores programme
// IDs, the catalogue addresses programmes by slug, and the token is
// the bridge between the two — the CatalogueClient contract has no
// lookup by programme ID. An enrolment whose slug is missing from
// the token (stale token, or a manual grant made after the token was
// issued) falls back to a slug recovered from one of the user's
// completed lessons via GetLesson. An enrolment that still cannot be
// resolved is skipped (logged) rather than failing the whole
// dashboard — it reappears once the token refreshes to include the
// slug. A brand-new enrolment on a stale token with zero completed
// sessions therefore does not appear until the token refreshes.
func (s *Server) loadEnrolledProgrammes(ctx context.Context, authHeader string, claims *auth.Claims, enrolments []*Enrolment, completed []*SessionProgress) ([]*enrolledProgramme, error) {
	// Enrolment order: oldest first (the store already orders this
	// way; sort defensively so fakes and future stores agree).
	sort.Slice(enrolments, func(i, j int) bool {
		if !enrolments[i].CreatedAt.Equal(enrolments[j].CreatedAt) {
			return enrolments[i].CreatedAt.Before(enrolments[j].CreatedAt)
		}
		return enrolments[i].ProgrammeID.String() < enrolments[j].ProgrammeID.String()
	})

	// Resolve slugs from the token first, caching the programme ref
	// per programme id.
	progByID := map[uuid.UUID]*ProgrammeRef{}
	for _, slug := range claims.Enrolled {
		ref, err := s.Catalogue.GetProgramme(ctx, slug, authHeader)
		if err != nil {
			if isCatalogueNotFound(err) {
				continue
			}
			return nil, err
		}
		progByID[ref.ID] = ref
	}

	// Fallback: recover a missing slug from a completed lesson. Each
	// completed lesson is looked up at most once; a programme whose
	// slug is already known is not fetched again.
	lessonByID := map[uuid.UUID]*LessonRef{}
	slugResolved := func(programmeID uuid.UUID) bool {
		_, ok := progByID[programmeID]
		return ok
	}
	for _, p := range completed {
		lesson, ok := lessonByID[p.LessonID]
		if !ok {
			l, err := s.Catalogue.GetLesson(ctx, p.LessonID, authHeader)
			if err != nil {
				if isCatalogueNotFound(err) {
					continue
				}
				return nil, err
			}
			lesson = l
			lessonByID[p.LessonID] = lesson
		}
		if slugResolved(lesson.ProgrammeID) {
			continue
		}
		ref, err := s.Catalogue.GetProgramme(ctx, lesson.ProgrammeSlug, authHeader)
		if err != nil {
			if isCatalogueNotFound(err) {
				continue
			}
			return nil, err
		}
		progByID[ref.ID] = ref
	}

	out := make([]*enrolledProgramme, 0, len(enrolments))
	for _, enr := range enrolments {
		ref, ok := progByID[enr.ProgrammeID]
		if !ok {
			s.Log.Warn("dashboard: enrolment has no resolvable programme slug; skipping",
				"user_id", enr.UserID, "programme_id", enr.ProgrammeID)
			continue
		}
		lessons, err := s.Catalogue.ListProgrammeLessons(ctx, ref.Slug, authHeader)
		if err != nil {
			if isCatalogueNotFound(err) {
				lessons = []*LessonRef{}
			} else {
				return nil, err
			}
		}
		if lessons == nil {
			lessons = []*LessonRef{}
		}
		out = append(out, &enrolledProgramme{enrolment: enr, ref: ref, lessons: lessons})
	}
	return out, nil
}

// GetDashboard handles GET /api/v1/learning/dashboard.
func (s *Server) GetDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, claims, ok := s.currentUserID(w, r)
	if !ok {
		return
	}
	authHeader := r.Header.Get("Authorization")

	enrolments, err := s.Store.ListEnrolmentsByUser(ctx, userID)
	if err != nil {
		s.Log.Error("dashboard: list enrolments failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load enrolments", http.StatusInternalServerError, nil)
		return
	}
	completed, err := s.Store.ListSessionProgress(ctx, userID)
	if err != nil {
		s.Log.Error("dashboard: list progress failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load progress", http.StatusInternalServerError, nil)
		return
	}
	programmes, err := s.loadEnrolledProgrammes(ctx, authHeader, claims, enrolments, completed)
	if err != nil {
		s.Log.Error("dashboard: catalogue lookup failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load enrolled programmes", http.StatusInternalServerError, nil)
		return
	}

	done := make(map[uuid.UUID]bool, len(completed))
	for _, p := range completed {
		done[p.LessonID] = true
	}

	resp := DashboardResponse{
		Programmes:       []ProgrammeProgressSummary{},
		CertificateState: CertificateState{Available: false, Note: "Certificates are a post-launch feature."},
	}
	for _, ep := range programmes {
		total := len(ep.lessons)
		n := 0
		var current *ResumeTarget
		for _, l := range ep.lessons {
			if done[l.ID] {
				n++
				continue
			}
			if current == nil {
				current = &ResumeTarget{
					ProgrammeSlug: ep.ref.Slug,
					CourseSlug:    l.CourseSlug,
					LessonNumber:  l.Number,
					LessonTitle:   l.Title,
					LessonURL:     lessonURL(l),
				}
			}
		}
		percent := 0.0
		if total > 0 {
			percent = math.Round(float64(n)/float64(total)*100*100) / 100
		}
		resp.Programmes = append(resp.Programmes, ProgrammeProgressSummary{
			ProgrammeSlug:     ep.ref.Slug,
			ProgressPercent:   percent,
			CompletedSessions: n,
			TotalSessions:     total,
			CurrentLesson:     current,
		})
		// The dashboard resume target is the first incomplete lesson
		// across enrolled programmes, in enrolment order.
		if resp.ResumeTarget == nil && current != nil {
			resp.ResumeTarget = current
		}
	}

	// Capstone state: the first enrolled programme that has modules.
	// The capstone is its last module by ordering.
	milestones, err := s.Store.ListMilestones(ctx, userID)
	if err != nil {
		s.Log.Error("dashboard: list milestones failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load milestones", http.StatusInternalServerError, nil)
		return
	}
	doneMilestones := make(map[string]bool, len(milestones))
	for _, m := range milestones {
		if m.Done {
			doneMilestones[m.Key] = true
		}
	}
	for _, ep := range programmes {
		if len(ep.ref.Modules) == 0 {
			continue
		}
		capstone := ep.ref.Modules[0]
		for _, m := range ep.ref.Modules[1:] {
			if m.Ordering >= capstone.Ordering {
				capstone = m
			}
		}
		md := 0
		for _, k := range CapstoneMilestoneKeys {
			if doneMilestones[k] {
				md++
			}
		}
		cs := &CapstoneState{
			CourseSlug:      capstone.Slug,
			MilestonesDone:  md,
			MilestonesTotal: CapstoneMilestoneTotal,
		}
		if score, err := s.Store.GetScore(ctx, userID, capstone.ID); err == nil {
			v := score.WeightedTotal
			cs.CapstoneScore = &v
			cs.Graded = true
			cs.CapstonePassed = score.WeightedTotal >= CapstonePassMark
		} else if !errors.Is(err, ErrNotFound) {
			s.Log.Error("dashboard: get capstone score failed", "user_id", userID, "error", err)
			apierr.WriteError(w, apierr.CodeInternal, "could not load capstone score", http.StatusInternalServerError, nil)
			return
		}
		resp.CapstoneState = cs
		break
	}

	apierr.WriteData(w, http.StatusOK, resp)
}
