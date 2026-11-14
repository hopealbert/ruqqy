// Meta Conversions API (server-side events) — a port of
// src/lib/meta.ts (buildCapiPayload, hashEmail, sendCapiEvent).
//
// Config lives in settings (platform service): meta_pixels — a JSON
// list of ad pixels [{pixel_id, capi_access_token, label, enabled}] —
// plus the legacy single keys meta_pixel_id / meta_capi_token and
// meta_test_event_code. Precedence: the meta_pixels list wins when
// present and non-empty (a usable entry has a pixel_id); otherwise
// the legacy keys apply as a one-pixel list (settings row wins when
// present and non-empty, else the env fallback
// NEXT_PUBLIC_META_PIXEL_ID / META_CAPI_ACCESS_TOKEN /
// META_TEST_EVENT_CODE). With nothing configured the event is
// recorded only and never sent (see recordCapiOutcome).
//
// A pixel is added at runtime through the admin settings UI — no
// rebuild, no redeploy. The browser learns the enabled pixel IDs
// from GET /api/v1/platform/public/meta-pixels (IDs only, never
// tokens); every mapped event is sent by CAPI to every enabled pixel
// with a token, with the SAME shared event_id (dedup per pixel).
//
// Rules carried over from src/lib/meta.ts and plan §8:
//   - Consent first: consent=false logs the event but never forwards
//     it to Meta.
//   - Deduplication: the envelope's event_id is shared with the
//     browser Pixel, so one action is never counted twice.
//   - The Graph API version is v19.0 per the Phase 5 brief (the
//     Next.js code uses v21.0; v19.0 is the pinned version for this
//     service — both are supported event endpoints).
//   - A slow or unreachable Meta endpoint must never hang a request:
//     5s timeout, and a failed send never fails the ingest (the
//     event is already logged; the outcome is recorded in metadata).
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// metaPixelOutcome is one pixel's CAPI result, recorded in the
// activity row's metadata under "capi"."pixels" (see
// metaCAPIOutcome). Status is sent or failed; the top-level outcome
// aggregates them.
type metaPixelOutcome struct {
	PixelID    string `json:"pixel_id"`
	Status     string `json:"status"` // sent | failed
	Detail     string `json:"detail"`
	HTTPStatus int    `json:"http_status,omitempty"`
}

// metaCAPIOutcome is the CAPI result recorded in the activity row's
// metadata under the "capi" key. Exactly one place holds the outcome
// (the metadata, not a separate table) — see handlers_events.go.
// Status is the aggregate over every enabled pixel: sent (all sent),
// partial (some sent), failed (none sent), skipped_no_consent,
// unconfigured. Pixels holds the per-pixel outcomes; HTTPStatus at
// the top level is set only when exactly one pixel was attempted,
// preserving the single-pixel shape.
type metaCAPIOutcome struct {
	Status     string             `json:"status"` // sent | partial | failed | skipped_no_consent | unconfigured
	Detail     string             `json:"detail"`
	HTTPStatus int                `json:"http_status,omitempty"`
	EventName  string             `json:"event_name,omitempty"`
	Pixels     []metaPixelOutcome `json:"pixels,omitempty"`
}

// hashEmail is src/lib/meta.ts hashEmail: SHA-256 of the trimmed,
// lowercased email, hex-encoded.
func hashEmail(email string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(strings.ToLower(email))))
	return hex.EncodeToString(sum[:])
}

// capiPayload is the exact JSON shape buildCapiPayload produces:
// {data: [{event_name, event_time, event_id, event_source_url,
// action_source: "website", user_data, custom_data?}],
// test_event_code?}.
func buildCapiPayload(eventName, eventID, eventSourceURL string, email string, customData map[string]any, testEventCode string, nowSeconds int64) map[string]any {
	userData := map[string]any{}
	if email != "" {
		userData["em"] = []string{hashEmail(email)}
	}
	event := map[string]any{
		"event_name":       eventName,
		"event_time":       nowSeconds,
		"event_id":         eventID,
		"event_source_url": eventSourceURL,
		"action_source":    "website",
		"user_data":        userData,
	}
	if len(customData) > 0 {
		event["custom_data"] = customData
	}
	payload := map[string]any{"data": []any{event}}
	if testEventCode != "" {
		payload["test_event_code"] = testEventCode
	}
	return payload
}

