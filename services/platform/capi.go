// Meta Conversions API (server-side events) — a port of
// src/lib/meta.ts (buildCapiPayload, hashEmail, sendCapiEvent).
//
// Config lives in settings (platform service): meta_pixels — a JSON
// list of ad pixels [{pixel_id, capi_access_token, label, enabled}] —
// plus the legacy single keys meta_pixel_id / meta_capi_token and
// meta_test_event_code. Precedence: the meta_pixels list wins when
// present and non-empty (a usable entry has a valid pixel_id); otherwise
// the legacy keys apply as a one-pixel list (settings row wins when
// present and non-empty, else the env fallback
// NEXT_PUBLIC_META_PIXEL_ID / META_CAPI_ACCESS_TOKEN /
// META_TEST_EVENT_CODE). With nothing configured the event is
// recorded only and never sent (see recordCapiOutcome).
//
// A pixel is added at runtime through the admin settings UI — no
// rebuild, no redeploy. The browser learns the enabled pixel IDs
// from the Go-served /tracking.js (gateway GET /tracking.js, which
// renders the ids this service resolves); every mapped event is sent
// by CAPI to every enabled pixel with a token, with the SAME shared
// event_id (dedup per pixel).
//
// THE DEDUP CONTRACT — this is the rule the whole integration stands
// or falls on:
//   - event_id is generated ONCE, deterministically, from the
//     business record: tracking.EventID(domainType, aggregateID)
//     (UUIDv5). The browser event and the server event for the same
//     conversion MUST carry the same event_id and the same
//     event_name, or Meta counts it twice. A fresh random UUID per
//     route is a dedup failure. The services (commerce, identity,
//     content) write the deterministic event_id into their outbox
//     rows, so the envelope the relay delivers here already carries
//     it; forwardToCAPI uses body.EventID verbatim — it never
//     invents one.
//   - event_time is the time the action happened (the envelope's
//     occurred_at), not the time CAPI sends it. Meta rejects events
//     older than 7 days; the envelope is normally seconds old.
//   - user_data: em and ph are SHA-256 of the NORMALISED value
//     (email: trim + lowercase; phone: digits only, keeping the
//     country code). fbp, fbc, client_ip_address and
//     client_user_agent are sent RAW — hashing them breaks Meta's
//     matching. fbc is synthesised from fbclid when the browser had
//     no _fbc cookie (fb.1.<unixMillis>.<fbclid>).
//   - A retry reuses the SAME payload (same event_id). Meta dedupes
//     a retried identical event_id + event_name within 48h.
//   - test_event_code is sent only in non-production (see
//     Config.isProduction — ENVIRONMENT, default production).
//   - One CAPI request carries exactly one event, well under Meta's
//     1000-events-per-request limit.
//
// Rules carried over from src/lib/meta.ts and plan §8:
//   - Consent first: consent=false logs the event but never forwards
//     it to Meta.
//   - The Graph API version is v19.0 per the Phase 5 brief (the
//     Next.js code uses v21.0; v19.0 is the pinned version for this
//     service — both are supported event endpoints).
//   - A slow or unreachable Meta endpoint must never hang a request:
//     5s timeout per attempt (one retry on transport failure or a
//     5xx), and a failed send never fails the ingest (the event is
//     already logged; the outcome is recorded in metadata).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hopealbert/ruqqy/shared/tracking"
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

// capiEventInput is the data one CAPI event is built from. It is a
// plain struct (not a map) so the hashing and dedup rules are visible
// at the call site. EventID MUST be the deterministic
// tracking.EventID(domainType, aggregateID) — never a fresh UUID —
// and it MUST be the same value the browser fired for the same
// conversion. EventTimeUnix is the action's time (the envelope's
// occurred_at), not time.Now().
type capiEventInput struct {
	EventName      string
	EventID        string
	EventSourceURL string
	Email          string
	Phone          string
	Tracking       tracking.Context
	EventTimeUnix  int64
	CustomData     map[string]any
	TestEventCode  string
}

// buildCapiPayload builds the exact JSON shape the Graph API
// expects: {data: [{event_name, event_time, event_id,
// event_source_url, action_source: "website", user_data,
// custom_data?}], test_event_code?}.
//
// user_data rules (dedup-critical):
//   - em: SHA-256 of the normalised email (trim + lowercase).
//   - ph: SHA-256 of the normalised phone (digits only).
//   - fbp / fbc / client_ip_address / client_user_agent: RAW, never
//     hashed. fbc is synthesised from fbclid when the browser had
//     no _fbc cookie.
func buildCapiPayload(in capiEventInput) map[string]any {
	userData := map[string]any{}
	if em := tracking.HashEmail(in.Email); em != "" {
		userData["em"] = []string{em}
	}
	if ph := tracking.HashPhone(in.Phone); ph != "" {
		userData["ph"] = []string{ph}
	}
	if in.Tracking.FBP != "" {
		userData["fbp"] = in.Tracking.FBP
	}
	if fbc := tracking.SynthesiseFBC(in.Tracking.FBC, in.Tracking.FBCLID, in.EventTimeUnix*1000); fbc != "" {
		userData["fbc"] = fbc
	}
	if in.Tracking.ClientIP != "" {
		userData["client_ip_address"] = in.Tracking.ClientIP
	}
	if in.Tracking.ClientUA != "" {
		userData["client_user_agent"] = in.Tracking.ClientUA
	}
	event := map[string]any{
		"event_name":       in.EventName,
		"event_time":       in.EventTimeUnix,
		"event_id":         in.EventID,
		"event_source_url": in.EventSourceURL,
		"action_source":    "website",
		"user_data":        userData,
	}
	if len(in.CustomData) > 0 {
		event["custom_data"] = in.CustomData
	}
	payload := map[string]any{"data": []any{event}}
	if in.TestEventCode != "" {
		payload["test_event_code"] = in.TestEventCode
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

// testEventCode returns the test_event_code to send, or "" when this
// service is production. A test code in production would send real
// conversions to Meta's test-events view and must never happen; the
// code is read from settings (meta_test_event_code wins over env)
// and then dropped here when production.
func (s *Server) testEventCode(ctx context.Context) string {
	if s.Cfg.isProduction() {
		return ""
	}
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_test_event_code"); err == nil && ok && v != "" {
			return v
		}
	}
	return s.Cfg.MetaTestEventCode
}

