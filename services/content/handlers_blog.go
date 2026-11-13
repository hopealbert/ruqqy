// Blog handlers for the content service (Phase 5).
//
//   - Public reads (GET /blog, GET /blog/:slug, GET /blog/feed) serve
//     published posts only; drafts read as 404.
//   - POST /blog (ADMIN) creates a draft. A status of "published" in
//     the create body is rejected — publish happens only via PUT.
//   - PUT /blog/:slug (ADMIN) edits fields and performs the status
//     transition: draft -> published sets published_at and emits
//     blog.published (store, same transaction); publish of an
//     already-published post is a no-op for the transition (200, no
//     second event, published_at unchanged); published -> draft
//     unpublishes. Any other status value is 400.
package main

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// ListBlogPosts handles GET /api/v1/content/blog.
func (s *Server) ListBlogPosts(w http.ResponseWriter, r *http.Request) {
	cursor, limit := parsePagination(r)
	posts, nextCursor, err := s.Store.ListPublishedPosts(r.Context(), cursor, limit)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if posts == nil {
		posts = []*BlogPost{}
	}
	writePaged(w, posts, nextCursor)
}

// GetBlogPost handles GET /api/v1/content/blog/:slug.
func (s *Server) GetBlogPost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	post, err := s.Store.GetPublishedPostBySlug(r.Context(), slug)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, post)
}

// CreateBlogPost handles POST /api/v1/content/blog (ADMIN).
func (s *Server) CreateBlogPost(w http.ResponseWriter, r *http.Request) {
	var in BlogPostInput
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if errs := validateBlogPostInput(&in, true); len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}
	post, err := s.Store.CreatePost(r.Context(), in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusCreated, post)
}

// UpdateBlogPost handles PUT /api/v1/content/blog/:slug (ADMIN).
func (s *Server) UpdateBlogPost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var in BlogPostInput
	if !decodeJSONBody(w, r, &in) {
		return
	}
	if in.Slug != "" && in.Slug != slug {
		writeValidationError(w, []fieldError{{Field: "slug", Message: "slug in body must match the slug in the URL"}})
		return
	}
	if errs := validateBlogPostInput(&in, false); len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}
	post, err := s.Store.UpdatePost(r.Context(), slug, in)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	apierr.WriteData(w, http.StatusOK, post)
}

// validateBlogPostInput validates a blog write. On create every plain
// field is required; on update only the fields present (non-empty)
// are checked. A status of "published" on create is invalid; on
// update only "draft" and "published" are accepted.
func validateBlogPostInput(in *BlogPostInput, create bool) []fieldError {
	var errs []fieldError
	if create {
		if in.Slug == "" {
			errs = append(errs, fieldError{Field: "slug", Message: "slug is required"})
		} else if !validSlug(in.Slug) {
			errs = append(errs, fieldError{Field: "slug", Message: "slug must match ^[a-z0-9-]{1,64}$"})
		}
		if in.Title == "" {
			errs = append(errs, fieldError{Field: "title", Message: "title is required"})
		}
		if in.Excerpt == "" {
			errs = append(errs, fieldError{Field: "excerpt", Message: "excerpt is required"})
		}
		if in.Body == "" {
			errs = append(errs, fieldError{Field: "body", Message: "body is required"})
		}
		if in.Category == "" {
			errs = append(errs, fieldError{Field: "category", Message: "category is required"})
		}
	}
	if in.Category != "" && !validCategory(in.Category) {
		errs = append(errs, fieldError{Field: "category", Message: "category must be Engineering, Creator, Marketing or Business"})
	}
	if in.ReadMinutes != nil && *in.ReadMinutes < 1 {
		errs = append(errs, fieldError{Field: "read_minutes", Message: "read_minutes must be at least 1"})
	}
	if in.Status != nil {
		switch *in.Status {
		case "draft":
		case "published":
			if create {
				errs = append(errs, fieldError{Field: "status", Message: "a post is created as a draft; publish it with PUT"})
			}
		default:
			errs = append(errs, fieldError{Field: "status", Message: "status must be draft or published"})
		}
	}
	return errs
}

// --- RSS feed (GET /blog/feed) ---

// rssFeed is the RSS 2.0 document (spec decision, Phase 5: RSS 2.0,
// confirmed — the spec TODO is resolved to RSS 2.0).
type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	Category    string `xml:"category"`
	PubDate     string `xml:"pubDate"`
}

// GetBlogFeed handles GET /api/v1/content/blog/feed. RSS 2.0 of the
// published posts, newest first (up to 50). Item links point at the
// public site (PUBLIC_BASE_URL).
func (s *Server) GetBlogFeed(w http.ResponseWriter, r *http.Request) {
	posts, _, err := s.Store.ListPublishedPosts(r.Context(), "", 50)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	base := strings.TrimSuffix(s.PublicBaseURL, "/")
	feed := rssFeed{
		Version: "2.0",
		Channel: rssChannel{
			Title:       "Ruqqi Academy Blog",
			Link:        base + "/blog",
			Description: "Articles from Ruqqi Academy.",
			Items:       []rssItem{},
		},
	}
	for _, p := range posts {
		pubDate := ""
		if p.PublishedAt != nil {
			pubDate = p.PublishedAt.Format(time.RFC1123Z)
		}
		feed.Channel.Items = append(feed.Channel.Items, rssItem{
			Title:       p.Title,
			Link:        fmt.Sprintf("%s/blog/%s", base, p.Slug),
			GUID:        fmt.Sprintf("%s/blog/%s", base, p.Slug),
			Description: p.Excerpt,
			Category:    p.Category,
			PubDate:     pubDate,
		})
	}
	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		s.Log.Error("rss marshal error", "error", err)
		apierr.WriteError(w, apierr.CodeInternal, "internal error", http.StatusInternalServerError, nil)
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(out)
}
