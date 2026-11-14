// Marketing-page handlers for the content service (Phase 5).
//
// GET /pages/:slug serves the marketing-page copy for faq, why-ruqqy,
// about, contact (title + structured blocks). Any other slug is 404.
// PUT /pages/:slug (ADMIN) updates the copy; it upserts within the
// four known slugs and never creates a new slug.
package main

import (
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// GetSitePage handles GET /api/v1/content/pages/:slug.
func (s *Server) GetSitePage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !validSitePageSlug(slug) {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	page, err := s.Store.GetSitePage(r.Context(), slug)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, page)
}

// UpdateSitePage handles PUT /api/v1/content/pages/:slug (ADMIN).
func (s *Server) UpdateSitePage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !validSitePageSlug(slug) {
		apierr.WriteError(w, apierr.CodeNotFound, "not found", http.StatusNotFound, nil)
		return
	}
	var in SitePageInput
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if in.Title != nil && *in.Title == "" {
		writeValidationError(w, []fieldError{{Field: "title", Message: "title must not be empty"}})
		return
	}
	page, err := s.Store.UpsertSitePage(r.Context(), slug, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, page)
}
