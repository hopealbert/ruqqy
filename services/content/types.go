// Package main is the Ruqqy content service (Phase 5).
//
// It owns blog posts, waitlist signups, marketing-page copy and
// information-board announcements, per REBUILD-BACKEND-PLAN.md §4.6
// and docs/REBUILD-DATABASE-SCHEMA.md §5. The gateway forwards the
// full path (/api/v1/content/...), so routes are registered with that
// prefix and direct local access uses the same paths.
//
// This file holds the API types. JSON shapes match
// docs/api/content.yaml.
package main

import (
	"time"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// BlogPost is one row of the blog_posts table. PublishedAt is nil for
// drafts. SEO fields are nullable in JSON (null when unset).
type BlogPost struct {
	ID             string     `json:"id"`
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	Excerpt        string     `json:"excerpt"`
	Body           string     `json:"body"`
	Category       string     `json:"category"`
	Author         string     `json:"author"`
	Status         string     `json:"status"`
	PublishedAt    *time.Time `json:"published_at"`
	ReadMinutes    int        `json:"read_minutes"`
	SEOTitle       *string    `json:"seo_title"`
	SEODescription *string    `json:"seo_description"`
	CoverImage     *string    `json:"cover_image"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// BlogPostInput is the write shape for a blog post. Plain fields are
// required on create; on update an empty plain field leaves the stored
// value unchanged. Pointer fields are optional: on create a nil
// optional takes its default, on update nil leaves the stored value
// unchanged. Status is a pointer on purpose: omitting it on PUT
// leaves the status alone, while "draft"/"published" performs the
// transition (see Store.UpdatePost). POST ignores Status when it is
// "draft" or absent and rejects "published" — a post is created as a
// draft and published only via PUT.
type BlogPostInput struct {
	Slug           string  `json:"slug"`
	Title          string  `json:"title"`
	Excerpt        string  `json:"excerpt"`
	Body           string  `json:"body"`
	Category       string  `json:"category"`
	Author         *string `json:"author,omitempty"`
	Status         *string `json:"status,omitempty"`
	ReadMinutes    *int    `json:"read_minutes,omitempty"`
	SEOTitle       *string `json:"seo_title,omitempty"`
	SEODescription *string `json:"seo_description,omitempty"`
	CoverImage     *string `json:"cover_image,omitempty"`
}

// Announcement is one row of the announcements table. ProgrammeID is
// nil on the general board (programme_id NULL) and the programme's
// UUID on a programme board. PublishedAt is nil while unpublished.
type Announcement struct {
	ID          string     `json:"id"`
	ProgrammeID *string    `json:"programme_id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Published   bool       `json:"published"`
	PublishedAt *time.Time `json:"published_at"`
	Ordering    int        `json:"ordering"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// AnnouncementInput is the write shape for an announcement.
// ProgrammeSlug is empty (or absent) for the general board and the
// programme's slug for a programme board; it is only read on create —
// PUT never moves an announcement between boards. Published defaults
// to true on create. On update, empty Title/Body leave the stored
// values unchanged; a nil Published/Ordering leaves them unchanged.
type AnnouncementInput struct {
	ProgrammeSlug string `json:"programme_slug,omitempty"`
	Title         string `json:"title"`
	Body          string `json:"body"`
	Published     *bool  `json:"published,omitempty"`
	Ordering      *int   `json:"ordering,omitempty"`
}

// WaitlistSignup is one row of the waitlist_signups table. Programme
// is the programme slug OR a pathway slug (the interest form submits
// to this endpoint with programme = the pathway slug — spec decision,
// Phase 5).
type WaitlistSignup struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Programme string    `json:"programme"`
	CreatedAt time.Time `json:"created_at"`
	// EventID is NOT a table column: it is the deterministic CAPI
	// event_id for the Lead — tracking.EventID("waitlist.signed_up",
	// signup.ID) — set only on a newly created signup (the
	// response), so the browser can fire the same Lead Meta
	// deduplicates against. It is empty on list responses and on
	// duplicate signups (no new event is written for a duplicate).
	EventID string `json:"event_id,omitempty"`
}

// WaitlistRequest is the POST /waitlist body. Validation matches the
// current Next.js route (src/app/api/waitlist/route.ts) exactly:
// email is trimmed and lowercased, max 254 chars, and must match
// /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/; programme must match
// /^[a-z0-9-]{1,64}$/.
type WaitlistRequest struct {
	Email     string `json:"email"`
	Programme string `json:"programme"`
	// Tracking is the browser's tracking context (_fbp/_fbc
	// cookies, fbclid, IP, UA) forwarded by the BFF, so the server
	// Lead carries it.
	Tracking tracking.Context `json:"tracking,omitempty"`
}

// SitePageBlock is one structured copy block of a marketing page:
// a heading with its body. Heading may be empty (intro/sign-off
// blocks).
type SitePageBlock struct {
	Heading string `json:"heading"`
	Body    string `json:"body"`
}

// SitePage is one row of the site_pages table. Slug is one of faq,
// why-ruqqy, about, contact. Blocks is never nil in JSON.
type SitePage struct {
	ID        string          `json:"id"`
	Slug      string          `json:"slug"`
	Title     string          `json:"title"`
	Blocks    []SitePageBlock `json:"blocks"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// SitePageInput is the write shape for a marketing page. Both fields
// are optional on PUT; nil leaves the stored value unchanged.
type SitePageInput struct {
	Title  *string          `json:"title,omitempty"`
	Blocks *[]SitePageBlock `json:"blocks,omitempty"`
}

// OutboxEvent is one row of the outbox table, for verification and
// debugging. The platform service's relay (Worker C) reads these
// rows; the content service only writes them.
type OutboxEvent struct {
	ID          string     `json:"id"`
	EventID     string     `json:"event_id"`
	Aggregate   string     `json:"aggregate"`
	AggregateID string     `json:"aggregate_id"`
	Type        string     `json:"type"`
	Payload     any        `json:"payload"`
	CreatedAt   time.Time  `json:"created_at"`
	PublishedAt *time.Time `json:"published_at"`
}