// metaPixel is one ad pixel in the meta_pixels settings list
// (JSON array, stored as the settings value). Token is the CAPI
// access token for that pixel; it is never returned by the public
// endpoint and never written to logs. Enabled is a pointer so a
// hand-written entry without the field is live (nil = enabled) —
// the admin UI always writes it explicitly.
type metaPixel struct {
	PixelID string `json:"pixel_id"`
	Token   string `json:"capi_access_token"`
	Label   string `json:"label"`
	Enabled *bool  `json:"enabled,omitempty"`
}

func (p metaPixel) isEnabled() bool { return p.Enabled == nil || *p.Enabled }

// metaConfig is the resolved CAPI configuration for one pixel at one
// ingest: settings row wins, else env, else empty (unconfigured).
type metaConfig struct {
	PixelID       string
	AccessToken   string
	TestEventCode string
	Label         string
}

func (m metaConfig) configured() bool { return m.PixelID != "" && m.AccessToken != "" }

// parseMetaPixels parses the meta_pixels settings value. A malformed
// value is not fatal: the caller falls back to the legacy single
// keys (an admin typo must never silently disable tracking, and a
// bad row must never fail an ingest).
func parseMetaPixels(raw string) []metaPixel {
	if raw == "" {
		return nil
	}
	var list []metaPixel
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	out := list[:0]
	for _, p := range list {
		if p.PixelID == "" {
			continue // an entry without an ID is not a pixel
		}
		out = append(out, p)
	}
	return out
}

// resolveMetaConfigs reads the Meta settings rows and returns one
// config per pixel that can receive CAPI events (enabled, pixel ID
// and access token all present). The meta_pixels list wins when it
// holds at least one usable entry; otherwise the legacy single keys
// apply as a one-pixel list (settings row wins when present and
// non-empty, else the env fallback).
func (s *Server) resolveMetaConfigs(ctx context.Context) []metaConfig {
	testCode := s.Cfg.MetaTestEventCode
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_test_event_code"); err == nil && ok && v != "" {
			testCode = v
		}
	}
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_pixels"); err == nil && ok {
			if list := parseMetaPixels(v); len(list) > 0 {
				configs := []metaConfig{}
				for _, p := range list {
					if !p.isEnabled() || p.PixelID == "" || p.Token == "" {
						continue
					}
					configs = append(configs, metaConfig{PixelID: p.PixelID, AccessToken: p.Token, TestEventCode: testCode, Label: p.Label})
				}
				if len(configs) > 0 {
					return configs
				}
				// The list is authoritative once saved: a list with
				// no CAPI-usable entry means CAPI is unconfigured
				// (the browser may still load a token-less pixel
				// from the same list — see resolvePublicPixelIDs —
				// but CAPI needs a token). The legacy keys apply
				// only while no list is saved.
				return nil
			}
		}
	}
	// Legacy single-pixel path: settings row wins, else env.
	cfg := metaConfig{
		PixelID:       s.Cfg.MetaPixelID,
		AccessToken:   s.Cfg.MetaCAPIToken,
		TestEventCode: testCode,
	}
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_pixel_id"); err == nil && ok && v != "" {
			cfg.PixelID = v
		}
		if v, ok, err := s.Store.GetSetting(ctx, "meta_capi_token"); err == nil && ok && v != "" {
			cfg.AccessToken = v
		}
	}
	if !cfg.configured() {
		return nil
	}
	return []metaConfig{cfg}
}

