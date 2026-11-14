// Admin handlers for the platform service (Phase 5):
// GET /admin/overview, GET /admin/activity, GET/PUT /admin/settings.
package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/apierr"
	"github.com/hopealbert/ruqqy/shared/tracking"
)

// KnownSettingKeys is the closed set of settings keys PUT
// /admin/settings accepts. Anything else is a 400 — settings are
// configuration, not a free-form store, and a mistyped key must fail
// loudly instead of silently creating a dead row.
var KnownSettingKeys = map[string]bool{
	"adsense_enabled":        true,
	"adsense_publisher_id":   true,
	"adsense_slot_blog_list": true,
	"adsense_slot_blog_post": true,
	"meta_pixels":            true,
	"meta_pixel_id":          true,
	"meta_capi_token":        true,
	"meta_test_event_code":   true,
	"resend_api_key":         true,
	"support_email":          true,
}

// validateSettingValue checks one settings value's SHAPE before it
// is saved. A bad value must fail loudly at admin-save (400) — it
// must never be saved and then silently refused at render time, and
// it must never be served to the browser. An empty value clears the
// key and is always accepted. Only the tracking keys are validated
// (a pixel ID, a publisher ID, a slot ID); the other keys are
// free-form and keep their existing behaviour.
func validateSettingValue(key, value string) string {
	if value == "" {
		return ""
	}
	switch key {
	case "meta_pixel_id":
		if !tracking.IsValidPixelID(value) {
			return "meta_pixel_id must be a Meta Pixel ID (15–16 digits)"
		}
	case "meta_pixels":
		list := parseMetaPixels(value)
		if list == nil {
			return "meta_pixels must be a JSON list of pixels"
		}
		for _, p := range list {
			if !tracking.IsValidPixelID(p.PixelID) {
				return "meta_pixels: pixel_id " + p.PixelID + " is not a Meta Pixel ID (15–16 digits)"
			}
		}
	case "adsense_publisher_id":
		if !tracking.IsValidAdSenseClient(value) {
			return "adsense_publisher_id must be a publisher ID (ca-pub- followed by digits)"
		}
	case "adsense_slot_blog_list", "adsense_slot_blog_post":
		if !tracking.IsValidSlotID(value) {
			return key + " must be a real AdSense ad-unit slot ID (digits only, not a placeholder)"
		}
	}
	return ""
}

// GetOverview handles GET /api/v1/platform/admin/overview.
//
// Counts come from this service's own tables only (activity_events,
// contact_submissions); waitlist signups are counted from
// waitlist.signed_up / waitlist_signup activity events. At-risk
// students use the heuristic documented on AtRiskStudent (order
// completed, no lesson completed in the last 14 days) — derived
// from this service's tables only; no other service is called.
// Recent events are the 10 newest activity rows.
func (s *Server) GetOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var out Overview
	out.AtRiskStudents = []*AtRiskStudent{}
	out.RecentEvents = []*ActivityEvent{}
	out.Counts.ActivityByType = map[string]int{}

	total, err := s.Store.CountActivityTotal(ctx)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	out.Counts.ActivityEvents = total

	byType, err := s.Store.CountActivityByType(ctx)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	out.Counts.ActivityByType = byType

	waitlist, err := s.Store.CountWaitlistSignups(ctx)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	out.Counts.WaitlistSignups = waitlist

	contacts, err := s.Store.CountContactSubmissions(ctx)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	out.Counts.ContactSubmissions = contacts

	atRisk, err := s.Store.AtRiskStudents(ctx, time.Now().AddDate(0, 0, -14))
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	out.AtRiskStudents = atRisk
	out.Counts.AtRiskStudents = len(atRisk)

	recent, err := s.Store.RecentActivity(ctx, 10)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	out.RecentEvents = recent

	apierr.WriteData(w, http.StatusOK, out)
}

