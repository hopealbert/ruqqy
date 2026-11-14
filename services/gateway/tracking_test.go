package main

// Tests for the Go-served tracking assets (2026-11-14): GET
// /tracking.js (Meta's verbatim base code + the AdSense loader) and
// GET /ads.txt.
import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

// --- renderTrackingJS (pure) ----------------------------------------

func TestRenderTrackingJSNoop(t *testing.T) {
	body := renderTrackingJS(trackingConfig{})
	if !strings.Contains(body, "no pixels configured") {
		t.Fatalf("no-op body = %q, want the no-op comment", body)
	}
	if strings.Contains(body, "fbq") || strings.Contains(body, "adsbygoogle") {
		t.Fatalf("no-op body = %q, want no fbq and no AdSense loader", body)
	}
}

func TestRenderTrackingJSValidPixels(t *testing.T) {
	body := renderTrackingJS(trackingConfig{PixelIDs: []string{"123456789012345", "234567890123456"}})
	// Meta's official base code, verbatim — including the guard the
	// hand-rolled version lacked.
	if !strings.Contains(body, "if(f.fbq)return;") {
		t.Fatalf("body lacks the fbq guard:\n%s", body)
	}
	if !strings.Contains(body, "https://connect.facebook.net/en_US/fbevents.js") {
		t.Fatalf("body lacks the fbevents.js URL:\n%s", body)
	}
	if !strings.Contains(body, "fbq('init', '123456789012345');") || !strings.Contains(body, "fbq('init', '234567890123456');") {
		t.Fatalf("body lacks one fbq('init') per pixel:\n%s", body)
	}
	// Exactly ONE PageView for the initial load (the SPA hook fires
	// it on later navigations, never twice for one view).
	if n := strings.Count(body, "fbq('track', 'PageView');"); n != 1 {
		t.Fatalf("PageView count = %d, want 1:\n%s", n, body)
	}
}

func TestRenderTrackingJSInvalidIDsDropped(t *testing.T) {
	body := renderTrackingJS(trackingConfig{PixelIDs: []string{"123456789012345", "123", "abc", ""}})
	if strings.Contains(body, "'123'") || strings.Contains(body, "'abc'") || strings.Contains(body, "''") {
		t.Fatalf("body rendered an invalid pixel ID:\n%s", body)
	}
	if !strings.Contains(body, "fbq('init', '123456789012345');") {
		t.Fatalf("body lacks the valid pixel's init:\n%s", body)
	}
}

func TestRenderTrackingJSAdSense(t *testing.T) {
	// Enabled + a valid publisher ID: the loader is present, once,
	// with crossorigin="anonymous".
	body := renderTrackingJS(trackingConfig{AdSenseEnabled: true, AdSensePublisherID: "ca-pub-1234567890123456"})
	if n := strings.Count(body, "pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-1234567890123456"); n != 1 {
		t.Fatalf("AdSense loader count = %d, want 1:\n%s", n, body)
	}
	if !strings.Contains(body, `crossorigin','anonymous'`) {
		t.Fatalf("AdSense loader lacks crossorigin=\"anonymous\":\n%s", body)
	}
	// Flag on but no/invalid ID: no loader.
	if body := renderTrackingJS(trackingConfig{AdSenseEnabled: true}); strings.Contains(body, "adsbygoogle") {
		t.Fatalf("flag-on-no-id body loads AdSense:\n%s", body)
	}
	if body := renderTrackingJS(trackingConfig{AdSenseEnabled: true, AdSensePublisherID: "pub-123"}); strings.Contains(body, "adsbygoogle") {
		t.Fatalf("flag-on-bad-id body loads AdSense:\n%s", body)
	}
	// ID set but flag off: no loader.
	if body := renderTrackingJS(trackingConfig{AdSensePublisherID: "ca-pub-1234567890123456"}); strings.Contains(body, "adsbygoogle") {
		t.Fatalf("flag-off body loads AdSense:\n%s", body)
	}
}