// resolvePublicPixelIDs returns the enabled pixel IDs the browser
// loads at runtime (IDs only — tokens never leave this service).
// The meta_pixels list wins when it holds at least one enabled entry
// with an ID (a token is not required: the browser Pixel works
// without one); otherwise the legacy single pixel ID applies
// (settings row wins, else the env fallback).
func (s *Server) resolvePublicPixelIDs(ctx context.Context) []string {
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_pixels"); err == nil && ok {
			if list := parseMetaPixels(v); len(list) > 0 {
				// The list is authoritative once saved: a saved list
				// with no enabled entry means no pixels (an empty
				// list), not a fall-through to the legacy key.
				ids := []string{}
				for _, p := range list {
					if p.isEnabled() {
						ids = append(ids, p.PixelID)
					}
				}
				return ids
			}
		}
	}
	id := s.Cfg.MetaPixelID
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_pixel_id"); err == nil && ok && v != "" {
			id = v
		}
	}
	if id == "" {
		return []string{}
	}
	return []string{id}
}

// capiMapping maps a domain event type to the §8 catalogue CAPI event
// name it produces, or "" when the domain event is logged only and
// never forwarded to Meta.
//
// Only three domain events produce CAPI events (plan §8, "server-side
// is the record of truth"): user.verified → CompleteRegistration,
// order.completed → Purchase, waitlist.signed_up → Lead. The legacy
// ActivityEvent names EMAIL_VERIFIED and CHECKOUT_COMPLETED (still
// recorded by the current Next.js app, src/lib/events.ts) map to the
// same CAPI events so history ingested under the old names is
// tracked identically. PageView / ViewContent / Search are Pixel-only
// and are never server-sent.
func capiMapping(domainType string) string {
	switch domainType {
	case "user.verified", "EMAIL_VERIFIED":
		return "CompleteRegistration"
	case "order.completed", "CHECKOUT_COMPLETED":
		return "Purchase"
	case "waitlist.signed_up", "waitlist_signup":
		return "Lead"
	default:
		return ""
	}
}

// capiCustomData builds the custom_data for a mapped event from the
// envelope payload. Purchase carries value (payload "total", falling
// back to "value") and currency; Lead and Purchase carry the
// programme slug as content_name when the payload has one
// (programme_slug, falling back to programme).
func capiCustomData(capiEvent string, payload map[string]any) map[string]any {
	custom := map[string]any{}
	if payload == nil {
		return custom
	}
	if capiEvent == "Purchase" {
		if v, ok := payloadNumber(payload, "total"); ok {
			custom["value"] = v
		} else if v, ok := payloadNumber(payload, "value"); ok {
			custom["value"] = v
		}
		if cur, ok := payload["currency"].(string); ok && cur != "" {
			custom["currency"] = cur
		}
	}
	if slug, ok := payloadString(payload, "programme_slug"); ok {
		custom["content_name"] = slug
	} else if slug, ok := payloadString(payload, "programme"); ok {
		custom["content_name"] = slug
	}
	return custom
}

func payloadNumber(payload map[string]any, key string) (float64, bool) {
	v, ok := payload[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case int:
		return float64(n), true
	}
	return 0, false
}

func payloadString(payload map[string]any, key string) (string, bool) {
	v, ok := payload[key].(string)
	return v, ok && v != ""
}

// httpClient returns the Server's injectable HTTP client, or the
// default client when none is set (tests inject a client pointed at
// a local httptest server).
func (s *Server) httpClient() *http.Client {
	if s.HTTPClient != nil {
		return s.HTTPClient
	}
	return http.DefaultClient
}

// sendCAPIEvent POSTs one event to the Meta Graph API and returns the
// HTTP status. It never invents a delivery: a non-2xx status or a
// transport error is returned as an error with the status attached,
// and the caller records "failed" — the ingest itself still succeeds.
func (s *Server) sendCAPIEvent(ctx context.Context, cfg metaConfig, payload map[string]any) (int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	base := strings.TrimRight(s.Cfg.MetaGraphBaseURL, "/")
	url := fmt.Sprintf("%s/v19.0/%s/events?access_token=%s", base, cfg.PixelID, cfg.AccessToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := s.httpClient()
	// A slow or unreachable Meta endpoint must never hang a request
	// (src/lib/meta.ts uses a 5s timeout; same here).
	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req = req.WithContext(ctxTimeout)
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return res.StatusCode, fmt.Errorf("meta graph API responded %d", res.StatusCode)
	}
	return res.StatusCode, nil
}
