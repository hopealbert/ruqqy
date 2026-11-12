// Calendar helpers for the learning service: the study-week formula
// carried over from the current app (src/app/calendar/page.tsx) and
// the Go programme's project milestones (src/lib/curriculum-meta.ts).
//
// The calendar is relative: week 1 starts the day the learner
// starts, so it carries no absolute dates — matching the current app.
// A learner who starts later simply starts at week 1.
package main

import "fmt"

// CourseWeeks returns the 4-week window a module runs in, from its
// semester and block: each module runs 4 weeks, two modules per block
// in parallel; semesters are 13 weeks (12 teaching + assessment).
// E.g. semester 1 block 1 → "Weeks 1–4"; semester 2 block 2 → "Weeks
// 18–21". The dash is an en dash, as in the current app.
func CourseWeeks(semester, block int) string {
	start := (semester-1)*13 + (block-1)*4 + 1
	return fmt.Sprintf("Weeks %d–%d", start, start+3)
}

// MilestoneDef is one project milestone: the key used by
// milestone_progress, plus the label and detail shown to the learner.
type MilestoneDef struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
}

// Milestones is the 11 project milestones (Master Plan Section 6):
// three Semester 1 block milestones, six capstone course milestones,
// the Week 13 demo and the Week 26 defence. Keys, labels and details
// are copied verbatim from src/lib/curriculum-meta.ts MILESTONES.
//
// NOTE: these milestones are Go-programme-specific for now — the
// learning service has no per-programme milestone table, and the
// milestone keys name Go courses (GO101–GO206). A multi-programme
// milestone table is out of scope for Phase 3; until one exists,
// other programmes reuse this list (their learners simply never
// complete the Go-specific keys).
var Milestones = []MilestoneDef{
	{Key: "s1-block1", Label: "Block 1 — CLI skeleton", Detail: "Task manager CLI: modules, types, file I/O, Git workflow (GO101/GO102)."},
	{Key: "s1-block2", Label: "Block 2 — Idiomatic refactor", Detail: "Interfaces, error handling, full test suite with race detector and lint in CI (GO103/GO104)."},
	{Key: "s1-block3", Label: "Block 3 — REST service", Detail: "Concurrent request handling, middleware, JSON API, file persistence (GO105/GO106)."},
	{Key: "week13-demo", Label: "Week 13 — Semester 1 demo", Detail: "Graded demo of the Semester 1 running project."},
	{Key: "m1-data", Label: "M1 — Capstone data layer (GO201)", Detail: "Schema, migrations, transactional order placement, Redis cache."},
	{Key: "m2-security", Label: "M2 — Secure the store (GO202)", Detail: "JWT/session auth, authorisation, rate limiting, OpenAPI contract."},
	{Key: "m3-architecture", Label: "M3 — Restructure the capstone (GO203)", Detail: "Clean/hexagonal layout; ADRs recorded."},
	{Key: "m4-messaging", Label: "M4 — Orders that cannot be lost or doubled (GO204)", Detail: "Async order pipeline (queue + idempotent background jobs), gRPC inventory service."},
	{Key: "m5-ship", Label: "M5 — Ship the capstone (GO205)", Detail: "Containers, CI/CD pipeline, VPS deployment, secrets management."},
	{Key: "m6-v1", Label: "M6 — Capstone v1.0 (GO206)", Detail: "Structured logging, metrics, tracing, load test, hardening pass."},
	{Key: "week26-defence", Label: "Week 26 — Capstone defence", Detail: "Live demo and defence against the production-readiness checklist; capstone must score at least 75%."},
}

// CapstoneMilestoneKeys is the subset of Milestones that counts
// towards capstone state on the dashboard: the six capstone course
// milestones (M1–M6) plus the Week 26 defence.
var CapstoneMilestoneKeys = []string{
	"m1-data",
	"m2-security",
	"m3-architecture",
	"m4-messaging",
	"m5-ship",
	"m6-v1",
	"week26-defence",
}

// CapstoneMilestoneTotal is len(CapstoneMilestoneKeys), kept as a
// constant so the dashboard and the spec agree on the denominator.
const CapstoneMilestoneTotal = 7

// CapstonePassMark is the weighted-total threshold for the capstone
// (GO206): the Week 26 defence requires at least 75%, higher than
// the 70% pass mark for other modules (see ComputeScore).
const CapstonePassMark = 75
