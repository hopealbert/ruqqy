// Information-board handlers for the content service (Phase 5).
//
// One announcements table, programme_id NULL = the general board,
// set = that programme's board (plan §4.6). Boards are announcement
// lists (title + body + published date) — no replies, no comments.
//
// Reads:
//   - GET /boards — the general board, public, published
//     announcements newest first.
//   - GET /boards/:programmeSlug — that programme's board. The
//     programme slug is resolved to its UUID via the catalogue API
//     (GET /programmes/:slug, public). Allowed for enrolled learners
//     (the JWT's enrolled[] claim), staff with a MANAGE_COURSES grant
//     scoped to that programme (or all programmes), or ADMIN.
//     Everyone else gets 403 FORBIDDEN, including anonymous callers.
//     An unknown programme slug is 404.
//
// Writes (ADMIN-or-staff; the service enforces the exact grant):
//   - POST /announcements — general-board writes need ADMIN or
//     MANAGE_SETTINGS; programme-board writes need MANAGE_COURSES
//     scoped to that programme (or all programmes) or ADMIN.
//   - PUT /announcements/:id — the grant is checked against the
//     announcement's own board (its stored programme_id).
//   - DELETE /announcements/:id — unpublish, same grant rule as PUT.
package main

import (
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
	"github.com/hopealbert/ruqqiacademy/shared/auth"
)

// GetGeneralBoard handles GET /api/v1/content/boards.
func (s *Server) GetGeneralBoard(w http.ResponseWriter, r *http.Request) {
	cursor, limit := parsePagination(r)
	items, nextCursor, err := s.Store.ListBoard(r.Context(), nil, cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []*Announcement{}
	}
	writePaged(w, items, nextCursor)
}

// GetProgrammeBoard handles GET /api/v1/content/boards/:programmeSlug.
func (s *Server) GetProgrammeBoard(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("programmeSlug")
	prog, err := s.Catalogue.GetProgramme(r.Context(), slug)
	if err != nil {
		s.writeCatalogueError(w, err)
		return
	}
	claims, _ := s.currentClaims(r)
	if !isEnrolled(claims, slug) && !requireGrant(claims, "MANAGE_COURSES", prog.ID.String()) {
		apierr.WriteError(w, apierr.CodeForbidden, "programme board is for enrolled learners and staff", http.StatusForbidden, nil)
		return
	}
	cursor, limit := parsePagination(r)
	programmeID := prog.ID.String()
	items, nextCursor, err := s.Store.ListBoard(r.Context(), &programmeID, cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []*Announcement{}
	}
	writePaged(w, items, nextCursor)
}

// CreateAnnouncement handles POST /api/v1/content/announcements.
func (s *Server) CreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	var in AnnouncementInput
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if errs := validateAnnouncementInput(&in, true); len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}
	claims, _ := s.currentClaims(r)
	var programmeID *string
	if in.ProgrammeSlug != "" {
		prog, err := s.Catalogue.GetProgramme(r.Context(), in.ProgrammeSlug)
		if err != nil {
			s.writeCatalogueError(w, err)
			return
		}
		if !requireGrant(claims, "MANAGE_COURSES", prog.ID.String()) {
			apierr.WriteError(w, apierr.CodeForbidden, "MANAGE_COURSES grant required for this programme", http.StatusForbidden, nil)
			return
		}
		id := prog.ID.String()
		programmeID = &id
	} else {
		// General board: ADMIN or MANAGE_SETTINGS.
		if !requireGrant(claims, "MANAGE_SETTINGS", "") {
			apierr.WriteError(w, apierr.CodeForbidden, "ADMIN or MANAGE_SETTINGS required for the general board", http.StatusForbidden, nil)
			return
		}
	}
	item, err := s.Store.CreateAnnouncement(r.Context(), programmeID, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, item)
}

// UpdateAnnouncement handles PUT /api/v1/content/announcements/:id.
func (s *Server) UpdateAnnouncement(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in AnnouncementInput
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if errs := validateAnnouncementInput(&in, false); len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}
	// The grant is checked against the announcement's own board.
	existing, err := s.Store.GetAnnouncementByID(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	claims, _ := s.currentClaims(r)
	if !canWriteBoard(claims, existing.ProgrammeID) {
		apierr.WriteError(w, apierr.CodeForbidden, "insufficient grant for this board", http.StatusForbidden, nil)
		return
	}
	item, err := s.Store.UpdateAnnouncement(r.Context(), id, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, item)
}

// DeleteAnnouncement handles DELETE /api/v1/content/announcements/:id
// (unpublish, HTTP 200).
func (s *Server) DeleteAnnouncement(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing, err := s.Store.GetAnnouncementByID(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	claims, _ := s.currentClaims(r)
	if !canWriteBoard(claims, existing.ProgrammeID) {
		apierr.WriteError(w, apierr.CodeForbidden, "insufficient grant for this board", http.StatusForbidden, nil)
		return
	}
	item, err := s.Store.DeleteAnnouncement(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, item)
}

// canWriteBoard reports whether claims may write to the board
// identified by programmeID (nil = general board): ADMIN always;
// general board needs MANAGE_SETTINGS; a programme board needs
// MANAGE_COURSES scoped to that programme (or all programmes).
func canWriteBoard(claims *auth.Claims, programmeID *string) bool {
	if claims == nil {
		return false
	}
	if claims.Role == "ADMIN" {
		return true
	}
	if programmeID == nil {
		return requireGrant(claims, "MANAGE_SETTINGS", "")
	}
	return requireGrant(claims, "MANAGE_COURSES", *programmeID)
}

// validateAnnouncementInput validates an announcement write. On
// create, title and body are required; on update only the fields
// present (non-empty) are checked. programme_slug, when present,
// must be a well-formed slug; it is only read on create.
func validateAnnouncementInput(in *AnnouncementInput, create bool) []fieldError {
	var errs []fieldError
	if create {
		if in.Title == "" {
			errs = append(errs, fieldError{Field: "title", Message: "title is required"})
		}
		if in.Body == "" {
			errs = append(errs, fieldError{Field: "body", Message: "body is required"})
		}
	}
	if in.ProgrammeSlug != "" && !validSlug(in.ProgrammeSlug) {
		errs = append(errs, fieldError{Field: "programme_slug", Message: "programme_slug must match ^[a-z0-9-]{1,64}$"})
	}
	return errs
}
