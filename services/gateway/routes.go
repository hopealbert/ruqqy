package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hopealbert/ruqqy/shared/apierr"
)

// Route policy (REBUILD-BACKEND-PLAN.md §4, §6, §7):
//
//   - Public (no auth, 600/min/IP): catalogue reads, content blog/pages/
//     pathways, POST /content/waitlist, identity /auth/*, commerce
//     pricing, catalogue search.
//   - Authenticated (JWT required, 300/min/user): /me, learning,
//     checkout, platform event ingestion.
//   - Admin (JWT + role ADMIN): /admin/* write and admin reads, except
//     catalogue writes, which are ADMIN-or-staff (the service re-checks
//     the programme-scoped grant per resource — see plan §6).
//   - Auth endpoints (identity /auth/*): 5/min/IP, burst 10.
//
// Every route proxies to its upstream service; an unreachable upstream
// answers 501 NOT_IMPLEMENTED (see proxy.go) until that service is
// built in a later phase.
func registerRoutes(r *gin.Engine, cfg gatewayConfig) {
	u := cfg.upstreams
	v1 := r.Group("/api/v1")

	// Gateway-level health, alongside /healthz and /health.
	v1.GET("/health", func(c *gin.Context) {
		apierr.WriteData(c.Writer, http.StatusOK, gin.H{"status": "ok", "service": "gateway"})
	})

	public := limitByIP(600, 600)   // public catalogue/content: 600/min/IP
	authed := limitByUser(300, 300) // general API: 300/min/user
	authRoute := limitByIP(5, 10)   // auth endpoints: 5/min/IP, burst 10
	requireAuth := authRequiredMiddleware()
	requireAdmin := adminRequiredMiddleware()

	// -- Tracking (Go-served) -----------------------------------------
	// GET /tracking.js renders Meta's official base code with the
	// current enabled pixel IDs + the AdSense loader (see
	// tracking.go); GET /ads.txt serves the AdSense
	// authorised-sellers file. Both are public assets served by the
	// gateway (the browser reaches them at https://api.ruqqy.com)
	// and share the public rate limit. The frontend includes
	// /tracking.js with a single <script src> tag — it never fetches
	// pixel IDs or AdSense config itself.
	trackingSvc := newTrackingService(u.platform)
	r.GET("/tracking.js", public, trackingSvc.handleTrackingJS)
	r.GET("/ads.txt", public, trackingSvc.handleAdsTXT)

	// -- Identity -------------------------------------------------------
	identity := v1.Group("/identity")
	{
		// Public auth endpoints (strict rate limit).
		auth := identity.Group("/auth", authRoute)
		{
			auth.POST("/signup", proxyTo(u.identity))
			auth.POST("/verify-email", proxyTo(u.identity))
			auth.POST("/resend-verification", proxyTo(u.identity))
			auth.POST("/signin", proxyTo(u.identity))
			auth.POST("/refresh", proxyTo(u.identity))
			auth.POST("/signout", proxyTo(u.identity))
			auth.POST("/forgot-password", proxyTo(u.identity))
			auth.POST("/reset-password", proxyTo(u.identity))
			auth.GET("/google", proxyTo(u.identity))
			auth.GET("/google/callback", proxyTo(u.identity))
		}
		// Authenticated profile.
		me := identity.Group("", requireAuth, authed)
		{
			me.GET("/me", proxyTo(u.identity))
			me.PATCH("/me", proxyTo(u.identity))
			me.POST("/me/change-password", proxyTo(u.identity))
		}
		// Admin user management. The gateway lets ADMIN-or-staff through
		// (staffRequiredMiddleware); the identity service enforces the
		// exact grant (MANAGE_USERS for reads/updates, ADMIN-only for
		// granting). Other services' admin groups stay ADMIN-only until
		// their phases adopt the same pattern.
		admin := identity.Group("/admin", requireAuth, staffRequiredMiddleware(), authed)
		{
			admin.GET("/users", proxyTo(u.identity))
			admin.PATCH("/users/:id", proxyTo(u.identity))
			admin.GET("/users/:id/permissions", proxyTo(u.identity))
			admin.PUT("/users/:id/permissions", proxyTo(u.identity))
		}
	}

	// -- Catalogue ------------------------------------------------------
	// Reads are public; writes are ADMIN-or-staff (staffRequiredMiddleware)
	// because programme-scoped grants are re-checked by the service
	// itself — see plan §6. The gateway only lets ADMIN-or-staff
	// through; it cannot know which grant a staff user holds.
	catalogue := v1.Group("/catalogue")
	{
		pub := catalogue.Group("", public)
		{
			pub.GET("/programmes", proxyTo(u.catalogue))
			pub.GET("/programmes/:slug", proxyTo(u.catalogue))
			pub.GET("/programmes/:slug/documents/:docSlug", proxyTo(u.catalogue))
			pub.GET("/programmes/:slug/preview/:n", proxyTo(u.catalogue))
			pub.GET("/courses/:slug", proxyTo(u.catalogue))
			pub.GET("/courses/:slug/lessons/:n", proxyTo(u.catalogue))
			pub.GET("/search", proxyTo(u.catalogue))
			// Pathways live in the catalogue service (pathways table),
			// not content (plan §4.6) — moved here from the content
			// group in Phase 2. docs/api/content.yaml still documents
			// the old /content/pathways/:slug path; Phase 5 owns that
			// spec and should remove it.
			pub.GET("/pathways", proxyTo(u.catalogue))
			pub.GET("/pathways/:slug", proxyTo(u.catalogue))
		}
		// Lesson lookups for service-to-service use (learning service):
		// lesson metadata by id and a programme's full lesson list.
		// Authenticated only; the learning service enforces enrolment
		// itself, so the gateway does not gate beyond auth.
		authedCat := catalogue.Group("", requireAuth, authed)
		{
			authedCat.GET("/lessons/:id", proxyTo(u.catalogue))
			authedCat.GET("/programmes/:slug/lessons", proxyTo(u.catalogue))
			authedCat.GET("/programmes/by-id/:id", proxyTo(u.catalogue))
			authedCat.GET("/courses/by-id/:id", proxyTo(u.catalogue))
		}
		admin := catalogue.Group("", requireAuth, staffRequiredMiddleware(), authed)
		{
			// Shapes match docs/api/catalogue.yaml exactly (coordinator fix:
			// lesson/document writes nest under their course; publish
			// toggles are PATCH).
			admin.POST("/programmes", proxyTo(u.catalogue))
			admin.PUT("/programmes/:slug", proxyTo(u.catalogue))
			admin.DELETE("/programmes/:slug", proxyTo(u.catalogue))
			admin.PATCH("/programmes/:slug/publish", proxyTo(u.catalogue))
			admin.POST("/courses", proxyTo(u.catalogue))
			admin.PUT("/courses/:slug", proxyTo(u.catalogue))
			admin.DELETE("/courses/:slug", proxyTo(u.catalogue))
			admin.PATCH("/courses/:slug/publish", proxyTo(u.catalogue))
			admin.POST("/courses/:slug/lessons", proxyTo(u.catalogue))
			admin.PUT("/courses/:slug/lessons/:n", proxyTo(u.catalogue))
			admin.DELETE("/courses/:slug/lessons/:n", proxyTo(u.catalogue))
			admin.PATCH("/courses/:slug/lessons/:n/publish", proxyTo(u.catalogue))
			admin.POST("/courses/:slug/documents", proxyTo(u.catalogue))
			admin.PUT("/documents/:id", proxyTo(u.catalogue))
			admin.DELETE("/documents/:id", proxyTo(u.catalogue))
		}
	}

	// -- Learning -------------------------------------------------------
	learning := v1.Group("/learning", requireAuth, authed)
	{
		learning.GET("/dashboard", proxyTo(u.learning))
		learning.GET("/programmes/:slug/progress", proxyTo(u.learning))
		learning.POST("/sessions/:lessonId/complete", proxyTo(u.learning))
		learning.POST("/milestones/:id/complete", proxyTo(u.learning))
		learning.POST("/scores", proxyTo(u.learning))
		learning.GET("/scores", proxyTo(u.learning))
		learning.GET("/calendar", proxyTo(u.learning))
		// Manual enrolment grants are ADMIN-only (the learning service
		// re-checks the role, so the rule holds even when called directly).
		learning.POST("/admin/enrolments", requireAdmin, proxyTo(u.learning))
	}

	// -- Commerce -------------------------------------------------------
	commerce := v1.Group("/commerce")
	{
		// Public pricing.
		commerce.GET("/programmes/:slug/pricing", public, proxyTo(u.commerce))
		// Authenticated checkout.
		checkout := commerce.Group("", requireAuth, authed)
		{
			checkout.POST("/checkout/validate", proxyTo(u.commerce))
			checkout.POST("/checkout/complete", proxyTo(u.commerce))
		}
		// Admin orders and discounts. The gateway lets ADMIN-or-staff
		// through (staffRequiredMiddleware); the commerce service
		// enforces the exact grant (MANAGE_PRICING) — the same
		// two-layer pattern as the catalogue and identity admin
		// groups (plan §6). Switched from requireAdmin in Phase 4:
		// the spec allows ADMIN role OR MANAGE_PRICING grant, and
		// requireAdmin would have blocked non-ADMIN staff holding
		// the grant.
		admin := commerce.Group("/admin", requireAuth, staffRequiredMiddleware(), authed)
		{
			admin.GET("/orders", proxyTo(u.commerce))
			admin.GET("/discounts", proxyTo(u.commerce))
			admin.POST("/discounts", proxyTo(u.commerce))
			admin.PUT("/discounts/:id", proxyTo(u.commerce))
			admin.DELETE("/discounts/:id", proxyTo(u.commerce))
		}
	}

	// -- Content --------------------------------------------------------
	content := v1.Group("/content")
	{
		pub := content.Group("", public)
		{
			pub.GET("/blog", proxyTo(u.content))
			pub.GET("/blog/feed", proxyTo(u.content))
			pub.GET("/blog/:slug", proxyTo(u.content))
			pub.GET("/pages/:slug", proxyTo(u.content))
			pub.GET("/boards", proxyTo(u.content))
			pub.GET("/boards/:programmeSlug", proxyTo(u.content))
			pub.POST("/waitlist", proxyTo(u.content))
		}
		admin := content.Group("", requireAuth, requireAdmin, authed)
		{
			admin.POST("/blog", proxyTo(u.content))
			admin.PUT("/blog/:slug", proxyTo(u.content))
			admin.GET("/waitlist", proxyTo(u.content))
			admin.PUT("/pages/:slug", proxyTo(u.content))
		}
		// Announcement writes are ADMIN-or-staff, not ADMIN-only:
		// programme boards are written by staff holding a
		// MANAGE_COURSES grant scoped to that programme, and the
		// general board by ADMIN or MANAGE_SETTINGS. The gateway
		// lets ADMIN-or-staff through (staffRequiredMiddleware);
		// the content service enforces the exact grant per board
		// (plan §6) — the same two-layer pattern as the catalogue
		// and commerce admin groups.
		staff := content.Group("", requireAuth, staffRequiredMiddleware(), authed)
		{
			staff.POST("/announcements", proxyTo(u.content))
			staff.PUT("/announcements/:id", proxyTo(u.content))
			staff.DELETE("/announcements/:id", proxyTo(u.content))
		}
	}

	// -- Platform -------------------------------------------------------
	platform := v1.Group("/platform")
	{
		// Public contact form submission (docs/api/platform.yaml).
		platform.POST("/contact", public, proxyTo(u.platform))
		// Public enabled Meta Pixel IDs (IDs only — never tokens) for
		// the frontend's runtime pixel loader: a pixel added in
		// admin settings is live on the next page load, no rebuild.
		platform.GET("/public/meta-pixels", public, proxyTo(u.platform))
		// Public Google AdSense publisher ID (a ca-pub ID is public)
		// for the frontend's runtime AdSense loader: the ID is saved
		// in admin settings and is live on the next page load, no
		// rebuild. An empty ID means AdSense is disabled.
		platform.GET("/public/adsense", public, proxyTo(u.platform))
		// Internal event ingestion (authenticated service-to-service).
		platform.POST("/events", requireAuth, authed, proxyTo(u.platform))
		// Admin overview, activity log and settings. The gateway lets
		// ADMIN-or-staff through (staffRequiredMiddleware); the
		// platform service enforces the exact grant — MANAGE_SETTINGS
		// for settings, DEV_BACKEND/DEV_FRONTEND (or ADMIN) for the
		// overview and activity log — the same two-layer pattern as
		// the identity/commerce admin groups (plan §6). requireAdmin
		// would have blocked non-ADMIN staff holding those grants.
		admin := platform.Group("/admin", requireAuth, staffRequiredMiddleware(), authed)
		{
			admin.GET("/overview", proxyTo(u.platform))
			admin.GET("/activity", proxyTo(u.platform))
			admin.GET("/settings", proxyTo(u.platform))
			admin.PUT("/settings", proxyTo(u.platform))
		}
	}
}
