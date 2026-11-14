// Store is the content service's data layer.
//
// Visibility rules (enforced here, not only in handlers):
//   - "Public" getters (ListPublishedPosts, GetPublishedPostBySlug,
//     ListBoard) return published rows only. A row that exists but is
//     unpublished reads as ErrNotFound to a public caller.
//   - "Admin" getters (GetPostBySlug, GetAnnouncementByID,
//     GetSitePage) return the row regardless of published, for staff
//     tooling and grant checks.
//
// Blog status transitions (Store.UpdatePost, in one transaction):
//   - draft -> published: sets published_at = now() and writes a
//     blog.published outbox row (aggregate "blog_post").
//   - published -> published: no-op for the transition itself —
//     published_at is unchanged and no event is written (other field
//     edits in the same request still apply).
//   - published -> draft: unpublish; published_at is cleared to NULL,
//     no event.
//   - draft -> draft: no-op.
//   - Any other status value is rejected by the handler before the
//     store is called (400 VALIDATION_FAILED).
//
// Events: every method that emits a domain event writes its outbox
// row in the SAME transaction as the state change (plan §5, identity
// store.go pattern):
//   - UpdatePost on draft -> published: blog.published.
//   - CreateWaitlistSignup when a new row is created:
//     waitlist.signed_up.
//
// The platform service relays outbox rows (Worker C); until then,
// consumers cannot subscribe to content events.
//
// Pagination: cursor is opaque ("" = first page); limit is clamped to
// 1..100 by the implementation (default 20). List methods return the
// next cursor, or "" when there is no further page. The cursor codec
// lives in pagination.go: base64url("<RFC3339Nano>|<id>") over the
// (published_at|created_at DESC, id DESC) ordering. A malformed
// cursor is treated as the first page (same convention as the
// identity and catalogue services).
package main

import (
	"context"
	"errors"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// Sentinel errors. Handlers map these to the API error envelope; the
// store never writes HTTP responses.
var (
	ErrNotFound = errors.New("content: not found")
	ErrConflict = errors.New("content: conflict")
)

// Delete semantics (per the catalogue convention, schema doc §0:
// catalogue rows are unpublished, never deleted):
// DeleteAnnouncement does NOT hard-delete. It sets published=false
// (and published_at=NULL) and returns the row, HTTP 200. History
// stays intact; the row disappears from board reads because those
// filter published=true. There is no hard-delete method on this
// interface.
type Store interface {
	// Blog posts.
	// ListPublishedPosts lists published posts, newest first
	// (published_at DESC, id DESC).
	ListPublishedPosts(ctx context.Context, cursor string, limit int) ([]*BlogPost, string, error)
	// GetPublishedPostBySlug returns a published post by slug.
	GetPublishedPostBySlug(ctx context.Context, slug string) (*BlogPost, error)
	// GetPostBySlug returns a post by slug regardless of status (for
	// staff tooling: PUT loads the row before applying the transition).
	GetPostBySlug(ctx context.Context, slug string) (*BlogPost, error)
	// CreatePost inserts a post as a draft. Author nil defaults to
	// "Ruqqy"; ReadMinutes nil defaults to 5. Status in the
	// input is ignored (always draft) — the handler rejects
	// status="published" on create.
	CreatePost(ctx context.Context, in BlogPostInput) (*BlogPost, error)
	// UpdatePost applies non-nil input fields and the status
	// transition described above. Slug is never changed (the slug in
	// the URL identifies the row). A status transition to published
	// writes the blog.published outbox row in the same transaction.
	UpdatePost(ctx context.Context, slug string, in BlogPostInput) (*BlogPost, error)

	// Announcements (information boards).
	// ListBoard lists published announcements for one board, newest
	// first (published_at DESC, id DESC). programmeID nil = the
	// general board; non-nil = that programme's board.
	ListBoard(ctx context.Context, programmeID *string, cursor string, limit int) ([]*Announcement, string, error)
	// GetAnnouncementByID loads an announcement regardless of
	// published (for grant checks and PUT/DELETE).
	GetAnnouncementByID(ctx context.Context, id string) (*Announcement, error)
	// CreateAnnouncement inserts an announcement. Published nil
	// defaults to true; when published, published_at is set to now().
	// programmeID nil = general board.
	CreateAnnouncement(ctx context.Context, programmeID *string, in AnnouncementInput) (*Announcement, error)
	// UpdateAnnouncement applies non-nil input fields. A transition
	// to published sets published_at = now() when it is null; a
	// transition to unpublished clears published_at to NULL. The
	// programme board is never changed.
	UpdateAnnouncement(ctx context.Context, id string, in AnnouncementInput) (*Announcement, error)
	// DeleteAnnouncement UNPUBLISHES the announcement
	// (published=false, published_at=NULL) and returns it. It never
	// hard-deletes.
	DeleteAnnouncement(ctx context.Context, id string) (*Announcement, error)

	// Waitlist.
	// CreateWaitlistSignup inserts a signup and returns
	// (signup, true, nil). When the (email, programme) pair already
	// exists it returns (existing, false, nil) — a duplicate is never
	// an error. The waitlist.signed_up outbox row is written only
	// when a new row is created, in the same transaction. Tracking is
	// the browser's tracking context for the outbox event, so the
	// server Lead matches the browser's; an empty context is fine.
	CreateWaitlistSignup(ctx context.Context, email, programme string, trackCtx tracking.Context) (*WaitlistSignup, bool, error)
	// ListWaitlistSignups lists signups, newest first
	// (created_at DESC, id DESC).
	ListWaitlistSignups(ctx context.Context, cursor string, limit int) ([]*WaitlistSignup, string, error)

	// Marketing pages.
	// GetSitePage returns a marketing page by slug (any of faq,
	// why-ruqqy, about, contact).
	GetSitePage(ctx context.Context, slug string) (*SitePage, error)
	// UpsertSitePage creates the page when missing, else applies
	// non-nil input fields. Used by PUT /pages/:slug and by the
	// import seed.
	UpsertSitePage(ctx context.Context, slug string, in SitePageInput) (*SitePage, error)

	// ListOutbox returns the most recent outbox rows (newest first),
	// for verification and debugging. The relay is Worker C's job.
	ListOutbox(ctx context.Context, limit int) ([]*OutboxEvent, error)

	// Ping checks database reachability (used by /ready).
	Ping(ctx context.Context) error
}
