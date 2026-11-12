package main

import (
	"net/http"
	"strconv"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// requireGrant allows the ADMIN role or any user holding the named
// grant. It writes the 401/403 and returns false when the caller may
// not proceed. The gateway lets ADMIN-or-staff through to /admin/*
// routes; the service is where the exact grant is checked (plan §6).
func (s *Server) requireGrant(w http.ResponseWriter, r *http.Request, permission string) bool {
	claims, ok := s.currentUser(r)
	if !ok {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return false
	}
	if claims.Role == "ADMIN" {
		return true
	}
	allowed, err := s.Store.HasPermission(r.Context(), claims.UserID, permission)
	if err != nil {
		s.Log.Error("permission check failed", "error", err, "user", claims.UserID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return false
	}
	if !allowed {
		apierr.WriteError(w, apierr.CodeForbidden, permission+" permission required", http.StatusForbidden, nil)
		return false
	}
	return true
}

// ListUsers lists users newest-first with cursor pagination. Callers need
// the ADMIN role or the MANAGE_USERS grant.
func (s *Server) ListUsers(w http.ResponseWriter, r *http.Request) {
	if !s.requireGrant(w, r, "MANAGE_USERS") {
		return
	}

	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			writeValidationError(w, []fieldError{{Field: "limit", Message: "limit must be an integer"}})
			return
		}
		limit = n
	}
	if limit > 100 {
		limit = 100
	}
	if limit < 1 {
		limit = 20
	}
	cursor := r.URL.Query().Get("cursor")

	users, nextCursor, err := s.Store.ListUsers(r.Context(), cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if users == nil {
		users = []*User{}
	}
	var next *string
	if nextCursor != "" {
		next = &nextCursor
	}
	apierr.WriteJSON(w, http.StatusOK, map[string]any{
		"data":        users,
		"next_cursor": next,
	})
}

// UpdateUser changes a user's role, access flag and/or name. Callers need
// the ADMIN role or the MANAGE_USERS grant. At least one field must be
// present. An admin may not change their own role.
func (s *Server) UpdateUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentUser(r)
	if !ok {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	if !s.requireGrant(w, r, "MANAGE_USERS") {
		return
	}
	id := r.PathValue("id")
	var body struct {
		Role   *string `json:"role"`
		Access *bool   `json:"access"`
		Name   *string `json:"name"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if body.Role == nil && body.Access == nil && body.Name == nil {
		writeValidationError(w, []fieldError{{Field: "body", Message: "at least one of role, access or name is required"}})
		return
	}
	if body.Role != nil && *body.Role != "USER" && *body.Role != "ADMIN" {
		writeValidationError(w, []fieldError{{Field: "role", Message: "role must be USER or ADMIN"}})
		return
	}
	if body.Name != nil && *body.Name == "" {
		writeValidationError(w, []fieldError{{Field: "name", Message: "name must not be empty"}})
		return
	}
	// Self-demotion is forbidden; setting one's own role to ADMIN is a
	// no-op and is allowed through.
	if body.Role != nil && id == claims.UserID && *body.Role != "ADMIN" {
		apierr.WriteError(w, apierr.CodeForbidden, "admins may not change their own role", http.StatusForbidden, nil)
		return
	}
	user, err := s.Store.UpdateUserAdmin(r.Context(), id, body.Role, body.Access, body.Name)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, user)
}

// GetUserPermissions returns a user's staff grants (empty array, never
// null, when the user holds none). Callers need the ADMIN role or the
// MANAGE_USERS grant.
func (s *Server) GetUserPermissions(w http.ResponseWriter, r *http.Request) {
	if !s.requireGrant(w, r, "MANAGE_USERS") {
		return
	}
	id := r.PathValue("id")
	if _, err := s.Store.GetUserByID(r.Context(), id); err != nil {
		s.writeStoreError(w, err)
		return
	}
	perms, err := s.Store.GetPermissions(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if perms == nil {
		perms = []*StaffPermission{}
	}
	apierr.WriteData(w, http.StatusOK, perms)
}

// SetUserPermissions replaces a user's staff grants. Only MANAGE_COURSES
// may carry a programme_id (plan §6); any other permission with a
// programme_id is rejected. Identical (permission, programme_id) pairs
// are deduplicated silently.
func (s *Server) SetUserPermissions(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentUser(r)
	if !ok {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	id := r.PathValue("id")
	var body struct {
		Permissions []struct {
			Permission  string  `json:"permission"`
			ProgrammeID *string `json:"programme_id"`
		} `json:"permissions"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if body.Permissions == nil {
		writeValidationError(w, []fieldError{{Field: "permissions", Message: "permissions is required"}})
		return
	}
	var details []fieldError
	seen := make(map[string]struct{})
	inputs := make([]StaffPermissionInput, 0, len(body.Permissions))
	names := make([]string, 0, len(body.Permissions))
	for i, p := range body.Permissions {
		field := "permissions[" + strconv.Itoa(i) + "]"
		if !ValidPermission(p.Permission) {
			details = append(details, fieldError{Field: field + ".permission", Message: "unknown permission"})
			continue
		}
		if p.Permission == "MANAGE_COURSES" {
			if p.ProgrammeID != nil {
				if err := ValidateUUID(*p.ProgrammeID); err != nil {
					details = append(details, fieldError{Field: field + ".programme_id", Message: err.Error()})
					continue
				}
			}
		} else if p.ProgrammeID != nil {
			details = append(details, fieldError{Field: field + ".programme_id", Message: "only MANAGE_COURSES may carry a programme_id"})
			continue
		}
		key := p.Permission + "|"
		if p.ProgrammeID != nil {
			key += *p.ProgrammeID
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		inputs = append(inputs, StaffPermissionInput{Permission: p.Permission, ProgrammeID: p.ProgrammeID})
		names = append(names, p.Permission)
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}
	if _, err := s.Store.GetUserByID(r.Context(), id); err != nil {
		s.writeStoreError(w, err)
		return
	}
	perms, err := s.Store.SetPermissions(r.Context(), id, inputs)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if perms == nil {
		perms = []*StaffPermission{}
	}
	// TODO: Phase 5 moves this to the platform service's audit_log.
	s.Log.Info("permissions changed", "actor", claims.UserID, "user", id, "permissions", names)
	apierr.WriteData(w, http.StatusOK, perms)
}
