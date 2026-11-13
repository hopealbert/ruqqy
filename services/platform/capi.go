// Meta Conversions API (server-side events) — a port of
// src/lib/meta.ts (buildCapiPayload, hashEmail, sendCapiEvent).
//
// Config lives in settings (platform service): meta_pixel_id,
// meta_capi_token, meta_test_event_code. Precedence: settings row
// wins when present and non-empty, else the env fallback
// (NEXT_PUBLIC_META_PIXEL_ID / META_CAPI_ACCESS_TOKEN /
// META_TEST_EVENT_CODE), else unconfigured — in which case the event
// is recorded only and never sent (see recordCapiOutcome).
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

// metaCAPIOutcome is the CAPI result recorded in the activity row's
// metadata under the "capi" key. Exactly one place holds the outcome
// (the metadata, not a separate table) — see handlers_events.go.
type metaCAPIOutcome struct {
	Status     string `json:"status"` // sent | skipped_no_consent | unconfigured | failed
	Detail     string `json:"detail"`
	HTTPStatus int    `json:"http_status,omitempty"`
	EventName  string `json:"event_name,omitempty"`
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

// metaConfig is the resolved CAPI configuration for one ingest:
// settings row wins, else env, else empty (unconfigured).
type metaConfig struct {
	PixelID       string
	AccessToken   string
	TestEventCode string
}

func (m metaConfig) configured() bool { return m.PixelID != "" && m.AccessToken != "" }

// resolveMetaConfig reads the three Meta settings rows (a present,
// non-empty row wins) and falls back to the env values in Config.
func (s *Server) resolveMetaConfig(ctx context.Context) metaConfig {
	cfg := metaConfig{
		PixelID:       s.Cfg.MetaPixelID,
		AccessToken:   s.Cfg.MetaCAPIToken,
		TestEventCode: s.Cfg.MetaTestEventCode,
	}
	if s.Store == nil {
		return cfg
	}
	if v, ok, err := s.Store.GetSetting(ctx, "meta_pixel_id"); err == nil && ok && v != "" {
		cfg.PixelID = v
	}
	if v, ok, err := s.Store.GetSetting(ctx, "meta_capi_token"); err == nil && ok && v != "" {
		cfg.AccessToken = v
	}
	if v, ok, err := s.Store.GetSetting(ctx, "meta_test_event_code"); err == nil && ok && v != "" {
		cfg.TestEventCode = v
	}
	return cfg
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
