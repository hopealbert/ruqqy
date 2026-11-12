// Calendar handler (Worker C, Phase 3).
//
// GET /api/v1/learning/calendar: the study plan for the caller's
// enrolled programmes — one row per module with its 4-week window
// and session counts, plus the 11 project milestones with done
// state. JSON shapes match docs/api/learning.yaml (Calendar,
// CalendarModule, CalendarMilestone).
//
// The calendar is relative, matching the current app
// (src/app/calendar/page.tsx): week 1 starts the day the learner
// starts, so it carries no absolute dates. Week 13 and Week 26 are
// assessment weeks (the Semester 1 demo and the capstone defence).
package main

import (
	"net/http"
	"sort"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// CalendarModule is one enrolled module on the calendar: its
// 4-week window (see CourseWeeks), title, and how many of its
// sessions the caller has completed.
type CalendarModule struct {
	CourseSlug string `json:"course_slug"`
	CourseCode string `json:"course_code"`
	Title      string `json:"title"`
	Weeks      string `json:"weeks"`
	Completed  int    `json:"completed"`
	Total      int    `json:"total"`
}

// CalendarMilestone is one of the 11 project milestones with the
// caller's done state.
type CalendarMilestone struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Done   bool   `json:"done"`
}

// CalendarResponse is the GET /calendar data envelope. Modules
// covers the caller's enrolled programmes only, in catalogue order
// (programme enrolment order, modules in catalogue ordering);
// Milestones always lists all 11 milestones, even with no
// enrolments, since milestone state is per user, not per enrolment.
type CalendarResponse struct {
	Modules    []CalendarModule    `json:"modules"`
	Milestones []CalendarMilestone `json:"milestones"`
}

// GetCalendar handles GET /api/v1/learning/calendar.
func (s *Server) GetCalendar(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, claims, ok := s.currentUserID(w, r)
	if !ok {
		return
	}
	authHeader := r.Header.Get("Authorization")

	enrolments, err := s.Store.ListEnrolmentsByUser(ctx, userID)
	if err != nil {
		s.Log.Error("calendar: list enrolments failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load enrolments", http.StatusInternalServerError, nil)
		return
	}
	completed, err := s.Store.ListSessionProgress(ctx, userID)
	if err != nil {
		s.Log.Error("calendar: list progress failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load progress", http.StatusInternalServerError, nil)
		return
	}
	programmes, err := s.loadEnrolledProgrammes(ctx, authHeader, claims, enrolments, completed)
	if err != nil {
		s.Log.Error("calendar: catalogue lookup failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load enrolled programmes", http.StatusInternalServerError, nil)
		return
	}

	done := make(map[uuid.UUID]bool, len(completed))
	for _, p := range completed {
		done[p.LessonID] = true
	}

	resp := CalendarResponse{
		Modules:    []CalendarModule{},
		Milestones: []CalendarMilestone{},
	}
	for _, ep := range programmes {
		byCourse := make(map[uuid.UUID][]*LessonRef, len(ep.ref.Modules))
		for _, l := range ep.lessons {
			byCourse[l.CourseID] = append(byCourse[l.CourseID], l)
		}
		// Modules in catalogue ordering (defensive sort: the
		// catalogue already returns them in ordering order).
		modules := make([]ModuleRef, len(ep.ref.Modules))
		copy(modules, ep.ref.Modules)
		sort.Slice(modules, func(i, j int) bool { return modules[i].Ordering < modules[j].Ordering })
		for _, m := range modules {
			lessons := byCourse[m.ID]
			n := 0
			for _, l := range lessons {
				if done[l.ID] {
					n++
				}
			}
			resp.Modules = append(resp.Modules, CalendarModule{
				CourseSlug: m.Slug,
				CourseCode: m.Code,
				Title:      m.Title,
				Weeks:      CourseWeeks(m.Semester, m.Block),
				Completed:  n,
				Total:      len(lessons),
			})
		}
	}

	milestones, err := s.Store.ListMilestones(ctx, userID)
	if err != nil {
		s.Log.Error("calendar: list milestones failed", "user_id", userID, "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "could not load milestones", http.StatusInternalServerError, nil)
		return
	}
	doneMilestones := make(map[string]bool, len(milestones))
	for _, m := range milestones {
		if m.Done {
			doneMilestones[m.Key] = true
		}
	}
	for _, d := range Milestones {
		resp.Milestones = append(resp.Milestones, CalendarMilestone{
			Key:    d.Key,
			Label:  d.Label,
			Detail: d.Detail,
			Done:   doneMilestones[d.Key],
		})
	}

	apierr.WriteData(w, http.StatusOK, resp)
}
