package main

import (
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// meResponse is the shape of GET /api/v1/identity/me.
// EnrolledProgrammeSlugs comes from the access JWT enrolled[] claim
// (loaded from learning at signin/refresh — see learning.go), so /me
// reflects the token's claim, not a second lookup. Always an array,
// never null.
type meResponse struct {
	ID                     string   `json:"id"`
	Email                  string   `json:"email"`
	Username               *string  `json:"username"`
	Name                   *string  `json:"name"`
	Role                   string   `json:"role"`
	Access                 bool     `json:"access"`
	EnrolledProgrammeSlugs []string `json:"enrolled_programme_slugs"`
	Staff                  bool     `json:"staff"`
}

// GetMe returns the authenticated user's profile.
func (s *Server) GetMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentUser(r)
	if !ok {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	user, err := s.Store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	staff, err := s.Store.UserIsStaff(r.Context(), user.ID)
	if err != nil {
		s.Log.Error("staff lookup failed", "error", err, "user", user.ID)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	enrolled := claims.Enrolled
	if enrolled == nil {
		enrolled = []string{}
	}
	apierr.WriteData(w, http.StatusOK, meResponse{
		ID:                     user.ID,
		Email:                  user.Email,
		Username:               user.Username,
		Name:                   user.Name,
		Role:                   user.Role,
		Access:                 user.Access,
		EnrolledProgrammeSlugs: enrolled,
		Staff:                  staff,
	})
}

// UpdateMe updates the authenticated user's name — the only
// self-service updatable field.
func (s *Server) UpdateMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentUser(r)
	if !ok {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	var body struct {
		Name *string `json:"name"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if body.Name == nil || *body.Name == "" {
		writeValidationError(w, []fieldError{{Field: "name", Message: "name is required"}})
		return
	}
	user, err := s.Store.UpdateUserProfile(r.Context(), claims.UserID, body.Name)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, user)
}

// ChangePassword verifies the current password, sets a new one and
// revokes all sessions (the store does the revocation). The user is
// reloaded after the change so the response reflects current state.
func (s *Server) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.currentUser(r)
	if !ok {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "authentication required", http.StatusUnauthorized, nil)
		return
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if err := ValidatePassword(body.NewPassword); err != nil {
		writeValidationError(w, []fieldError{{Field: "new_password", Message: err.Error()}})
		return
	}
	user, err := s.Store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if user.PasswordHash == nil ||
		bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(body.CurrentPassword)) != nil {
		apierr.WriteError(w, apierr.CodeUnauthenticated, "invalid credentials", http.StatusUnauthorized, nil)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.NewPassword), BcryptCost)
	if err != nil {
		s.Log.Error("password hash failed", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	if err := s.Store.ChangePassword(r.Context(), claims.UserID, string(hash)); err != nil {
		s.writeStoreError(w, err)
		return
	}
	user, err = s.Store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, user)
}