// --- HTTP: /tracking.js and /ads.txt ----------------------------------

// fakePlatform answers the platform service's public endpoints the
// gateway reads (the apierr {"data": ...} envelope).
func fakePlatform(t *testing.T, pixels []string, publisherID string, enabled bool) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/platform/public/meta-pixels", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ids := pixels
		if ids == nil {
			ids = []string{}
		}
		_, _ = w.Write([]byte(`{"data":{"pixel_ids":` + jsonList(ids) + `}}`))
	})
	mux.HandleFunc("/api/v1/platform/public/adsense", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		en := "false"
		if enabled {
			en = "true"
		}
		_, _ = w.Write([]byte(`{"data":{"publisher_id":"` + publisherID + `","enabled":` + en + `}}`))
	})
	return httptest.NewServer(mux)
}

func jsonList(ids []string) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = `"` + id + `"`
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func testTrackingRouter(svc *trackingService) *gin.Engine {
	r := gin.New()
	r.GET("/tracking.js", svc.handleTrackingJS)
	r.GET("/ads.txt", svc.handleAdsTXT)
	return r
}

func TestTrackingJSHandler(t *testing.T) {
	platform := fakePlatform(t, []string{"123456789012345"}, "ca-pub-1234567890123456", true)
	defer platform.Close()
	svc := newTrackingService(platform.URL)
	r := testTrackingRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/tracking.js", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("tracking.js status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/javascript") {
		t.Fatalf("Content-Type = %q, want application/javascript", ct)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("no ETag on tracking.js")
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age=60") {
		t.Fatalf("Cache-Control = %q, want public, max-age=60", cc)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "fbq('init', '123456789012345');") {
		t.Fatalf("body lacks the pixel init:\n%s", body)
	}
	if !strings.Contains(body, "pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-1234567890123456") {
		t.Fatalf("body lacks the AdSense loader:\n%s", body)
	}
	// If-None-Match with the same ETag: 304, empty body.
	req = httptest.NewRequest(http.MethodGet, "/tracking.js", nil)
	req.Header.Set("If-None-Match", etag)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("If-None-Match: status %d body %d bytes, want 304 + empty", rec.Code, rec.Body.Len())
	}
}

func TestTrackingJSHandlerPlatformDown(t *testing.T) {
	// A platform outage is a 200 no-op, never a 5xx — the page must
	// not break because tracking is down.
	svc := newTrackingService("http://127.0.0.1:1") // nothing listens
	r := testTrackingRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/tracking.js", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("platform-down tracking.js status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "no pixels configured") {
		t.Fatalf("platform-down body = %q, want the no-op", rec.Body.String())
	}
}

func TestAdsTXTHandler(t *testing.T) {
	platform := fakePlatform(t, nil, "ca-pub-1234567890123456", false)
	defer platform.Close()
	svc := newTrackingService(platform.URL)
	r := testTrackingRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/ads.txt", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ads.txt status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("Content-Type = %q, want text/plain", ct)
	}
	want := "google.com, pub-1234567890123456, DIRECT, f08c47fec0942fa0\n"
	if rec.Body.String() != want {
		t.Fatalf("ads.txt body = %q, want %q", rec.Body.String(), want)
	}
	// A valid publisher ID is served even while advertising is
	// switched off (AdSense's review needs it first).
	if rec.Header().Get("ETag") == "" {
		t.Fatal("no ETag on ads.txt")
	}
}

func TestAdsTXTHandlerNoPublisherID(t *testing.T) {
	platform := fakePlatform(t, nil, "", false)
	defer platform.Close()
	svc := newTrackingService(platform.URL)
	r := testTrackingRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/ads.txt", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("no-publisher ads.txt status = %d, want 404 (body %s)", rec.Code, rec.Body.String())
	}
}

func TestAdsTXTHandlerPlatformDown(t *testing.T) {
	svc := newTrackingService("http://127.0.0.1:1")
	r := testTrackingRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/ads.txt", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("platform-down ads.txt status = %d, want 404", rec.Code)
	}
}
