// Admin write handlers for the catalogue service (Phase 2).
//
// Every handler follows the same check order: authenticate (401) →
// resolve the resource (404) → requireGrant MANAGE_COURSES on the
// owning programme (403) → validate the body (400) → store call
// (409 on ErrConflict, 500 otherwise). Creating a programme needs an
// all-programmes grant: requireGrant(claims, "MANAGE_COURSES", "").
// DELETEs unpublish via the store and return the row with HTTP 200;
// they never hard-delete.
//
// Helpers here carry an "admin" prefix so they cannot collide with
// helpers added for the read handlers in handlers.go.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// adminFieldError is one entry of a VALIDATION_FAILED details array.
type adminFieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// writeAdminValidationError writes a 400 VALIDATION_FAILED envelope.
func writeAdminValidationError(w http.ResponseWriter, details []adminFieldError) {
	apierr.WriteError(w, apierr.CodeValidationFailed, "validation failed", http.StatusBadRequest, details)
}

// decodeAdminJSONBody decodes a JSON request body with unknown fields
// rejected. On failure it writes a 400 VALIDATION_FAILED and returns
// false. Mirrors the identity service's decodeJSONBody.
func decodeAdminJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		msg := err.Error()
		if errors.Is(err, io.EOF) {
			msg = "request body is required"
		}
		writeAdminValidationError(w, []adminFieldError{{Field: "body", Message: msg}})
		return false
	}
	// Reject a body holding more than one JSON value.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeAdminValidationError(w, []adminFieldError{{Field: "body", Message: "request body must contain a single JSON object"}})
		return false
	}
	return true
}

// adminClaims returns the authenticated claims for the request. withAuth
// already rejects unauthenticated callers with 401, but handlers check
// again so the rule holds even when called without the middleware.
func (s *Server) adminClaims(w http.ResponseWriter, r *http.Request) (*auth.Claims, bool) {
	claims, ok := s.currentClaims(r)
	if !ok || claims == nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return nil, false
	}
	return claims, true
}

// adminGrant checks the MANAGE_COURSES grant on programmeID and writes
// 403 FORBIDDEN when the caller lacks it. Returns false when the
// handler must stop.
func adminGrant(w http.ResponseWriter, claims *auth.Claims, programmeID string) bool {
	if !requireGrant(claims, "MANAGE_COURSES", programmeID) {
		apierr.WriteError(w, apierr.CodeForbidden, "MANAGE_COURSES permission required", http.StatusForbidden, nil)
		return false
	}
	return true
}

var (
	// slugPattern: lowercase letters, digits and hyphens, no leading,
	// trailing or doubled hyphens.
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	// codePattern: uppercase letters and digits (e.g. GO101).
	codePattern = regexp.MustCompile(`^[A-Z0-9]+$`)
)

// validateUUID checks the 8-4-4-4-12 hex UUID shape (same rule as the
// identity service; the standard library has no UUID parser).
func validateUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
				return false
			}
		}
	}
	return true
}

// validateSlug appends a field error when slug is empty or malformed.
func validateSlug(details []adminFieldError, field, slug string) []adminFieldError {
	switch {
	case slug == "":
		return append(details, adminFieldError{Field: field, Message: field + " is required"})
	case !slugPattern.MatchString(slug):
		return append(details, adminFieldError{Field: field, Message: field + " must contain only lowercase letters, digits and hyphens"})
	}
	return details
}

// validateNonNegative appends a field error when an optional integer
// is present and negative.
func validateNonNegative(details []adminFieldError, field string, v *int) []adminFieldError {
	if v != nil && *v < 0 {
		return append(details, adminFieldError{Field: field, Message: field + " must be >= 0"})
	}
	return details
}

