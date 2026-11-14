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
//
// Public AdSense endpoint (no auth) — the runtime Google AdSense
// configuration the browser loads. Same shape as the pixel list: an
// admin saves the publisher ID in settings (key
// adsense_publisher_id) and switches advertising on with a separate
// flag (key adsense_enabled) — the ID alone never turns ads on.
// The next page load picks both up, no rebuild, no redeploy.
//
// GET /api/v1/platform/public/adsense answers
// {"data": {"publisher_id": "ca-pub-1234567890123456", "enabled": true}}
// — or {"data": {"publisher_id": "", "enabled": false}} when AdSense
// is not configured or is switched off. A ca-pub publisher ID is
// public (it appears in the page source of every AdSense site),
// never a secret. Advertising is OFF by default: with no config at
// all, or with the flag off, the frontend loads nothing and renders
// no ad unit.
package main

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/hopealbert/ruqqy/shared/apierr"
	"github.com/hopealbert/ruqqy/shared/tracking"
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

// PublicAdSense is the GET /api/v1/platform/public/adsense response
// body. Enabled is the explicit opt-in flag — advertising is off by
// default and an ID alone never turns it on. SlotBlogList /
// SlotBlogPost are the real ad-unit slot IDs for the blog list and
// blog post pages (the only two placements). A slot is only ever
// returned when it is a valid slot ID; a missing or placeholder slot
// is "" and the frontend renders no unit for it.
type PublicAdSense struct {
	PublisherID  string `json:"publisher_id"`
	Enabled      bool   `json:"enabled"`
	SlotBlogList string `json:"slot_blog_list,omitempty"`
	SlotBlogPost string `json:"slot_blog_post,omitempty"`
}

// adsensePublisherIDPattern is the shape of a Google AdSense
// publisher ID: "ca-pub-" followed by digits. Anything else stored
// under the key is treated as unset — a typo must never load a
// script from an unexpected origin, and the inert outcome (no ads)
// is the safe one.
var adsensePublisherIDPattern = regexp.MustCompile(`^ca-pub-\d+$`)

// AdSenseConfig is the resolved runtime AdSense configuration: the
// publisher ID plus the explicit opt-in flag. Advertising is OFF by
// default — an ID alone never turns ads on; the site owner must
// switch advertising on in admin settings (adsense_enabled =
// "true"). The frontend loads the AdSense library only when the
// flag is on AND a valid publisher ID is set. SlotBlogList /
// SlotBlogPost are the validated slot IDs for the two placements —
// a slot is only ever set when it is a real slot ID (digits only,
// not a placeholder); anything else is "" and renders no unit.
type AdSenseConfig struct {
	PublisherID  string
	Enabled      bool
	SlotBlogList string
	SlotBlogPost string
}

// resolveAdSenseConfig returns the runtime AdSense configuration.
// The publisher ID is the adsense_publisher_id setting, trimmed and
// validated (anything malformed is treated as unset — a typo must
// never load a script from an unexpected origin). Enabled is the
// adsense_enabled setting, "true" (case-insensitive) to switch on;
// unset or anything else means off. The two slot IDs come from the
// adsense_slot_blog_list / adsense_slot_blog_post settings and are
// only set when they are valid slot IDs — a placeholder or malformed
// slot is never returned, so the frontend cannot render a bad unit.
func (s *Server) resolveAdSenseConfig(ctx context.Context) AdSenseConfig {
	var cfg AdSenseConfig
	if s.Store == nil {
		return cfg
	}
	if v, ok, err := s.Store.GetSetting(ctx, "adsense_publisher_id"); err == nil && ok {
		v = strings.TrimSpace(v)
		if adsensePublisherIDPattern.MatchString(v) {
			cfg.PublisherID = v
		}
	}
	if v, ok, err := s.Store.GetSetting(ctx, "adsense_enabled"); err == nil && ok {
		cfg.Enabled = strings.EqualFold(strings.TrimSpace(v), "true")
	}
	if v, ok, err := s.Store.GetSetting(ctx, "adsense_slot_blog_list"); err == nil && ok {
		if tracking.IsValidSlotID(strings.TrimSpace(v)) {
			cfg.SlotBlogList = strings.TrimSpace(v)
		}
	}
	if v, ok, err := s.Store.GetSetting(ctx, "adsense_slot_blog_post"); err == nil && ok {
		if tracking.IsValidSlotID(strings.TrimSpace(v)) {
			cfg.SlotBlogPost = strings.TrimSpace(v)
		}
	}
	return cfg
}

// GetPublicAdSense serves the AdSense configuration for the browser.
// Public: no auth, rate-limited as a public read by the gateway
// (600/min/IP — same as the other public reads). The frontend loads
// the AdSense library only when enabled is true and publisher_id is
// non-empty; anything else means AdSense is off and it loads
// nothing and renders no ad unit.
func (s *Server) GetPublicAdSense(w http.ResponseWriter, r *http.Request) {
	cfg := s.resolveAdSenseConfig(r.Context())
	apierr.WriteData(w, http.StatusOK, PublicAdSense{PublisherID: cfg.PublisherID, Enabled: cfg.Enabled, SlotBlogList: cfg.SlotBlogList, SlotBlogPost: cfg.SlotBlogPost})
}
