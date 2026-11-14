// Go-served tracking assets — GET /tracking.js and GET /ads.txt.
//
// The Go backend owns ALL tracking logic and config; the frontend
// is a thin loader (one <script src> include of /tracking.js in the
// root layout, one SPA PageView hook, and the AdSense <ins> units).
// There is no GTM, no CAPI Gateway, and no runtime fetch of pixel
// IDs from the browser.
//
// GET /tracking.js renders, on every request, Meta's VERBATIM
// official base code (including the `if(f.fbq)return;` guard — the
// hand-rolled version the frontend used to inline lacked it, which
// is a double-init risk) templated with the CURRENT enabled pixel
// IDs from the platform service settings (one fbq('init', id) per
// pixel, one fbq('track', 'PageView')), plus the AdSense loader
// script only when AdSense is enabled AND a valid publisher ID is
// set. A pixel added in admin settings is live on the next page
// load — no rebuild, no redeploy.
//
// Caching: the response carries an ETag derived from the rendered
// body (a settings change renders different bytes, so a new ETag),
// Cache-Control `public, max-age=60`, and honours If-None-Match
// with a 304. When no pixel is configured and AdSense is off, the
// endpoint returns a minimal valid no-op script (a comment), never
// an error, so the frontend include can never break the page. A
// platform outage is the same: the no-op is rendered and the error
// is logged, so a tracking outage never breaks the page.
//
// GET /ads.txt serves the AdSense authorised-sellers file with the
// real publisher ID (google.com, pub-<digits>, DIRECT,
// f08c47fec0942fa0) — only when a valid publisher ID is set, else
// 404. Ads.txt is a public asset; it is served by the gateway, not
// the frontend, so it is live at https://ruqqy.com/ads.txt (the
// gateway is at api.ruqqy.com behind the same Caddy host).
//
// Both routes are public (no auth) and share the public 600/min/IP
// rate limit. The gateway reaches the platform over the compose
// network (UPSTREAM_PLATFORM) — the browser never talks to the
// platform directly for these assets.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// metaBaseCode is Meta's official Pixel base code, VERBATIM —
// including the `if(f.fbq)return;` guard. Do not "improve" it: the
// hand-rolled version the frontend used to inline dropped the guard
// and rebuilt the queue by hand, which is how the double-init and
// double-PageView bugs happened. (Source: Meta's Get Started
// documentation; see docs/TRACKING-GO.md.)
const metaBaseCode = `!function(f,b,e,v,n,t,s)
{if(f.fbq)return;n=f.fbq=function(){n.callMethod?
n.callMethod.apply(n,arguments):n.queue.push(arguments)};
if(!f._fbq)f._fbq=n;n.push=n;n.loaded=!0;n.version='2.0';
n.queue=[];t=b.createElement(e);t.async=!0;
t.src=v;s=b.getElementsByTagName(e)[0];
s.parentNode.insertBefore(t,s)}(window, document,'script',
'https://connect.facebook.net/en_US/fbevents.js');`

// trackingConfig is the current tracking configuration as resolved
// from the platform service's public endpoints.
type trackingConfig struct {
	PixelIDs           []string
	AdSensePublisherID string
	AdSenseEnabled     bool
}

// trackingService renders the Go-served tracking assets. platformBase
// is the platform service's base URL (UPSTREAM_PLATFORM). client is
// the HTTP client used to read the platform's public endpoints; a
// nil client uses the default with a 2s timeout. Tests inject a
// client pointed at a local httptest server.
type trackingService struct {
	platformBase string
	client       *http.Client
}

func newTrackingService(platformBase string) *trackingService {
	return &trackingService{
		platformBase: strings.TrimRight(platformBase, "/"),
		client:       &http.Client{Timeout: 2 * time.Second},
	}
}

// fetchConfig reads the enabled pixel IDs and the AdSense config
// from the platform service's public endpoints (IDs and AdSense
// settings only — tokens never leave the platform, and the public
// endpoints return none). A failure here is NOT fatal for the
// caller: an unreachable platform, a non-2xx, or a bad body means
// "no tracking configured" and the no-op asset is rendered. The
// error is returned for logging only.
func (t *trackingService) fetchConfig(ctx context.Context) (trackingConfig, error) {
	var cfg trackingConfig
	ids, err := t.fetchPixelIDs(ctx)
	if err != nil {
		return cfg, err
	}
	cfg.PixelIDs = ids
	pub, enabled, err := t.fetchAdSense(ctx)
	if err != nil {
		return cfg, err
	}
	cfg.AdSensePublisherID = pub
	cfg.AdSenseEnabled = enabled
	return cfg, nil
}

// fetchJSON GETs a platform public endpoint and decodes its
// apierr envelope {"data": {...}} into out. It is the one place the
// envelope shape is assumed.
func (t *trackingService) fetchJSON(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.platformBase+path, nil)
	if err != nil {
		return err
	}
	res, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("platform %s answered %d", path, res.StatusCode)
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&envelope); err != nil {
		return err
	}
	return json.Unmarshal(envelope.Data, out)
}