func validateProgrammeInput(in ProgrammeInput) []adminFieldError {
	var details []adminFieldError
	details = validateSlug(details, "slug", in.Slug)
	if in.Title == "" {
		details = append(details, adminFieldError{Field: "title", Message: "title is required"})
	}
	if in.Price != nil && *in.Price < 0 {
		details = append(details, adminFieldError{Field: "price", Message: "price must be >= 0"})
	}
	details = validateNonNegative(details, "ordering", in.Ordering)
	return details
}

func validateCourseInput(in CourseInput) []adminFieldError {
	var details []adminFieldError
	if in.ProgrammeID == "" {
		details = append(details, adminFieldError{Field: "programme_id", Message: "programme_id is required"})
	} else if !validateUUID(in.ProgrammeID) {
		details = append(details, adminFieldError{Field: "programme_id", Message: "programme_id must be a UUID"})
	}
	switch {
	case in.Code == "":
		details = append(details, adminFieldError{Field: "code", Message: "code is required"})
	case !codePattern.MatchString(in.Code):
		details = append(details, adminFieldError{Field: "code", Message: "code must contain only uppercase letters and digits"})
	}
	details = validateSlug(details, "slug", in.Slug)
	if in.Title == "" {
		details = append(details, adminFieldError{Field: "title", Message: "title is required"})
	}
	details = validateNonNegative(details, "semester", in.Semester)
	details = validateNonNegative(details, "block", in.Block)
	details = validateNonNegative(details, "ordering", in.Ordering)
	return details
}

func validateLessonInput(in LessonInput) []adminFieldError {
	var details []adminFieldError
	if in.Number < 1 {
		details = append(details, adminFieldError{Field: "number", Message: "number must be >= 1"})
	}
	if in.Title == "" {
		details = append(details, adminFieldError{Field: "title", Message: "title is required"})
	}
	if in.Body == "" {
		details = append(details, adminFieldError{Field: "body", Message: "body is required"})
	}
	return details
}

var validDocumentKinds = map[string]bool{
	"overview": true, "quizzes": true, "project": true, "exam": true, "appendices": true,
}

func validateDocumentInput(in DocumentInput) []adminFieldError {
	var details []adminFieldError
	if in.Kind != nil && !validDocumentKinds[*in.Kind] {
		details = append(details, adminFieldError{Field: "kind", Message: "kind must be one of overview, quizzes, project, exam, appendices"})
	}
	if in.Title == "" {
		details = append(details, adminFieldError{Field: "title", Message: "title is required"})
	}
	if in.Body == "" {
		details = append(details, adminFieldError{Field: "body", Message: "body is required"})
	}
	details = validateNonNegative(details, "ordering", in.Ordering)
	return details
}

// parseLessonNumber parses the {n} path value. A missing, non-integer
// or < 1 value is a 400 VALIDATION_FAILED.
func parseLessonNumber(w http.ResponseWriter, r *http.Request) (int, bool) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 {
		writeAdminValidationError(w, []adminFieldError{{Field: "n", Message: "n must be an integer >= 1"}})
		return 0, false
	}
	return n, true
}

// decodePublishToggle decodes a {"published": bool} body. The field is
// a pointer so a missing published is a 400, not a silent false.
func decodePublishToggle(w http.ResponseWriter, r *http.Request) (bool, bool) {
	var body struct {
		Published *bool `json:"published"`
	}
	if !decodeAdminJSONBody(w, r, &body) {
		return false, false
	}
	if body.Published == nil {
		writeAdminValidationError(w, []adminFieldError{{Field: "published", Message: "published is required"}})
		return false, false
	}
	return *body.Published, true
}

// resolveProgrammeAdmin loads a programme by slug regardless of
// published state, for staff tooling. 404 when missing.
func (s *Server) resolveProgrammeAdmin(w http.ResponseWriter, r *http.Request) (*ProgrammeDetail, bool) {
	detail, err := s.Store.GetProgrammeBySlugAdmin(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return nil, false
	}
	return detail, true
}