// resolveMetaConfigs reads the Meta settings rows and returns one
// config per pixel that can receive CAPI events (enabled, a VALID
// pixel ID, and an access token all present). The meta_pixels list
// wins when it holds at least one usable entry; otherwise the legacy
// single keys apply as a one-pixel list (settings row wins when
// present and non-empty, else the env fallback). Pixel IDs are
// validated (15–16 digits) — an invalid saved ID is dropped, not
// sent to Meta.
func (s *Server) resolveMetaConfigs(ctx context.Context) []metaConfig {
	testCode := s.testEventCode(ctx)
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_pixels"); err == nil && ok {
			if list := parseMetaPixels(v); len(list) > 0 {
				configs := []metaConfig{}
				for _, p := range list {
					if !p.isEnabled() || !tracking.IsValidPixelID(p.PixelID) || p.Token == "" {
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
	if !cfg.configured() || !tracking.IsValidPixelID(cfg.PixelID) {
		return nil
	}
	return []metaConfig{cfg}
}

// resolvePublicPixelIDs returns the enabled pixel IDs the browser
// loads at runtime (IDs only — tokens never leave this service).
// The meta_pixels list wins when it holds at least one enabled entry
// with an ID (a token is not required: the browser Pixel works
// without one); otherwise the legacy single pixel ID applies
// (settings row wins, else the env fallback). Pixel IDs are validated
// (15–16 digits) — an invalid saved ID is dropped, not served.
func (s *Server) resolvePublicPixelIDs(ctx context.Context) []string {
	if s.Store != nil {
		if v, ok, err := s.Store.GetSetting(ctx, "meta_pixels"); err == nil && ok {
			if list := parseMetaPixels(v); len(list) > 0 {
				// The list is authoritative once saved: a saved list
				// with no enabled entry means no pixels (an empty
				// list), not a fall-through to the legacy key.
				ids := []string{}
				for _, p := range list {
					if p.isEnabled() && tracking.IsValidPixelID(p.PixelID) {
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
	if id == "" || !tracking.IsValidPixelID(id) {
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
	case "EMAIL_VERIFIED":
		return "CompleteRegistration"
	case "CHECKOUT_COMPLETED":
		return "Purchase"
	case "waitlist_signup":
		return "Lead"
	default:
		return tracking.EventNameFor(domainType)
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

// parseTrackingContext reads the browser tracking context from the
// envelope payload's "tracking" object (fbp / fbc / fbclid /
// client_ip_address / client_user_agent). It is the browser's
// session data for the conversion — the _fbp/_fbc cookies and the
// fbclid the BFF read — carried here so the server event matches
// the same browser session. An absent or malformed object is an
// empty context (Meta matching degrades to the email only); it is
// never an error.
func parseTrackingContext(payload map[string]any) tracking.Context {
	var ctx tracking.Context
	if payload == nil {
		return ctx
	}
	raw, ok := payload["tracking"].(map[string]any)
	if !ok {
		return ctx
	}
	if v, ok := raw["fbp"].(string); ok {
		ctx.FBP = v
	}
	if v, ok := raw["fbc"].(string); ok {
		ctx.FBC = v
	}
	if v, ok := raw["fbclid"].(string); ok {
		ctx.FBCLID = v
	}
	if v, ok := raw["client_ip_address"].(string); ok {
		ctx.ClientIP = v
	}
	if v, ok := raw["client_user_agent"].(string); ok {
		ctx.ClientUA = v
	}
	return ctx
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
//
// One retry: a transport failure or a 5xx is retried ONCE after
// 500ms, with the SAME payload (same event_id). Meta dedupes a
// retried identical event_id + event_name within 48h, so the retry
// cannot double-count. A 4xx is never retried (the payload is the
// problem, not the network).
func (s *Server) sendCAPIEvent(ctx context.Context, cfg metaConfig, payload map[string]any) (int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	base := strings.TrimRight(s.Cfg.MetaGraphBaseURL, "/")
	url := fmt.Sprintf("%s/v19.0/%s/events?access_token=%s", base, cfg.PixelID, cfg.AccessToken)
	client := s.httpClient()
	var lastStatus int
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return lastStatus, lastErr
			case <-time.After(500 * time.Millisecond):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")
		// A slow or unreachable Meta endpoint must never hang a
		// request (src/lib/meta.ts uses a 5s timeout; same here).
		ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
		req = req.WithContext(ctxTimeout)
		res, err := client.Do(req)
		cancel()
		if err != nil {
			lastStatus, lastErr = 0, err
			continue // transport failure: retry once
		}
		status := res.StatusCode
		res.Body.Close()
		if status >= 200 && status < 300 {
			return status, nil
		}
		lastStatus, lastErr = status, fmt.Errorf("meta graph API responded %d", status)
		if status < 500 {
			return status, lastErr // 4xx: the payload is wrong; never retry
		}
		// 5xx: retry once.
	}
	return lastStatus, lastErr
}
