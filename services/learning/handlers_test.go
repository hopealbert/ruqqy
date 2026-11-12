// Handler tests for the learning service (Worker C, Phase 3).
// Dashboard + calendar run against an in-memory fake Store, a fake
// CatalogueClient and the real HTTP stack (Server.Handler), so no
// database is needed. Store behaviour itself is covered by
// pgstore_test.go against local Postgres.
//
// Tests for Worker B's handlers (CompleteSession, CompleteMilestone)
// call those handlers through the same stack; they are written
// against the Store/CatalogueClient contract and need B's handlers
// to land before they can run.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// --- Fake store -------------------------------------------------------
// Implements Store with the same observable rules as pgStore:
// enrolments oldest first, idempotent completes, scores recomputed
// with ComputeScore. CreatedAt values are spaced a second apart so
// enrolment order is deterministic in tests.

type fakeStore struct {
	mu         sync.Mutex
	seq        int
	enrolments map[string]*Enrolment // userID|programmeID
	sessions   map[string]*SessionProgress
	milestones map[string]*MilestoneProgress
	scores     map[string]*CourseScore
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		enrolments: make(map[string]*Enrolment),
		sessions:   make(map[string]*SessionProgress),
		milestones: make(map[string]*MilestoneProgress),
		scores:     make(map[string]*CourseScore),
	}
}

func (f *fakeStore) nextTime() time.Time {
	f.seq++
	return time.Now().Add(time.Duration(f.seq) * time.Second)
}

func enrolKey(userID, programmeID uuid.UUID) string {
	return userID.String() + "|" + programmeID.String()
}
func sessKey(userID, lessonID uuid.UUID) string   { return userID.String() + "|" + lessonID.String() }
func mileKey(userID uuid.UUID, key string) string { return userID.String() + "|" + key }
func scoreKey(userID, courseID uuid.UUID) string  { return userID.String() + "|" + courseID.String() }

func (f *fakeStore) CreateEnrolment(ctx context.Context, userID, programmeID uuid.UUID, orderID *uuid.UUID, grantedBy *uuid.UUID) (*Enrolment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := enrolKey(userID, programmeID)
	if _, dup := f.enrolments[k]; dup {
		return nil, ErrConflict
	}
	e := &Enrolment{ID: uuid.New(), UserID: userID, ProgrammeID: programmeID, OrderID: orderID, GrantedBy: grantedBy, CreatedAt: f.nextTime()}
	f.enrolments[k] = e
	return e, nil
}

