// Public Meta Pixel endpoint (no auth) — the runtime pixel list the
// browser loads. This is how a pixel is added any time ads are
// running, with no rebuild and no redeploy: an admin saves a pixel
// in settings and the next page load picks it up.
//
// GET /api/v1/platform/public/meta-pixels answers
// {"data": {"pixel_ids": ["123", "456"]}} — enabled pixel IDs only.
// Access tokens are never returned here (or anywhere public); the
// response carries no secret. An empty list means no ads are
// configured; the frontend falls back to its build-time env pixel
// (NEXT_PUBLIC_META_PIXEL_ID) only in local dev.
package main

import (
	"net/http"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// PublicPixelIDs is the GET /api/v1/platform/public/meta-pixels
// response body.
type PublicPixelIDs struct {
	PixelIDs []string `json:"pixel_ids"`
}

// GetPublicMetaPixels serves the enabled pixel IDs for the browser.
// Public: no auth, no tokens, rate-limited as a public read by the
// gateway (600/min/IP — same as the other public reads).
func (s *Server) GetPublicMetaPixels(w http.ResponseWriter, r *http.Request) {
	ids := s.resolvePublicPixelIDs(r.Context())
	if ids == nil {
		ids = []string{}
	}
	apierr.WriteData(w, http.StatusOK, PublicPixelIDs{PixelIDs: ids})
}