func (t *trackingService) fetchPixelIDs(ctx context.Context) ([]string, error) {
	var out struct {
		PixelIDs []string `json:"pixel_ids"`
	}
	if err := t.fetchJSON(ctx, "/api/v1/platform/public/meta-pixels", &out); err != nil {
		return nil, err
	}
	// Defence in depth: the platform validates at resolve time, but
	// the renderer never trusts the wire — an invalid ID is dropped
	// rather than emitted into a page.
	ids := []string{}
	for _, id := range out.PixelIDs {
		if tracking.IsValidPixelID(id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (t *trackingService) fetchAdSense(ctx context.Context) (publisherID string, enabled bool, err error) {
	var out struct {
		PublisherID string `json:"publisher_id"`
		Enabled     bool   `json:"enabled"`
	}
	if err := t.fetchJSON(ctx, "/api/v1/platform/public/adsense", &out); err != nil {
		return "", false, err
	}
	// Defence in depth: only a valid publisher ID may reach a page.
	if !tracking.IsValidAdSenseClient(out.PublisherID) {
		return "", out.Enabled, nil
	}
	return out.PublisherID, out.Enabled, nil
}

// renderTrackingJS renders the tracking.js body for cfg. It is a
// pure function of the config so it can be tested without HTTP.
// Pixel IDs are validated here too (the last line of defence before
// bytes reach a browser) — an invalid ID is dropped, never emitted.
func renderTrackingJS(cfg trackingConfig) string {
	ids := []string{}
	for _, id := range cfg.PixelIDs {
		if tracking.IsValidPixelID(id) {
			ids = append(ids, id)
		}
	}
	adsenseOn := cfg.AdSenseEnabled && tracking.IsValidAdSenseClient(cfg.AdSensePublisherID)
	var b strings.Builder
	if len(ids) == 0 && !adsenseOn {
		// No-op: a valid script that does nothing. The frontend's
		// <script src> include must never break the page.
		b.WriteString("/* Ruqqy tracking: no pixels configured and AdSense is off. */\n")
		return b.String()
	}
	if len(ids) > 0 {
		b.WriteString(metaBaseCode)
		b.WriteString("\n")
		for _, id := range ids {
			// One fbq('init', id) per enabled pixel, then ONE
			// PageView for the initial load. The SPA hook fires
			// PageView on client-side navigations only (skipping
			// the first load) — never twice for one view.
			fmt.Fprintf(&b, "fbq('init', '%s');\n", id)
		}
		b.WriteString("fbq('track', 'PageView');\n")
	}
	if adsenseOn {
		// Google's AdSense loader, emitted once, with
		// crossorigin="anonymous" exactly as Google publishes it.
		// Manual units only — Auto ads are OFF (see docs/ADSENSE.md).
		fmt.Fprintf(&b, `(function(){var s=document.createElement('script');s.async=true;s.src='https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=%s';s.setAttribute('crossorigin','anonymous');document.head.appendChild(s);})();`+"\n", cfg.AdSensePublisherID)
	}
	return b.String()
}

// etag returns the quoted SHA-256 ETag for a rendered body.
func etag(body string) string {
	sum := sha256.Sum256([]byte(body))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

// handleTrackingJS serves GET /tracking.js. The ETag is derived from
// the rendered body, so a settings change (a new pixel, AdSense
// switched on) renders different bytes and a new ETag — the browser
// picks it up on the next load without a rebuild or redeploy.
func (t *trackingService) handleTrackingJS(c *gin.Context) {
	cfg, err := t.fetchConfig(c.Request.Context())
	if err != nil {
		// A tracking outage never breaks the page: render the
		// no-op and log. (The pixel IDs / AdSense config stay
		// empty, which is the same shape as "not configured".)
		c.Error(err) // gin's logger records it; the response is still 200
		cfg = trackingConfig{}
	}
	body := renderTrackingJS(cfg)
	tag := etag(body)
	c.Header("ETag", tag)
	c.Header("Cache-Control", "public, max-age=60")
	if c.GetHeader("If-None-Match") == tag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("Content-Type", "application/javascript; charset=utf-8")
	c.String(http.StatusOK, "%s", body)
}

// handleAdsTXT serves GET /ads.txt — the AdSense authorised-sellers
// file. It is only served when a valid publisher ID is set;
// otherwise it is a 404 (an ads.txt with no real publisher ID would
// be worse than none). It does NOT depend on the adsense_enabled
// flag: ads.txt declares the authorised seller for the publisher ID,
// and AdSense's review needs it even while advertising is switched
// off on the site.
func (t *trackingService) handleAdsTXT(c *gin.Context) {
	cfg, err := t.fetchConfig(c.Request.Context())
	if err != nil {
		c.Error(err)
		c.Status(http.StatusNotFound)
		return
	}
	digits := tracking.AdSensePublisherDigits(cfg.AdSensePublisherID)
	if digits == "" {
		c.Status(http.StatusNotFound)
		return
	}
	body := fmt.Sprintf("google.com, %s, DIRECT, f08c47fec0942fa0\n", digits)
	tag := etag(body)
	c.Header("ETag", tag)
	c.Header("Cache-Control", "public, max-age=3600")
	if c.GetHeader("If-None-Match") == tag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.String(http.StatusOK, "%s", body)
}