// ListActivity handles GET /api/v1/platform/admin/activity — the
// event log Hermes reads for student relations. Filterable by type
// and user_id; cursor pagination per plan §7 (default limit 20, max
// 100). A malformed user_id is 400; a malformed cursor is treated
// as the first page (same convention as the other services).
func (s *Server) ListActivity(w http.ResponseWriter, r *http.Request) {
	cursor, limit, ok := parsePagination(r)
	if !ok {
		writeValidationError(w, []fieldError{{Field: "limit", Message: "limit must be an integer"}})
		return
	}
	filter := ActivityFilter{Cursor: cursor, Limit: limit}
	filter.Type = r.URL.Query().Get("type")
	if raw := r.URL.Query().Get("user_id"); raw != "" {
		userID, err := uuid.Parse(raw)
		if err != nil {
			writeValidationError(w, []fieldError{{Field: "user_id", Message: "user_id must be a uuid"}})
			return
		}
		filter.UserID = &userID
	}
	rows, err := s.Store.ListActivity(r.Context(), filter)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	limit = clampLimit(limit)
	page := rows
	var nextCursor *string
	if len(rows) > limit {
		page = rows[:limit]
		last := page[len(page)-1]
		encoded := EncodeCursor(last.CreatedAt, last.ID.String())
		nextCursor = &encoded
	}
	if page == nil {
		page = []*ActivityEvent{}
	}
	writeListEnvelope(w, page, nextCursor)
}

// writeListEnvelope writes {"data": [...], "next_cursor": ...}.
// apierr.WriteData cannot express next_cursor, so lists write their
// own envelope (same shape as the other services' list endpoints).
func writeListEnvelope(w http.ResponseWriter, data any, nextCursor *string) {
	apierr.WriteJSON(w, http.StatusOK, map[string]any{"data": data, "next_cursor": nextCursor})
}

// ListSettings handles GET /api/v1/platform/admin/settings — every
// settings row, ordered by key. ADMIN or MANAGE_SETTINGS only (see
// withSettingsAdmin). Values are returned in full; the route is
// admin-only and values are never written to logs.
func (s *Server) ListSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := s.Store.ListSettings(r.Context())
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if settings == nil {
		settings = []*Setting{}
	}
	apierr.WriteData(w, http.StatusOK, settings)
}

// UpdateSettings handles PUT /api/v1/platform/admin/settings.
//
// Body (spec TODO resolved): {"settings": [{"key": "...", "value":
// "..."}]} — a key/value array. Keys must be in KnownSettingKeys;
// unknown keys are 400. Values may be empty (clearing a key). On
// success the full settings list is returned, and an audit_log row
// is appended (actor from the JWT, action "settings.updated",
// details carry key names only — never secret values).
func (s *Server) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Settings []SettingInput `json:"settings"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	if body.Settings == nil {
		details = append(details, fieldError{Field: "settings", Message: "settings is required"})
	}
	seen := map[string]bool{}
	for i, in := range body.Settings {
		if in.Key == "" {
			details = append(details, fieldError{Field: "settings", Message: "key is required"})
			continue
		}
		if !KnownSettingKeys[in.Key] {
			details = append(details, fieldError{Field: "settings", Message: "unknown setting key: " + in.Key})
			continue
		}
		if seen[in.Key] {
			details = append(details, fieldError{Field: "settings", Message: "duplicate key: " + in.Key})
		}
		seen[in.Key] = true
		if msg := validateSettingValue(in.Key, in.Value); msg != "" {
			details = append(details, fieldError{Field: in.Key, Message: msg})
		}
		_ = i
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}
	settings, err := s.Store.UpsertSettings(r.Context(), body.Settings)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if settings == nil {
		settings = []*Setting{}
	}
	// Audit: every admin write in this service appends an audit_log
	// row (plan §6). Details carry key names only — never values.
	if claims, ok := s.currentUser(r); ok {
		if actorID, err := uuid.Parse(claims.Sub); err == nil {
			keys := make([]string, 0, len(body.Settings))
			for _, in := range body.Settings {
				keys = append(keys, in.Key)
			}
			if err := s.Store.InsertAuditLog(r.Context(), actorID, "settings.updated", "settings", nil,
				map[string]any{"keys": keys}); err != nil {
				s.Log.Error("audit log write failed", "action", "settings.updated", "error", err)
			}
		}
	}
	apierr.WriteData(w, http.StatusOK, settings)
}
