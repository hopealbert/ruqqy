// Catalogue client for the learning service.
//
// The learning service never reads catalogue rows directly (one
// database per service, no cross-service joins — schema doc §0). It
// resolves lessons, programmes and their module/lesson lists over
// HTTP against the catalogue service, forwarding the caller's
// Authorization header so the catalogue can enforce its own
// enrolment/visibility rules.
//
// Base URL: CATALOGUE_URL, default http://localhost:8082 — the
// catalogue service DIRECT, not the gateway. The gateway would add
// a hop and its own rate limits, and the learning service already
// holds the caller's bearer token; direct calls keep the dependency
// graph flat (gateway → learning → catalogue) and let the learning
// service run standalone in local dev. The catalogue paths are the
// same /api/v1/catalogue/... paths the gateway forwards.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// LessonRef is a lesson's metadata as returned by the catalogue
// lookup endpoints — WITHOUT the lesson body. Enough to validate a
// lesson id, resolve its course/programme, and build a resume pointer.
type LessonRef struct {
	ID            uuid.UUID `json:"id"`
	CourseID      uuid.UUID `json:"course_id"`
	CourseSlug    string    `json:"course_slug"`
	ProgrammeID   uuid.UUID `json:"programme_id"`
	ProgrammeSlug string    `json:"programme_slug"`
	Number        int       `json:"number"`
	Title         string    `json:"title"`
	Published     bool      `json:"published"`
}

// ModuleRef is a module (course) inside a programme, as returned by
// the catalogue's programme detail.
type ModuleRef struct {
	ID       uuid.UUID `json:"id"`
	Slug     string    `json:"slug"`
	Code     string    `json:"code"`
	Title    string    `json:"title"`
	Semester int       `json:"semester"`
	Block    int       `json:"block"`
	Ordering int       `json:"ordering"`
}

// ProgrammeRef is a programme with its modules, as returned by the
// catalogue's programme detail.
type ProgrammeRef struct {
	ID      uuid.UUID   `json:"id"`
	Slug    string      `json:"slug"`
	Title   string      `json:"title"`
	Modules []ModuleRef `json:"modules"`
}

// CatalogueError is a catalogue call failure carrying the HTTP status
// the catalogue answered with (or 503 when it could not be reached),
// so handlers can map catalogue-404 → 404 and
// catalogue-unreachable → 503 instead of a generic 500.
type CatalogueError struct {
	Status  int
	Message string
}

func (e *CatalogueError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("catalogue: status %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("catalogue: status %d", e.Status)
}

// CatalogueClient resolves catalogue data over HTTP.
type CatalogueClient interface {
	GetLesson(ctx context.Context, lessonID uuid.UUID, authHeader string) (*LessonRef, error)
	ListProgrammeLessons(ctx context.Context, programmeSlug string, authHeader string) ([]*LessonRef, error)
	GetProgramme(ctx context.Context, slug string, authHeader string) (*ProgrammeRef, error)
	// GetCourse resolves one course (module) by id. Added for the
	// scores handlers (Worker B), which need a course's programme id
	// and slug to authorise a score write and to fill CourseSlug on
	// read. It calls GET /api/v1/catalogue/courses/by-id/{id}.
	GetCourse(ctx context.Context, courseID uuid.UUID, authHeader string) (*CourseRef, error)
	// GetProgrammeByID resolves one programme by id. Added for the
	// internal enrolment listing (Phase 4): learning stores
	// programme_id only, and identity needs slugs. It calls GET
	// /api/v1/catalogue/programmes/by-id/{id} and decodes the
	// Programme's id/slug (the catalogue's Programme JSON carries
	// no modules list; only ID and Slug are used by the caller).
	GetProgrammeByID(ctx context.Context, programmeID uuid.UUID, authHeader string) (*ProgrammeRef, error)
}

// httpCatalogueClient is the HTTP implementation of CatalogueClient.
type httpCatalogueClient struct {
	baseURL string
	http    *http.Client
}

// NewCatalogueClient returns a CatalogueClient talking to the
// catalogue service at baseURL (e.g. http://localhost:8082). A
// trailing slash on baseURL is ignored.
func NewCatalogueClient(baseURL string) CatalogueClient {
	return &httpCatalogueClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// dataEnvelope is the catalogue's success envelope {"data": ...}.
type dataEnvelope[T any] struct {
	Data T `json:"data"`
}

// get performs a GET against path (relative to baseURL) with the
// caller's Authorization header forwarded, and decodes the data
// envelope into out. Transport failures are 503; a non-2xx status is
// returned verbatim as a *CatalogueError.
func (c *httpCatalogueClient) get(ctx context.Context, path, authHeader string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return &CatalogueError{Status: http.StatusServiceUnavailable, Message: err.Error()}
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return &CatalogueError{Status: http.StatusServiceUnavailable, Message: err.Error()}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return &CatalogueError{Status: http.StatusBadGateway, Message: err.Error()}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &CatalogueError{Status: resp.StatusCode, Message: strings.TrimSpace(string(body))}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return &CatalogueError{Status: http.StatusBadGateway, Message: "invalid catalogue response: " + err.Error()}
	}
	return nil
}

func (c *httpCatalogueClient) GetLesson(ctx context.Context, lessonID uuid.UUID, authHeader string) (*LessonRef, error) {
	var env dataEnvelope[*LessonRef]
	if err := c.get(ctx, "/api/v1/catalogue/lessons/"+lessonID.String(), authHeader, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "lesson not found"}
	}
	return env.Data, nil
}

func (c *httpCatalogueClient) ListProgrammeLessons(ctx context.Context, programmeSlug string, authHeader string) ([]*LessonRef, error) {
	var env dataEnvelope[[]*LessonRef]
	if err := c.get(ctx, "/api/v1/catalogue/programmes/"+programmeSlug+"/lessons", authHeader, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		env.Data = []*LessonRef{}
	}
	return env.Data, nil
}

func (c *httpCatalogueClient) GetProgramme(ctx context.Context, slug string, authHeader string) (*ProgrammeRef, error) {
	var env dataEnvelope[*ProgrammeRef]
	if err := c.get(ctx, "/api/v1/catalogue/programmes/"+slug, authHeader, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	if env.Data.Modules == nil {
		env.Data.Modules = []ModuleRef{}
	}
	return env.Data, nil
}

func (c *httpCatalogueClient) GetCourse(ctx context.Context, courseID uuid.UUID, authHeader string) (*CourseRef, error) {
	var env dataEnvelope[*CourseRef]
	if err := c.get(ctx, "/api/v1/catalogue/courses/by-id/"+courseID.String(), authHeader, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "course not found"}
	}
	return env.Data, nil
}

func (c *httpCatalogueClient) GetProgrammeByID(ctx context.Context, programmeID uuid.UUID, authHeader string) (*ProgrammeRef, error) {
	var env dataEnvelope[*ProgrammeRef]
	if err := c.get(ctx, "/api/v1/catalogue/programmes/by-id/"+programmeID.String(), authHeader, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	return env.Data, nil
}