func (f *fakeStore) GetEnrolment(ctx context.Context, userID, programmeID uuid.UUID) (*Enrolment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.enrolments[enrolKey(userID, programmeID)]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (f *fakeStore) ListEnrolmentsByUser(ctx context.Context, userID uuid.UUID) ([]*Enrolment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*Enrolment{}
	for _, e := range f.enrolments {
		if e.UserID == userID {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ProgrammeID.String() < out[j].ProgrammeID.String()
	})
	return out, nil
}

func (f *fakeStore) CompleteSession(ctx context.Context, userID, lessonID uuid.UUID) (*SessionProgress, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := sessKey(userID, lessonID)
	if p, ok := f.sessions[k]; ok {
		return p, nil
	}
	p := &SessionProgress{ID: uuid.New(), UserID: userID, LessonID: lessonID, CompletedAt: time.Now()}
	f.sessions[k] = p
	return p, nil
}

func (f *fakeStore) ListSessionProgress(ctx context.Context, userID uuid.UUID) ([]*SessionProgress, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*SessionProgress{}
	for _, p := range f.sessions {
		if p.UserID == userID {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CompletedAt.Equal(out[j].CompletedAt) {
			return out[i].CompletedAt.Before(out[j].CompletedAt)
		}
		return out[i].LessonID.String() < out[j].LessonID.String()
	})
	return out, nil
}

func (f *fakeStore) CompleteMilestone(ctx context.Context, userID uuid.UUID, key string) (*MilestoneProgress, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := mileKey(userID, key)
	if m, ok := f.milestones[k]; ok {
		return m, nil
	}
	m := &MilestoneProgress{ID: uuid.New(), UserID: userID, Key: key, Done: true, UpdatedAt: time.Now()}
	f.milestones[k] = m
	return m, nil
}

func (f *fakeStore) ListMilestones(ctx context.Context, userID uuid.UUID) ([]*MilestoneProgress, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*MilestoneProgress{}
	for _, m := range f.milestones {
		if m.UserID == userID {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (f *fakeStore) UpsertScore(ctx context.Context, userID, courseID uuid.UUID, c ScoreComponents) (*CourseScore, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	weightedTotal, passed := ComputeScore(c)
	k := scoreKey(userID, courseID)
	s, ok := f.scores[k]
	if !ok {
		s = &CourseScore{ID: uuid.New(), UserID: userID, CourseID: courseID}
		f.scores[k] = s
	}
	s.Exercises, s.Quizzes, s.Project, s.Exam = c.Exercises, c.Quizzes, c.Project, c.Exam
	s.WeightedTotal, s.Passed = weightedTotal, passed
	s.UpdatedAt = time.Now()
	return s, nil
}

func (f *fakeStore) GetScore(ctx context.Context, userID, courseID uuid.UUID) (*CourseScore, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.scores[scoreKey(userID, courseID)]
	if !ok {
		return nil, ErrNotFound
	}
	return s, nil
}

func (f *fakeStore) ListScores(ctx context.Context, userID uuid.UUID) ([]*CourseScore, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*CourseScore{}
	for _, s := range f.scores {
		if s.UserID == userID {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func (f *fakeStore) Ping(ctx context.Context) error { return nil }

// --- Fake catalogue ---------------------------------------------------
// Implements CatalogueClient from scripted programmes/lessons.
// Unknown slugs/ids answer 404 as a *CatalogueError, like the HTTP
// client, so handler error paths behave the same.

type fakeCatalogue struct {
	mu         sync.Mutex
	programmes map[string]*ProgrammeRef // by slug
	byID       map[uuid.UUID]*ProgrammeRef
	lessons    map[string][]*LessonRef // by programme slug
	byLessonID map[uuid.UUID]*LessonRef
	courses    map[uuid.UUID]*CourseRef
}

func newFakeCatalogue() *fakeCatalogue {
	return &fakeCatalogue{
		programmes: make(map[string]*ProgrammeRef),
		byID:       make(map[uuid.UUID]*ProgrammeRef),
		lessons:    make(map[string][]*LessonRef),
		byLessonID: make(map[uuid.UUID]*LessonRef),
		courses:    make(map[uuid.UUID]*CourseRef),
	}
}

func (c *fakeCatalogue) addProgramme(p *ProgrammeRef, lessons []*LessonRef) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.programmes[p.Slug] = p
	c.byID[p.ID] = p
	c.lessons[p.Slug] = lessons
	for _, l := range lessons {
		c.byLessonID[l.ID] = l
	}
	for _, m := range p.Modules {
		c.courses[m.ID] = &CourseRef{ID: m.ID, ProgrammeID: p.ID, Slug: m.Slug, Title: m.Title, Published: true}
	}
}

func (c *fakeCatalogue) GetLesson(ctx context.Context, lessonID uuid.UUID, authHeader string) (*LessonRef, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	l, ok := c.byLessonID[lessonID]
	if !ok {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "lesson not found"}
	}
	return l, nil
}

func (c *fakeCatalogue) ListProgrammeLessons(ctx context.Context, programmeSlug string, authHeader string) ([]*LessonRef, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ls, ok := c.lessons[programmeSlug]
	if !ok {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	return ls, nil
}

func (c *fakeCatalogue) GetProgramme(ctx context.Context, slug string, authHeader string) (*ProgrammeRef, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.programmes[slug]
	if !ok {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	return p, nil
}

// GetCourse resolves one course by id (added to CatalogueClient by
// Worker B for the scores handlers; the dashboard/calendar do not use
// it, but the fake must satisfy the interface).
func (c *fakeCatalogue) GetCourse(ctx context.Context, courseID uuid.UUID, authHeader string) (*CourseRef, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	course, ok := c.courses[courseID]
	if !ok {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "course not found"}
	}
	return course, nil
}

// GetProgrammeByID resolves one programme by id (added to
// CatalogueClient for the Phase 4 internal enrolment listing).
func (c *fakeCatalogue) GetProgrammeByID(ctx context.Context, programmeID uuid.UUID, authHeader string) (*ProgrammeRef, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.byID[programmeID]
	if !ok {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	return p, nil
}

// --- HTTP test helpers ------------------------------------------------

func newTestServer() (*Server, *fakeStore, *fakeCatalogue) {
	store := newFakeStore()
	cat := newFakeCatalogue()
	srv := &Server{
		Store:     store,
		Catalogue: cat,
		Cfg:       Config{JWTSecret: "test-secret"},
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return srv, store, cat
}

// doReq performs one request against the service handler and returns
// the recorder. body is marshalled as JSON when non-nil.
func doReq(t *testing.T, srv *Server, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
}

type envelope struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func mustStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) envelope {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, want, rec.Body.String())
	}
	var env envelope
	decodeBody(t, rec, &env)
	return env
}

func authHeader(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

// testToken mints a real HS256 access token for userID with the given
// enrolled programme slugs, signed with the test server's secret.
func testToken(t *testing.T, userID uuid.UUID, enrolled []string) string {
	t.Helper()
	tok, err := auth.SignHS256(auth.Claims{
		Sub: userID.String(), Role: "USER", Enrolled: enrolled,
		Exp: time.Now().Add(time.Hour).Unix(),
	}, "test-secret")
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return tok
}

// --- Seed data --------------------------------------------------------
// A Go-like programme: GO101 (s1b1, 4 lessons), GO102 (s1b1, 2),
// GO203 (s2b2, 1 — the Weeks 18–21 spot check), GO206 (s2b3, 2 —
// the capstone, last by ordering). Plus a small second programme
// for enrolment-order tests.

var (
	progGoID    = uuid.New()
	progTestID  = uuid.New()
	course101ID = uuid.New()
	course102ID = uuid.New()
	course203ID = uuid.New()
	course206ID = uuid.New()
	courseTPID  = uuid.New()
)

func seedGoProgramme(cat *fakeCatalogue) (go101, go102, go203, go206 []*LessonRef) {
	mkLesson := func(courseID uuid.UUID, courseSlug, progSlug string, n int) *LessonRef {
		return &LessonRef{
			ID: uuid.New(), CourseID: courseID, CourseSlug: courseSlug,
			ProgrammeID: progGoID, ProgrammeSlug: progSlug,
			Number: n, Title: courseSlug + " session " + string(rune('0'+n)), Published: true,
		}
	}
	for i := 1; i <= 4; i++ {
		go101 = append(go101, mkLesson(course101ID, "go101", "go-backend-development", i))
	}
	for i := 1; i <= 2; i++ {
		go102 = append(go102, mkLesson(course102ID, "go102", "go-backend-development", i))
	}
	go203 = append(go203, mkLesson(course203ID, "go203", "go-backend-development", 1))
	for i := 1; i <= 2; i++ {
		go206 = append(go206, mkLesson(course206ID, "go206", "go-backend-development", i))
	}
	prog := &ProgrammeRef{
		ID: progGoID, Slug: "go-backend-development", Title: "Go Backend Development",
		Modules: []ModuleRef{
			{ID: course101ID, Slug: "go101", Code: "GO101", Title: "Go Fundamentals", Semester: 1, Block: 1, Ordering: 1},
			{ID: course102ID, Slug: "go102", Code: "GO102", Title: "Go Tooling & Testing", Semester: 1, Block: 1, Ordering: 2},
			{ID: course203ID, Slug: "go203", Code: "GO203", Title: "Clean Architecture", Semester: 2, Block: 2, Ordering: 9},
			{ID: course206ID, Slug: "go206", Code: "GO206", Title: "Capstone: Production Backend", Semester: 2, Block: 3, Ordering: 12},
		},
	}
	all := append(append(append([]*LessonRef{}, go101...), go102...), go203...)
	all = append(all, go206...)
	cat.addProgramme(prog, all)
	return go101, go102, go203, go206
}

func seedTestProgramme(cat *fakeCatalogue) []*LessonRef {
	lesson := &LessonRef{
		ID: uuid.New(), CourseID: courseTPID, CourseSlug: "tp101",
		ProgrammeID: progTestID, ProgrammeSlug: "test-programme",
		Number: 1, Title: "tp101 session 1", Published: true,
	}
	prog := &ProgrammeRef{
		ID: progTestID, Slug: "test-programme", Title: "Test Programme",
		Modules: []ModuleRef{
			{ID: courseTPID, Slug: "tp101", Code: "TP101", Title: "Test Module", Semester: 1, Block: 1, Ordering: 1},
		},
	}
	cat.addProgramme(prog, []*LessonRef{lesson})
	return []*LessonRef{lesson}
}

func mustEnrol(t *testing.T, store *fakeStore, userID, programmeID uuid.UUID) {
	t.Helper()
	if _, err := store.CreateEnrolment(context.Background(), userID, programmeID, nil, nil); err != nil {
		t.Fatalf("CreateEnrolment: %v", err)
	}
}

func mustComplete(t *testing.T, store *fakeStore, userID, lessonID uuid.UUID) {
	t.Helper()
	if _, err := store.CompleteSession(context.Background(), userID, lessonID); err != nil {
		t.Fatalf("CompleteSession: %v", err)
	}
}

func getDashboard(t *testing.T, srv *Server, token string) DashboardResponse {
	t.Helper()
	rec := doReq(t, srv, "GET", "/api/v1/learning/dashboard", nil, authHeader(token))
	env := mustStatus(t, rec, http.StatusOK)
	var dash DashboardResponse
	if err := json.Unmarshal(env.Data, &dash); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	return dash
}

func getCalendar(t *testing.T, srv *Server, token string) CalendarResponse {
	t.Helper()
	rec := doReq(t, srv, "GET", "/api/v1/learning/calendar", nil, authHeader(token))
	env := mustStatus(t, rec, http.StatusOK)
	var cal CalendarResponse
	if err := json.Unmarshal(env.Data, &cal); err != nil {
		t.Fatalf("decode calendar: %v", err)
	}
	return cal
}

// --- Score maths ------------------------------------------------------

func TestComputeScoreProbe(t *testing.T) {
	// The spec probe: 80/70/90/60 -> 76, pass.
	total, passed := ComputeScore(ScoreComponents{Exercises: 80, Quizzes: 70, Project: 90, Exam: 60})
	if total != 76 || !passed {
		t.Fatalf("ComputeScore(80/70/90/60) = (%v, %v), want (76, true)", total, passed)
	}
}

func TestComputeScoreBoundaries(t *testing.T) {
	cases := []struct {
		name       string
		components ScoreComponents
		wantTotal  float64
		wantPass   bool
	}{
		{"all 69.9 fails", ScoreComponents{69.9, 69.9, 69.9, 69.9}, 69.9, false},
		{"all 70 passes", ScoreComponents{70, 70, 70, 70}, 70, true},
		// Pass is judged on the UNROUNDED total (as in progress.ts):
		// 69.996 rounds to 70.00 but does not pass.
		{"69.996 rounds to 70 but fails", ScoreComponents{69.996, 69.996, 69.996, 69.996}, 70, false},
		{"all zero", ScoreComponents{0, 0, 0, 0}, 0, false},
		{"all 100", ScoreComponents{100, 100, 100, 100}, 100, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			total, passed := ComputeScore(tc.components)
			if total != tc.wantTotal || passed != tc.wantPass {
				t.Fatalf("ComputeScore(%+v) = (%v, %v), want (%v, %v)",
					tc.components, total, passed, tc.wantTotal, tc.wantPass)
			}
		})
	}
}

// --- Calendar helpers -------------------------------------------------

func TestCourseWeeks(t *testing.T) {
	cases := []struct {
		semester, block int
		want            string
	}{
		{1, 1, "Weeks 1–4"},
		{1, 2, "Weeks 5–8"},
		{1, 3, "Weeks 9–12"},
		{2, 1, "Weeks 14–17"},
		{2, 2, "Weeks 18–21"},
		{2, 3, "Weeks 22–25"},
	}
	for _, tc := range cases {
		if got := CourseWeeks(tc.semester, tc.block); got != tc.want {
			t.Fatalf("CourseWeeks(%d, %d) = %q, want %q", tc.semester, tc.block, got, tc.want)
		}
	}
}

func TestMilestonesVerbatim(t *testing.T) {
	// Keys, labels and details copied verbatim from
	// src/lib/curriculum-meta.ts MILESTONES.
	want := []MilestoneDef{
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
	if len(Milestones) != len(want) {
		t.Fatalf("len(Milestones) = %d, want %d", len(Milestones), len(want))
	}
	for i, w := range want {
		if Milestones[i] != w {
			t.Fatalf("Milestones[%d] = %+v, want %+v", i, Milestones[i], w)
		}
	}
	if len(CapstoneMilestoneKeys) != CapstoneMilestoneTotal {
		t.Fatalf("len(CapstoneMilestoneKeys) = %d, want CapstoneMilestoneTotal %d",
			len(CapstoneMilestoneKeys), CapstoneMilestoneTotal)
	}
}

// --- Dashboard --------------------------------------------------------

// TestDashboardUnauthenticated covers the 401 path for both new
// endpoints (withAuth rejects before any handler runs).
func TestDashboardUnauthenticated(t *testing.T) {
	srv, _, _ := newTestServer()
	rec := doReq(t, srv, "GET", "/api/v1/learning/dashboard", nil, nil)
	env := mustStatus(t, rec, http.StatusUnauthorized)
	if env.Error.Code != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.Error.Code)
	}
	rec = doReq(t, srv, "GET", "/api/v1/learning/calendar", nil, nil)
	mustStatus(t, rec, http.StatusUnauthorized)
	// A token signed with the wrong secret is the same 401.
	rec = doReq(t, srv, "GET", "/api/v1/learning/dashboard", nil, authHeader("bad.token.here"))
	mustStatus(t, rec, http.StatusUnauthorized)
}

func TestDashboardEmptyEnrolments(t *testing.T) {
	srv, _, cat := newTestServer()
	seedGoProgramme(cat)
	userID := uuid.New()
	dash := getDashboard(t, srv, testToken(t, userID, nil))
	if dash.ResumeTarget != nil {
		t.Fatalf("resume_target = %+v, want null", dash.ResumeTarget)
	}
	if len(dash.Programmes) != 0 {
		t.Fatalf("programmes = %+v, want []", dash.Programmes)
	}
	if dash.CapstoneState != nil {
		t.Fatalf("capstone_state = %+v, want null", dash.CapstoneState)
	}
	if dash.CertificateState.Available {
		t.Fatal("certificate_state.available must be false (placeholder only)")
	}
	if dash.CertificateState.Note != "Certificates are a post-launch feature." {
		t.Fatalf("certificate note = %q, want the post-launch placeholder", dash.CertificateState.Note)
	}
}

func TestDashboardResumeTarget(t *testing.T) {
	srv, store, cat := newTestServer()
	go101, _, _, _ := seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	mustComplete(t, store, userID, go101[0].ID)

	dash := getDashboard(t, srv, testToken(t, userID, []string{"go-backend-development"}))
	if dash.ResumeTarget == nil {
		t.Fatal("resume_target is null, want GO101 session 2")
	}
	rt := dash.ResumeTarget
	if rt.ProgrammeSlug != "go-backend-development" || rt.CourseSlug != "go101" ||
		rt.LessonNumber != 2 || rt.LessonTitle != "go101 session 2" ||
		rt.LessonURL != "/courses/go101/sessions/2" {
		t.Fatalf("resume_target = %+v, want go101 session 2 at /courses/go101/sessions/2", rt)
	}
	if len(dash.Programmes) != 1 {
		t.Fatalf("programmes = %d, want 1", len(dash.Programmes))
	}
	prog := dash.Programmes[0]
	if prog.ProgrammeSlug != "go-backend-development" || prog.CompletedSessions != 1 ||
		prog.TotalSessions != 9 || prog.ProgressPercent != 11.11 {
		t.Fatalf("programme summary = %+v, want 1/9 at 11.11%%", prog)
	}
	if prog.CurrentLesson == nil || *prog.CurrentLesson != *rt {
		t.Fatalf("current_lesson = %+v, want the resume target %+v", prog.CurrentLesson, rt)
	}
	if dash.CapstoneState == nil || dash.CapstoneState.CourseSlug != "go206" {
		t.Fatalf("capstone_state = %+v, want course_slug go206", dash.CapstoneState)
	}
	if dash.CapstoneState.MilestonesDone != 0 || dash.CapstoneState.MilestonesTotal != 7 {
		t.Fatalf("capstone milestones = %d/%d, want 0/7",
			dash.CapstoneState.MilestonesDone, dash.CapstoneState.MilestonesTotal)
	}
	if dash.CapstoneState.CapstoneScore != nil || dash.CapstoneState.Graded || dash.CapstoneState.CapstonePassed {
		t.Fatalf("capstone_state = %+v, want ungraded (null score, graded false, passed false)", dash.CapstoneState)
	}
}

func TestDashboardAllComplete(t *testing.T) {
	srv, store, cat := newTestServer()
	go101, go102, go203, go206 := seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	for _, ls := range [][]*LessonRef{go101, go102, go203, go206} {
		for _, l := range ls {
			mustComplete(t, store, userID, l.ID)
		}
	}
	dash := getDashboard(t, srv, testToken(t, userID, []string{"go-backend-development"}))
	if dash.ResumeTarget != nil {
		t.Fatalf("resume_target = %+v, want null when everything is complete", dash.ResumeTarget)
	}
	prog := dash.Programmes[0]
	if prog.ProgressPercent != 100 || prog.CompletedSessions != 9 || prog.TotalSessions != 9 {
		t.Fatalf("programme summary = %+v, want 9/9 at 100%%", prog)
	}
	if prog.CurrentLesson != nil {
		t.Fatalf("current_lesson = %+v, want null when complete", prog.CurrentLesson)
	}
}

func TestDashboardCapstoneState(t *testing.T) {
	srv, store, cat := newTestServer()
	seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	ctx := context.Background()
	for _, k := range CapstoneMilestoneKeys {
		if _, err := store.CompleteMilestone(ctx, userID, k); err != nil {
			t.Fatalf("CompleteMilestone(%s): %v", k, err)
		}
	}
	// The spec probe as the capstone score: 76 clears the 75 bar.
	if _, err := store.UpsertScore(ctx, userID, course206ID, ScoreComponents{80, 70, 90, 60}); err != nil {
		t.Fatalf("UpsertScore: %v", err)
	}
	dash := getDashboard(t, srv, testToken(t, userID, []string{"go-backend-development"}))
	cs := dash.CapstoneState
	if cs == nil {
		t.Fatal("capstone_state is null")
	}
	if cs.MilestonesDone != 7 || cs.MilestonesTotal != 7 {
		t.Fatalf("capstone milestones = %d/%d, want 7/7", cs.MilestonesDone, cs.MilestonesTotal)
	}
	if cs.CapstoneScore == nil || *cs.CapstoneScore != 76 || !cs.Graded || !cs.CapstonePassed {
		t.Fatalf("capstone_state = %+v, want score 76, graded, passed", cs)
	}

	// 70 passes a normal module but NOT the capstone (75 bar).
	if _, err := store.UpsertScore(ctx, userID, course206ID, ScoreComponents{70, 70, 70, 70}); err != nil {
		t.Fatalf("UpsertScore: %v", err)
	}
	dash = getDashboard(t, srv, testToken(t, userID, []string{"go-backend-development"}))
	cs = dash.CapstoneState
	if cs.CapstoneScore == nil || *cs.CapstoneScore != 70 || !cs.Graded || cs.CapstonePassed {
		t.Fatalf("capstone_state = %+v, want score 70, graded, passed false", cs)
	}
}

func TestDashboardEnrolmentOrder(t *testing.T) {
	// Resume scans programmes in enrolment order, earliest first.
	t.Run("go first", func(t *testing.T) {
		srv, store, cat := newTestServer()
		seedGoProgramme(cat)
		seedTestProgramme(cat)
		userID := uuid.New()
		mustEnrol(t, store, userID, progGoID)
		mustEnrol(t, store, userID, progTestID)
		dash := getDashboard(t, srv, testToken(t, userID, []string{"go-backend-development", "test-programme"}))
		if dash.ResumeTarget == nil || dash.ResumeTarget.ProgrammeSlug != "go-backend-development" {
			t.Fatalf("resume_target = %+v, want the Go programme first", dash.ResumeTarget)
		}
		if len(dash.Programmes) != 2 || dash.Programmes[0].ProgrammeSlug != "go-backend-development" {
			t.Fatalf("programmes order = %+v, want Go first", dash.Programmes)
		}
	})
	t.Run("test first", func(t *testing.T) {
		srv, store, cat := newTestServer()
		seedGoProgramme(cat)
		seedTestProgramme(cat)
		userID := uuid.New()
		mustEnrol(t, store, userID, progTestID)
		mustEnrol(t, store, userID, progGoID)
		dash := getDashboard(t, srv, testToken(t, userID, []string{"test-programme", "go-backend-development"}))
		if dash.ResumeTarget == nil || dash.ResumeTarget.ProgrammeSlug != "test-programme" {
			t.Fatalf("resume_target = %+v, want the test programme first", dash.ResumeTarget)
		}
	})
}

func TestDashboardStaleTokenFallback(t *testing.T) {
	// The token's enrolled[] is stale (empty), but the user has
	// completed a lesson: the programme slug is recovered from that
	// lesson via GetLesson, so the dashboard still resolves.
	srv, store, cat := newTestServer()
	go101, _, _, _ := seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	mustComplete(t, store, userID, go101[0].ID)
	dash := getDashboard(t, srv, testToken(t, userID, nil))
	if dash.ResumeTarget == nil || dash.ResumeTarget.LessonNumber != 2 {
		t.Fatalf("resume_target = %+v, want GO101 session 2 via the lesson fallback", dash.ResumeTarget)
	}
	if len(dash.Programmes) != 1 || dash.Programmes[0].ProgrammeSlug != "go-backend-development" {
		t.Fatalf("programmes = %+v, want the Go programme resolved", dash.Programmes)
	}
}

func TestDashboardUnresolvableEnrolmentSkipped(t *testing.T) {
	// Documented limitation: a brand-new enrolment on a stale token
	// with zero completed sessions cannot be resolved to a slug
	// through the CatalogueClient contract (no lookup by programme
	// id), so it is skipped until the token refreshes — the
	// dashboard must still answer 200, not fail.
	srv, store, cat := newTestServer()
	seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	dash := getDashboard(t, srv, testToken(t, userID, nil))
	if dash.ResumeTarget != nil || len(dash.Programmes) != 0 {
		t.Fatalf("dashboard = %+v, want empty programmes + null resume for the unresolvable enrolment", dash)
	}
}

// --- Calendar ---------------------------------------------------------

func TestCalendarShape(t *testing.T) {
	srv, store, cat := newTestServer()
	go101, _, go203, _ := seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	mustComplete(t, store, userID, go101[0].ID)
	mustComplete(t, store, userID, go203[0].ID)
	ctx := context.Background()
	for _, k := range []string{"s1-block1", "m1-data"} {
		if _, err := store.CompleteMilestone(ctx, userID, k); err != nil {
			t.Fatalf("CompleteMilestone(%s): %v", k, err)
		}
	}

	cal := getCalendar(t, srv, testToken(t, userID, []string{"go-backend-development"}))
	wantModules := []CalendarModule{
		{CourseSlug: "go101", CourseCode: "GO101", Title: "Go Fundamentals", Weeks: "Weeks 1–4", Completed: 1, Total: 4},
		{CourseSlug: "go102", CourseCode: "GO102", Title: "Go Tooling & Testing", Weeks: "Weeks 1–4", Completed: 0, Total: 2},
		{CourseSlug: "go203", CourseCode: "GO203", Title: "Clean Architecture", Weeks: "Weeks 18–21", Completed: 1, Total: 1},
		{CourseSlug: "go206", CourseCode: "GO206", Title: "Capstone: Production Backend", Weeks: "Weeks 22–25", Completed: 0, Total: 2},
	}
	if len(cal.Modules) != len(wantModules) {
		t.Fatalf("modules = %+v, want %d rows", cal.Modules, len(wantModules))
	}
	for i, w := range wantModules {
		if cal.Modules[i] != w {
			t.Fatalf("modules[%d] = %+v, want %+v", i, cal.Modules[i], w)
		}
	}
	if len(cal.Milestones) != 11 {
		t.Fatalf("milestones = %d, want 11", len(cal.Milestones))
	}
	done := map[string]bool{}
	for _, m := range cal.Milestones {
		if m.Done {
			done[m.Key] = true
		}
		if m.Key == "" || m.Label == "" || m.Detail == "" {
			t.Fatalf("milestone %+v has an empty field", m)
		}
	}
	if !done["s1-block1"] || !done["m1-data"] || len(done) != 2 {
		t.Fatalf("done milestones = %v, want exactly s1-block1 + m1-data", done)
	}
	if cal.Milestones[0].Key != "s1-block1" || cal.Milestones[10].Key != "week26-defence" {
		t.Fatalf("milestone order = %q..%q, want s1-block1..week26-defence",
			cal.Milestones[0].Key, cal.Milestones[10].Key)
	}
}

func TestCalendarEmptyEnrolments(t *testing.T) {
	// No enrolments: no modules, but the 11 milestones still list
	// (milestone state is per user, not per enrolment).
	srv, _, cat := newTestServer()
	seedGoProgramme(cat)
	userID := uuid.New()
	cal := getCalendar(t, srv, testToken(t, userID, nil))
	if len(cal.Modules) != 0 {
		t.Fatalf("modules = %+v, want []", cal.Modules)
	}
	if len(cal.Milestones) != 11 {
		t.Fatalf("milestones = %d, want 11", len(cal.Milestones))
	}
}

// --- Worker B handlers (contract tests; need B's handlers to run) ---

// TestCompleteSessionRequiresEnrolment: completing a lesson without
// an enrolment in its programme is 403.
func TestCompleteSessionRequiresEnrolment(t *testing.T) {
	srv, _, cat := newTestServer()
	go101, _, _, _ := seedGoProgramme(cat)
	userID := uuid.New() // never enrolled
	rec := doReq(t, srv, "POST", "/api/v1/learning/sessions/"+go101[0].ID.String()+"/complete",
		nil, authHeader(testToken(t, userID, nil)))
	env := mustStatus(t, rec, http.StatusForbidden)
	if env.Error.Code != "FORBIDDEN" {
		t.Fatalf("code = %q, want FORBIDDEN", env.Error.Code)
	}
}

// TestCompleteSessionIdempotent: completing the same lesson twice
// returns the same row both times, 201 both times.
func TestCompleteSessionIdempotent(t *testing.T) {
	srv, store, cat := newTestServer()
	go101, _, _, _ := seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	token := testToken(t, userID, []string{"go-backend-development"})
	path := "/api/v1/learning/sessions/" + go101[0].ID.String() + "/complete"

	rec := doReq(t, srv, "POST", path, nil, authHeader(token))
	env := mustStatus(t, rec, http.StatusCreated)
	var first SessionProgress
	if err := json.Unmarshal(env.Data, &first); err != nil {
		t.Fatalf("decode first complete: %v", err)
	}
	rec = doReq(t, srv, "POST", path, nil, authHeader(token))
	env = mustStatus(t, rec, http.StatusCreated)
	var second SessionProgress
	if err := json.Unmarshal(env.Data, &second); err != nil {
		t.Fatalf("decode second complete: %v", err)
	}
	if first.ID != second.ID || !first.CompletedAt.Equal(second.CompletedAt) {
		t.Fatalf("first = %+v, second = %+v, want the same row", first, second)
	}
	rows, err := store.ListSessionProgress(context.Background(), userID)
	if err != nil {
		t.Fatalf("ListSessionProgress: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("session rows = %d, want 1", len(rows))
	}
}

// TestMilestoneFlow: completing a milestone marks it done; a repeat
// is the same row, 201 both times.
func TestMilestoneFlow(t *testing.T) {
	srv, store, cat := newTestServer()
	seedGoProgramme(cat)
	userID := uuid.New()
	mustEnrol(t, store, userID, progGoID)
	token := testToken(t, userID, []string{"go-backend-development"})
	path := "/api/v1/learning/milestones/m1-data/complete"

	rec := doReq(t, srv, "POST", path, nil, authHeader(token))
	env := mustStatus(t, rec, http.StatusCreated)
	var first MilestoneProgress
	if err := json.Unmarshal(env.Data, &first); err != nil {
		t.Fatalf("decode first milestone: %v", err)
	}
	if first.Key != "m1-data" || !first.Done {
		t.Fatalf("milestone = %+v, want key m1-data done true", first)
	}
	rec = doReq(t, srv, "POST", path, nil, authHeader(token))
	env = mustStatus(t, rec, http.StatusCreated)
	var second MilestoneProgress
	if err := json.Unmarshal(env.Data, &second); err != nil {
		t.Fatalf("decode second milestone: %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("first id %v != second id %v, want the same row", first.ID, second.ID)
	}
	rows, err := store.ListMilestones(context.Background(), userID)
	if err != nil {
		t.Fatalf("ListMilestones: %v", err)
	}
	if len(rows) != 1 || !rows[0].Done {
		t.Fatalf("milestone rows = %+v, want one done row", rows)
	}
}