// resolveCourseAdmin loads a course by slug regardless of published
// state, for staff tooling. 404 when missing.
func (s *Server) resolveCourseAdmin(w http.ResponseWriter, r *http.Request) (*Course, bool) {
	course, err := s.Store.GetCourseBySlugAdmin(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.writeStoreError(w, err)
		return nil, false
	}
	return course, true
}

// resolveLesson loads a lesson by course id + number. 404 when missing.
func (s *Server) resolveLesson(w http.ResponseWriter, r *http.Request, courseID string, n int) (*Lesson, bool) {
	lesson, err := s.Store.GetLesson(r.Context(), courseID, n)
	if err != nil {
		s.writeStoreError(w, err)
		return nil, false
	}
	return lesson, true
}

// resolveCourseDocument loads a course document by id. A malformed
// UUID id cannot exist, so it reads as 404, not 400.
func (s *Server) resolveCourseDocument(w http.ResponseWriter, r *http.Request) (*CourseDocument, bool) {
	id := r.PathValue("id")
	if !validateUUID(id) {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return nil, false
	}
	doc, err := s.Store.GetCourseDocumentByID(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return nil, false
	}
	return doc, true
}

// --- Programme writes ---

// CreateProgramme handles POST /api/v1/catalogue/programmes.
// Creating a programme needs an all-programmes MANAGE_COURSES grant.
func (s *Server) CreateProgramme(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, "") {
		return
	}
	var in ProgrammeInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if details := validateProgrammeInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	programme, err := s.Store.CreateProgramme(r.Context(), in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, programme)
}

// UpdateProgramme handles PUT /api/v1/catalogue/programmes/{slug}.
func (s *Server) UpdateProgramme(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	detail, ok := s.resolveProgrammeAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, detail.ID) {
		return
	}
	var in ProgrammeInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if details := validateProgrammeInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	programme, err := s.Store.UpdateProgramme(r.Context(), detail.ID, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, programme)
}

// DeleteProgramme handles DELETE /api/v1/catalogue/programmes/{slug}.
// Unpublishes (published=false), never hard-deletes.
func (s *Server) DeleteProgramme(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	detail, ok := s.resolveProgrammeAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, detail.ID) {
		return
	}
	programme, err := s.Store.DeleteProgramme(r.Context(), detail.ID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, programme)
}

// ToggleProgrammePublish handles PATCH /api/v1/catalogue/programmes/{slug}/publish.
func (s *Server) ToggleProgrammePublish(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	detail, ok := s.resolveProgrammeAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, detail.ID) {
		return
	}
	published, ok := decodePublishToggle(w, r)
	if !ok {
		return
	}
	programme, err := s.Store.SetProgrammePublished(r.Context(), detail.ID, published)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, programme)
}

// --- Course writes ---

// CreateCourse handles POST /api/v1/catalogue/courses.
func (s *Server) CreateCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	var in CourseInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if in.ProgrammeID == "" {
		writeAdminValidationError(w, []adminFieldError{{Field: "programme_id", Message: "programme_id is required"}})
		return
	}
	if !validateUUID(in.ProgrammeID) {
		writeAdminValidationError(w, []adminFieldError{{Field: "programme_id", Message: "programme_id must be a UUID"}})
		return
	}
	// Resolve the owning programme: 404 when it does not exist.
	if _, err := s.Store.GetProgrammeByID(r.Context(), in.ProgrammeID); err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !adminGrant(w, claims, in.ProgrammeID) {
		return
	}
	if details := validateCourseInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	course, err := s.Store.CreateCourse(r.Context(), in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, course)
}

// UpdateCourse handles PUT /api/v1/catalogue/courses/{slug}.
func (s *Server) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	var in CourseInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if details := validateCourseInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	// Moving the course to another programme needs a grant there too;
	// the store's FK check turns an unknown target into a 404.
	if in.ProgrammeID != course.ProgrammeID && !adminGrant(w, claims, in.ProgrammeID) {
		return
	}
	updated, err := s.Store.UpdateCourse(r.Context(), course.ID, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, updated)
}

// DeleteCourse handles DELETE /api/v1/catalogue/courses/{slug}.
// Unpublishes (published=false), never hard-deletes.
func (s *Server) DeleteCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	deleted, err := s.Store.DeleteCourse(r.Context(), course.ID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, deleted)
}

// ToggleCoursePublish handles PATCH /api/v1/catalogue/courses/{slug}/publish.
func (s *Server) ToggleCoursePublish(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	published, ok := decodePublishToggle(w, r)
	if !ok {
		return
	}
	updated, err := s.Store.SetCoursePublished(r.Context(), course.ID, published)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, updated)
}

// --- Lesson writes ---

// CreateLesson handles POST /api/v1/catalogue/courses/{slug}/lessons.
func (s *Server) CreateLesson(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	var in LessonInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if details := validateLessonInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	lesson, err := s.Store.CreateLesson(r.Context(), course.ID, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, lesson)
}

// UpdateLesson handles PUT /api/v1/catalogue/courses/{slug}/lessons/{n}.
func (s *Server) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	n, ok := parseLessonNumber(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if _, ok := s.resolveLesson(w, r, course.ID, n); !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	var in LessonInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if details := validateLessonInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	lesson, err := s.Store.UpdateLesson(r.Context(), course.ID, n, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, lesson)
}

// DeleteLesson handles DELETE /api/v1/catalogue/courses/{slug}/lessons/{n}.
// Unpublishes (published=false), never hard-deletes.
func (s *Server) DeleteLesson(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	n, ok := parseLessonNumber(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if _, ok := s.resolveLesson(w, r, course.ID, n); !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	lesson, err := s.Store.DeleteLesson(r.Context(), course.ID, n)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, lesson)
}

// ToggleLessonPublish handles PATCH /api/v1/catalogue/courses/{slug}/lessons/{n}/publish.
func (s *Server) ToggleLessonPublish(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	n, ok := parseLessonNumber(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if _, ok := s.resolveLesson(w, r, course.ID, n); !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	published, ok := decodePublishToggle(w, r)
	if !ok {
		return
	}
	lesson, err := s.Store.SetLessonPublished(r.Context(), course.ID, n, published)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, lesson)
}

// --- Document writes ---

// CreateCourseDocument handles POST /api/v1/catalogue/courses/{slug}/documents.
func (s *Server) CreateCourseDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	course, ok := s.resolveCourseAdmin(w, r)
	if !ok {
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	var in DocumentInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if details := validateDocumentInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	doc, err := s.Store.CreateCourseDocument(r.Context(), course.ID, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, doc)
}

// UpdateDocument handles PUT /api/v1/catalogue/documents/{id} (course
// documents only; programme documents have no update route in Phase 2).
func (s *Server) UpdateDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	doc, ok := s.resolveCourseDocument(w, r)
	if !ok {
		return
	}
	course, err := s.Store.GetCourseByID(r.Context(), doc.CourseID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	var in DocumentInput
	if !decodeAdminJSONBody(w, r, &in) {
		return
	}
	if details := validateDocumentInput(in); len(details) > 0 {
		writeAdminValidationError(w, details)
		return
	}
	updated, err := s.Store.UpdateDocumentByID(r.Context(), doc.ID, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, updated)
}

// DeleteDocument handles DELETE /api/v1/catalogue/documents/{id}.
// Unpublishes (published=false), never hard-deletes.
func (s *Server) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.adminClaims(w, r)
	if !ok {
		return
	}
	doc, ok := s.resolveCourseDocument(w, r)
	if !ok {
		return
	}
	course, err := s.Store.GetCourseByID(r.Context(), doc.CourseID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if !adminGrant(w, claims, course.ProgrammeID) {
		return
	}
	deleted, err := s.Store.DeleteDocumentByID(r.Context(), doc.ID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, deleted)
}
