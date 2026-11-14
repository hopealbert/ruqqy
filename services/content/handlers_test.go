// Handler tests for the content service (Phase 5).
//
// Handler tests use the Store interface (fake store below) and run
// without a database. The fake store replicates the store's rules —
// blog status transitions, waitlist dedup, board visibility — so the
// handler-level tests exercise the same transitions the pgStore
// integration tests verify against Postgres.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/auth"
	"github.com/hopealbert/ruqqy/shared/tracking"
)

const testSecret = "test-secret"

// --- Fake store ---

type fakeStore struct {
	posts         map[string]*BlogPost
	announcements map[string]*Announcement
	waitlist      map[string]*WaitlistSignup
	pages         map[string]*SitePage
	outbox        []*OutboxEvent
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		posts:         map[string]*BlogPost{},
		announcements: map[string]*Announcement{},
		waitlist:      map[string]*WaitlistSignup{},
		pages:         map[string]*SitePage{},
		outbox:        []*OutboxEvent{},
	}
}

func (f *fakeStore) pushOutbox(aggregate, aggregateID, typ string, payload map[string]any) {
	f.outbox = append(f.outbox, &OutboxEvent{
		ID: uuid.NewString(), EventID: uuid.NewString(),
		Aggregate: aggregate, AggregateID: aggregateID, Type: typ,
		Payload: payload, CreatedAt: time.Now().UTC(),
	})
}

func (f *fakeStore) ListPublishedPosts(ctx context.Context, cursor string, limit int) ([]*BlogPost, string, error) {
	limit = clampLimit(limit)
	posts := []*BlogPost{}
	for _, p := range f.posts {
		if p.Status == "published" {
			posts = append(posts, p)
		}
	}
	sort.Slice(posts, func(i, j int) bool {
		ti, tj := derefTime(posts[i].PublishedAt), derefTime(posts[j].PublishedAt)
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		return posts[i].ID > posts[j].ID
	})
	if cursor != "" {
		if ts, id, err := DecodeCursor(cursor); err == nil {
			kept := posts[:0]
			for _, p := range posts {
				pt, pid := derefTime(p.PublishedAt), p.ID
				if pt.Before(ts) || (pt.Equal(ts) && pid < id) {
					kept = append(kept, p)
				}
			}
			posts = kept
		}
	}
	if len(posts) <= limit {
		return posts, "", nil
	}
	next := posts[limit]
	posts = posts[:limit]
	return posts, EncodeCursor(derefTime(next.PublishedAt), next.ID), nil
}

func (f *fakeStore) GetPublishedPostBySlug(ctx context.Context, slug string) (*BlogPost, error) {
	p, ok := f.posts[slug]
	if !ok || p.Status != "published" {
		return nil, ErrNotFound
	}
	return p, nil
}

func (f *fakeStore) GetPostBySlug(ctx context.Context, slug string) (*BlogPost, error) {
	p, ok := f.posts[slug]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (f *fakeStore) CreatePost(ctx context.Context, in BlogPostInput) (*BlogPost, error) {
	if _, ok := f.posts[in.Slug]; ok {
		return nil, ErrConflict
	}
	author := "Ruqqy"
	if in.Author != nil && *in.Author != "" {
		author = *in.Author
	}
	readMinutes := 5
	if in.ReadMinutes != nil {
		readMinutes = *in.ReadMinutes
	}
	now := time.Now().UTC()
	p := &BlogPost{
		ID: uuid.NewString(), Slug: in.Slug, Title: in.Title, Excerpt: in.Excerpt,
		Body: in.Body, Category: in.Category, Author: author, Status: "draft",
		ReadMinutes: readMinutes, SEOTitle: in.SEOTitle, SEODescription: in.SEODescription,
		CoverImage: in.CoverImage, CreatedAt: now, UpdatedAt: now,
	}
	f.posts[in.Slug] = p
	return p, nil
}

func (f *fakeStore) UpdatePost(ctx context.Context, slug string, in BlogPostInput) (*BlogPost, error) {
	p, ok := f.posts[slug]
	if !ok {
		return nil, ErrNotFound
	}
	next := *p
	if in.Title != "" {
		next.Title = in.Title
	}
	if in.Excerpt != "" {
		next.Excerpt = in.Excerpt
	}
	if in.Body != "" {
		next.Body = in.Body
	}
	if in.Category != "" {
		next.Category = in.Category
	}
	if in.Author != nil {
		next.Author = *in.Author
	}
	if in.ReadMinutes != nil {
		next.ReadMinutes = *in.ReadMinutes
	}
	if in.SEOTitle != nil {
		next.SEOTitle = in.SEOTitle
	}
	if in.SEODescription != nil {
		next.SEODescription = in.SEODescription
	}
	if in.CoverImage != nil {
		next.CoverImage = in.CoverImage
	}
	if in.Status != nil {
		switch *in.Status {
		case "published":
			if next.Status == "draft" {
				next.Status = "published"
				now := time.Now().UTC()
				next.PublishedAt = &now
				f.pushOutbox("blog_post", next.ID, "blog.published", map[string]any{
					"blog_post_id": next.ID, "slug": next.Slug, "title": next.Title,
				})
			}
		case "draft":
			if next.Status == "published" {
				next.Status = "draft"
				next.PublishedAt = nil
			}
		}
	}
	next.UpdatedAt = time.Now().UTC()
	f.posts[slug] = &next
	return &next, nil
}

func (f *fakeStore) ListBoard(ctx context.Context, programmeID *string, cursor string, limit int) ([]*Announcement, string, error) {
	limit = clampLimit(limit)
	items := []*Announcement{}
	for _, a := range f.announcements {
		if !a.Published {
			continue
		}
		if programmeID == nil {
			if a.ProgrammeID != nil {
				continue
			}
		} else if a.ProgrammeID == nil || *a.ProgrammeID != *programmeID {
			continue
		}
		items = append(items, a)
	}
	sort.Slice(items, func(i, j int) bool {
		ti, tj := derefTime(items[i].PublishedAt), derefTime(items[j].PublishedAt)
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		return items[i].ID > items[j].ID
	})
	if cursor != "" {
		if ts, id, err := DecodeCursor(cursor); err == nil {
			kept := items[:0]
			for _, a := range items {
				at, aid := derefTime(a.PublishedAt), a.ID
				if at.Before(ts) || (at.Equal(ts) && aid < id) {
					kept = append(kept, a)
				}
			}
			items = kept
		}
	}
	if len(items) <= limit {
		return items, "", nil
	}
	next := items[limit]
	items = items[:limit]
	return items, EncodeCursor(derefTime(next.PublishedAt), next.ID), nil
}

func (f *fakeStore) GetAnnouncementByID(ctx context.Context, id string) (*Announcement, error) {
	a, ok := f.announcements[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (f *fakeStore) CreateAnnouncement(ctx context.Context, programmeID *string, in AnnouncementInput) (*Announcement, error) {
	published := true
	if in.Published != nil {
		published = *in.Published
	}
	ordering := 0
	if in.Ordering != nil {
		ordering = *in.Ordering
	}
	now := time.Now().UTC()
	a := &Announcement{
		ID: uuid.NewString(), ProgrammeID: programmeID, Title: in.Title, Body: in.Body,
		Published: published, Ordering: ordering, CreatedAt: now, UpdatedAt: now,
	}
	if published {
		a.PublishedAt = &now
	}
	f.announcements[a.ID] = a
	return a, nil
}

func (f *fakeStore) UpdateAnnouncement(ctx context.Context, id string, in AnnouncementInput) (*Announcement, error) {
	a, ok := f.announcements[id]
	if !ok {
		return nil, ErrNotFound
	}
	next := *a
	if in.Title != "" {
		next.Title = in.Title
	}
	if in.Body != "" {
		next.Body = in.Body
	}
	if in.Ordering != nil {
		next.Ordering = *in.Ordering
	}
	if in.Published != nil {
		if *in.Published && !next.Published {
			now := time.Now().UTC()
			next.PublishedAt = &now
		}
		if !*in.Published && next.Published {
			next.PublishedAt = nil
		}
		next.Published = *in.Published
	}
	next.UpdatedAt = time.Now().UTC()
	f.announcements[id] = &next
	return &next, nil
}

func (f *fakeStore) DeleteAnnouncement(ctx context.Context, id string) (*Announcement, error) {
	a, ok := f.announcements[id]
	if !ok {
		return nil, ErrNotFound
	}
	next := *a
	next.Published = false
	next.PublishedAt = nil
	next.UpdatedAt = time.Now().UTC()
	f.announcements[id] = &next
	return &next, nil
}

func (f *fakeStore) CreateWaitlistSignup(ctx context.Context, email, programme string, trackCtx tracking.Context) (*WaitlistSignup, bool, error) {
	key := email + "\x00" + programme
	if existing, ok := f.waitlist[key]; ok {
		// A duplicate is the stored row, not a new event — so it
		// carries no event_id (the real store returns a fresh row
		// from the DB, whose EventID is unset).
		dup := *existing
		dup.EventID = ""
		return &dup, false, nil
	}
	s := &WaitlistSignup{ID: uuid.NewString(), Email: email, Programme: programme, CreatedAt: time.Now().UTC()}
	s.EventID = tracking.EventID("waitlist.signed_up", s.ID)
	f.waitlist[key] = s
	payload := map[string]any{
		"waitlist_signup_id": s.ID, "email": s.Email, "programme": s.Programme,
	}
	if !trackCtx.IsZero() {
		payload["tracking"] = trackCtx
	}
	f.pushOutbox("waitlist_signup", s.ID, "waitlist.signed_up", payload)
	return s, true, nil
}

func (f *fakeStore) ListWaitlistSignups(ctx context.Context, cursor string, limit int) ([]*WaitlistSignup, string, error) {
	limit = clampLimit(limit)
	items := []*WaitlistSignup{}
	for _, s := range f.waitlist {
		items = append(items, s)
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.After(items[j].CreatedAt)
		}
		return items[i].ID > items[j].ID
	})
	if cursor != "" {
		if ts, id, err := DecodeCursor(cursor); err == nil {
			kept := items[:0]
			for _, s := range items {
				if s.CreatedAt.Before(ts) || (s.CreatedAt.Equal(ts) && s.ID < id) {
					kept = append(kept, s)
				}
			}
			items = kept
		}
	}
	if len(items) <= limit {
		return items, "", nil
	}
	next := items[limit]
	items = items[:limit]
	return items, EncodeCursor(next.CreatedAt, next.ID), nil
}

func (f *fakeStore) GetSitePage(ctx context.Context, slug string) (*SitePage, error) {
	p, ok := f.pages[slug]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (f *fakeStore) UpsertSitePage(ctx context.Context, slug string, in SitePageInput) (*SitePage, error) {
	now := time.Now().UTC()
	p, ok := f.pages[slug]
	if !ok {
		title := ""
		if in.Title != nil {
			title = *in.Title
		}
		blocks := []SitePageBlock{}
		if in.Blocks != nil {
			blocks = *in.Blocks
		}
		p = &SitePage{ID: uuid.NewString(), Slug: slug, Title: title, Blocks: blocks, CreatedAt: now, UpdatedAt: now}
		f.pages[slug] = p
		return p, nil
	}
	next := *p
	if in.Title != nil {
		next.Title = *in.Title
	}
	if in.Blocks != nil {
		next.Blocks = *in.Blocks
	}
	next.UpdatedAt = now
	f.pages[slug] = &next
	return &next, nil
}

func (f *fakeStore) ListOutbox(ctx context.Context, limit int) ([]*OutboxEvent, error) {
	if limit <= 0 {
		limit = 20
	}
	out := []*OutboxEvent{}
	for i := len(f.outbox) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, f.outbox[i])
	}
	return out, nil
}

func (f *fakeStore) Ping(ctx context.Context) error { return nil }

// --- Fake catalogue ---

type fakeCatalogue struct {
	programmes map[string]*ProgrammeRef
}

func (f *fakeCatalogue) GetProgramme(ctx context.Context, slug string) (*ProgrammeRef, error) {
	p, ok := f.programmes[slug]
	if !ok {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	return p, nil
}

// --- Test harness ---

type testServer struct {
	store *fakeStore
	cat   *fakeCatalogue
	srv   *Server
}

func newTestServer() *testServer {
	store := newFakeStore()
	cat := &fakeCatalogue{programmes: map[string]*ProgrammeRef{}}
	srv := &Server{
		Store:         store,
		Catalogue:     cat,
		Log:           slog.Default(),
		JWTSecret:     testSecret,
		PublicBaseURL: "http://localhost:8080",
	}
	return &testServer{store: store, cat: cat, srv: srv}
}

func (ts *testServer) addProgramme(slug string) *ProgrammeRef {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	if slug == "other-programme" {
		id = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	}
	p := &ProgrammeRef{ID: id, Slug: slug, Published: true}
	ts.cat.programmes[slug] = p
	return p
}

func signToken(t *testing.T, claims auth.Claims) string {
	t.Helper()
	claims.Exp = time.Now().Add(time.Hour).Unix()
	token, err := auth.SignHS256(claims, testSecret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func doReq(t *testing.T, ts *testServer, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	ts.srv.Handler().ServeHTTP(rec, req)
	return rec
}

func decodeData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var env struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode data envelope %q: %v", rec.Body.String(), err)
	}
	return env.Data
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error envelope %q: %v", rec.Body.String(), err)
	}
	return env.Error.Code
}

func adminToken(t *testing.T) string {
	return signToken(t, auth.Claims{Sub: "admin-1", Role: "ADMIN"})
}

func userToken(t *testing.T, enrolled ...string) string {
	return signToken(t, auth.Claims{Sub: "user-1", Role: "USER", Enrolled: enrolled})
}

func staffToken(t *testing.T, grants ...auth.Grant) string {
	return signToken(t, auth.Claims{Sub: "staff-1", Role: "USER", Staff: true, Grants: grants})
}

// --- Blog workflow ---

func TestBlogWorkflow(t *testing.T) {
	ts := newTestServer()
	admin := adminToken(t)

	// Create as draft.
	rec := doReq(t, ts, "POST", "/api/v1/content/blog", map[string]any{
		"slug": "draft-post", "title": "Draft", "excerpt": "Ex", "body": "Body", "category": "Engineering",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create draft: status %d, body %s", rec.Code, rec.Body.String())
	}
	post := decodeData[BlogPost](t, rec)
	if post.Status != "draft" || post.PublishedAt != nil {
		t.Fatalf("created post status = %q published_at = %v, want draft/nil", post.Status, post.PublishedAt)
	}

	// Draft is hidden from public reads.
	rec = doReq(t, ts, "GET", "/api/v1/content/blog/draft-post", nil, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("public GET draft: status %d, want 404", rec.Code)
	}
	rec = doReq(t, ts, "GET", "/api/v1/content/blog", nil, "")
	list := decodeData[[]BlogPost](t, rec)
	if len(list) != 0 {
		t.Fatalf("public list with only a draft = %d posts, want 0", len(list))
	}

	// Publish.
	rec = doReq(t, ts, "PUT", "/api/v1/content/blog/draft-post", map[string]any{"status": "published"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publish: status %d, body %s", rec.Code, rec.Body.String())
	}
	post = decodeData[BlogPost](t, rec)
	if post.Status != "published" || post.PublishedAt == nil {
		t.Fatalf("published post status = %q published_at = %v, want published/non-nil", post.Status, post.PublishedAt)
	}
	firstPublishedAt := *post.PublishedAt
	if len(ts.store.outbox) != 1 || ts.store.outbox[0].Type != "blog.published" {
		t.Fatalf("outbox after publish = %d rows, want 1 blog.published", len(ts.store.outbox))
	}

	// Public reads now serve it.
	rec = doReq(t, ts, "GET", "/api/v1/content/blog/draft-post", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public GET published: status %d, want 200", rec.Code)
	}
	rec = doReq(t, ts, "GET", "/api/v1/content/blog", nil, "")
	list = decodeData[[]BlogPost](t, rec)
	if len(list) != 1 {
		t.Fatalf("public list after publish = %d posts, want 1", len(list))
	}

	// Publish of an already-published post is a no-op 200: same
	// published_at, no second event.
	rec = doReq(t, ts, "PUT", "/api/v1/content/blog/draft-post", map[string]any{"status": "published", "title": "Draft (renamed)"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("re-publish: status %d, want 200", rec.Code)
	}
	post = decodeData[BlogPost](t, rec)
	if !post.PublishedAt.Equal(firstPublishedAt) {
		t.Fatalf("re-publish changed published_at: %v -> %v", firstPublishedAt, *post.PublishedAt)
	}
	if post.Title != "Draft (renamed)" {
		t.Fatalf("re-publish did not apply the title edit: %q", post.Title)
	}
	if len(ts.store.outbox) != 1 {
		t.Fatalf("outbox after re-publish = %d rows, want still 1", len(ts.store.outbox))
	}

	// Unpublish: published -> draft clears published_at.
	rec = doReq(t, ts, "PUT", "/api/v1/content/blog/draft-post", map[string]any{"status": "draft"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("unpublish: status %d, want 200", rec.Code)
	}
	post = decodeData[BlogPost](t, rec)
	if post.Status != "draft" || post.PublishedAt != nil {
		t.Fatalf("unpublished post status = %q published_at = %v, want draft/nil", post.Status, post.PublishedAt)
	}
	rec = doReq(t, ts, "GET", "/api/v1/content/blog/draft-post", nil, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("public GET after unpublish: status %d, want 404", rec.Code)
	}

	// Invalid transition: an unknown status value is rejected.
	rec = doReq(t, ts, "PUT", "/api/v1/content/blog/draft-post", map[string]any{"status": "archived"}, admin)
	if rec.Code != http.StatusBadRequest || decodeError(t, rec) != "VALIDATION_FAILED" {
		t.Fatalf("invalid status: status %d, want 400 VALIDATION_FAILED", rec.Code)
	}

	// Publish of a missing post is 404.
	rec = doReq(t, ts, "PUT", "/api/v1/content/blog/no-such-post", map[string]any{"status": "published"}, admin)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("publish missing post: status %d, want 404", rec.Code)
	}
}

func TestBlogCreateValidation(t *testing.T) {
	ts := newTestServer()
	admin := adminToken(t)

	// A post is created as a draft; status "published" on create is rejected.
	rec := doReq(t, ts, "POST", "/api/v1/content/blog", map[string]any{
		"slug": "x", "title": "X", "excerpt": "E", "body": "B", "category": "Engineering", "status": "published",
	}, admin)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("create with status published: status %d, want 400", rec.Code)
	}
	// Missing title, bad category, bad slug.
	for _, body := range []map[string]any{
		{"slug": "x", "excerpt": "E", "body": "B", "category": "Engineering"},
		{"slug": "x", "title": "X", "excerpt": "E", "body": "B", "category": "Cooking"},
		{"slug": "Bad Slug!", "title": "X", "excerpt": "E", "body": "B", "category": "Engineering"},
	} {
		rec = doReq(t, ts, "POST", "/api/v1/content/blog", body, admin)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("create %v: status %d, want 400", body, rec.Code)
		}
	}
	// Duplicate slug is 409.
	rec = doReq(t, ts, "POST", "/api/v1/content/blog", map[string]any{
		"slug": "dup", "title": "X", "excerpt": "E", "body": "B", "category": "Engineering",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create dup (first): status %d, want 201", rec.Code)
	}
	rec = doReq(t, ts, "POST", "/api/v1/content/blog", map[string]any{
		"slug": "dup", "title": "X", "excerpt": "E", "body": "B", "category": "Engineering",
	}, admin)
	if rec.Code != http.StatusConflict {
		t.Fatalf("create dup (second): status %d, want 409", rec.Code)
	}
	// Non-admin cannot write.
	rec = doReq(t, ts, "POST", "/api/v1/content/blog", map[string]any{
		"slug": "y", "title": "Y", "excerpt": "E", "body": "B", "category": "Engineering",
	}, userToken(t))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("create as USER: status %d, want 403", rec.Code)
	}
	rec = doReq(t, ts, "POST", "/api/v1/content/blog", map[string]any{
		"slug": "y", "title": "Y", "excerpt": "E", "body": "B", "category": "Engineering",
	}, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("create anonymous: status %d, want 401", rec.Code)
	}
}

func TestBlogFeed(t *testing.T) {
	ts := newTestServer()
	admin := adminToken(t)
	for _, slug := range []string{"post-a", "post-b"} {
		rec := doReq(t, ts, "POST", "/api/v1/content/blog", map[string]any{
			"slug": slug, "title": "Title " + slug, "excerpt": "Ex " + slug, "body": "B", "category": "Engineering",
		}, admin)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: status %d", slug, rec.Code)
		}
		rec = doReq(t, ts, "PUT", "/api/v1/content/blog/"+slug, map[string]any{"status": "published"}, admin)
		if rec.Code != http.StatusOK {
			t.Fatalf("publish %s: status %d", slug, rec.Code)
		}
	}
	rec := doReq(t, ts, "GET", "/api/v1/content/blog/feed", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("feed: status %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/rss+xml") {
		t.Fatalf("feed content-type = %q, want application/rss+xml", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<rss version=\"2.0\">") || !strings.Contains(body, "Title post-a") || !strings.Contains(body, "Title post-b") {
		t.Fatalf("feed body missing RSS 2.0 envelope or items: %s", body)
	}
	if !strings.Contains(body, "http://localhost:8080/blog/post-a") {
		t.Fatalf("feed item link missing public base URL: %s", body)
	}
}

// --- Boards ---

func seedBoards(t *testing.T, ts *testServer) (generalID, programmeID string, prog *ProgrammeRef) {
	t.Helper()
	prog = ts.addProgramme("go-backend-development")
	general, err := ts.store.CreateAnnouncement(context.Background(), nil, AnnouncementInput{Title: "General news", Body: "Hello academy"})
	if err != nil {
		t.Fatalf("seed general announcement: %v", err)
	}
	pid := prog.ID.String()
	programme, err := ts.store.CreateAnnouncement(context.Background(), &pid, AnnouncementInput{Title: "Cohort news", Body: "Hello cohort"})
	if err != nil {
		t.Fatalf("seed programme announcement: %v", err)
	}
	return general.ID, programme.ID, prog
}

func TestBoardVisibility(t *testing.T) {
	ts := newTestServer()
	_, _, prog := seedBoards(t, ts)

	// General board is public and holds only the general announcement.
	rec := doReq(t, ts, "GET", "/api/v1/content/boards", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("general board: status %d, want 200", rec.Code)
	}
	items := decodeData[[]Announcement](t, rec)
	if len(items) != 1 || items[0].Title != "General news" {
		t.Fatalf("general board = %v, want 1 general announcement", items)
	}

	// Programme board: anonymous and non-enrolled are 403.
	for _, token := range []string{"", userToken(t), userToken(t, "other-programme")} {
		rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil, token)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("programme board token %q: status %d, want 403", token, rec.Code)
		}
	}
	// Enrolled learner: 200.
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil, userToken(t, "go-backend-development"))
	if rec.Code != http.StatusOK {
		t.Fatalf("programme board enrolled: status %d, want 200", rec.Code)
	}
	items = decodeData[[]Announcement](t, rec)
	if len(items) != 1 || items[0].Title != "Cohort news" {
		t.Fatalf("programme board enrolled = %v, want 1 programme announcement", items)
	}
	// Staff with a MANAGE_COURSES grant scoped to the programme: 200.
	progID := prog.ID.String()
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil,
		staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: &progID}))
	if rec.Code != http.StatusOK {
		t.Fatalf("programme board scoped staff: status %d, want 200", rec.Code)
	}
	// Staff with an all-programmes grant: 200. Staff scoped to another
	// programme: 403. Staff with the wrong permission: 403.
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil,
		staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: nil}))
	if rec.Code != http.StatusOK {
		t.Fatalf("programme board all-programmes staff: status %d, want 200", rec.Code)
	}
	otherID := "22222222-2222-2222-2222-222222222222"
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil,
		staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: &otherID}))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("programme board other-programme staff: status %d, want 403", rec.Code)
	}
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil,
		staffToken(t, auth.Grant{Permission: "MANAGE_SETTINGS", ProgrammeID: nil}))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("programme board MANAGE_SETTINGS staff: status %d, want 403", rec.Code)
	}
	// ADMIN: 200.
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil, adminToken(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("programme board admin: status %d, want 200", rec.Code)
	}
	// Unknown programme slug: 404.
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/no-such-programme", nil, adminToken(t))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("programme board unknown slug: status %d, want 404", rec.Code)
	}
}

func TestAnnouncementWrites(t *testing.T) {
	ts := newTestServer()
	_, programmeID, prog := seedBoards(t, ts)
	progID := prog.ID.String()
	admin := adminToken(t)

	// ADMIN writes to the general board.
	rec := doReq(t, ts, "POST", "/api/v1/content/announcements", map[string]any{
		"title": "Admin general", "body": "B",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create general as ADMIN: status %d, body %s", rec.Code, rec.Body.String())
	}
	// Staff with MANAGE_SETTINGS writes to the general board; staff
	// with only MANAGE_COURSES does not.
	rec = doReq(t, ts, "POST", "/api/v1/content/announcements", map[string]any{
		"title": "Settings general", "body": "B",
	}, staffToken(t, auth.Grant{Permission: "MANAGE_SETTINGS", ProgrammeID: nil}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create general as MANAGE_SETTINGS: status %d, want 201", rec.Code)
	}
	rec = doReq(t, ts, "POST", "/api/v1/content/announcements", map[string]any{
		"title": "Courses general", "body": "B",
	}, staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: nil}))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("create general as MANAGE_COURSES: status %d, want 403", rec.Code)
	}
	// Staff with a programme-scoped MANAGE_COURSES grant writes to
	// that programme's board; scoped to another programme: 403.
	rec = doReq(t, ts, "POST", "/api/v1/content/announcements", map[string]any{
		"programme_slug": "go-backend-development", "title": "Scoped", "body": "B",
	}, staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: &progID}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create programme board as scoped staff: status %d, want 201", rec.Code)
	}
	otherID := "22222222-2222-2222-2222-222222222222"
	rec = doReq(t, ts, "POST", "/api/v1/content/announcements", map[string]any{
		"programme_slug": "go-backend-development", "title": "Wrong scope", "body": "B",
	}, staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: &otherID}))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("create programme board as wrong-scope staff: status %d, want 403", rec.Code)
	}
	// Unknown programme slug on create: 404.
	rec = doReq(t, ts, "POST", "/api/v1/content/announcements", map[string]any{
		"programme_slug": "no-such-programme", "title": "X", "body": "B",
	}, admin)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("create unknown programme board: status %d, want 404", rec.Code)
	}
	// PUT is grant-checked against the announcement's own board:
	// scoped staff may edit their programme's announcement but not
	// the general one.
	rec = doReq(t, ts, "PUT", "/api/v1/content/announcements/"+programmeID, map[string]any{"title": "Cohort news (edited)"},
		staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: &progID}))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT programme announcement as scoped staff: status %d, want 200", rec.Code)
	}
	generalID := ""
	for id, a := range ts.store.announcements {
		if a.ProgrammeID == nil && a.Title == "General news" {
			generalID = id
		}
	}
	rec = doReq(t, ts, "PUT", "/api/v1/content/announcements/"+generalID, map[string]any{"title": "Edited"},
		staffToken(t, auth.Grant{Permission: "MANAGE_COURSES", ProgrammeID: &progID}))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("PUT general announcement as MANAGE_COURSES staff: status %d, want 403", rec.Code)
	}
	// DELETE unpublishes (200, published=false) and the row leaves
	// the board.
	rec = doReq(t, ts, "DELETE", "/api/v1/content/announcements/"+programmeID, nil, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE announcement: status %d, want 200", rec.Code)
	}
	deleted := decodeData[Announcement](t, rec)
	if deleted.Published {
		t.Fatalf("deleted announcement published = true, want false")
	}
	rec = doReq(t, ts, "GET", "/api/v1/content/boards/go-backend-development", nil, admin)
	items := decodeData[[]Announcement](t, rec)
	if len(items) != 1 { // the scoped "Scoped" announcement remains
		t.Fatalf("programme board after delete = %d items, want 1", len(items))
	}
	// DELETE of a missing announcement is 404.
	rec = doReq(t, ts, "DELETE", "/api/v1/content/announcements/"+uuid.NewString(), nil, admin)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE missing announcement: status %d, want 404", rec.Code)
	}
}

// --- Waitlist ---

func TestWaitlist(t *testing.T) {
	ts := newTestServer()
	admin := adminToken(t)

	// Validation matches the current Next.js route.
	for _, body := range []map[string]any{
		{"email": "not-an-email", "programme": "go-backend-development"},
		{"email": "a@b.c", "programme": "go-backend-development"}, // TLD too short
		{"email": "ok@example.com", "programme": "Bad Slug!"},
		{"email": "ok@example.com", "programme": ""},
	} {
		rec := doReq(t, ts, "POST", "/api/v1/content/waitlist", body, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("waitlist %v: status %d, want 400", body, rec.Code)
		}
	}
	// First signup: 201. Duplicate (same email+programme): 200, same id.
	rec := doReq(t, ts, "POST", "/api/v1/content/waitlist",
		map[string]any{"email": "  LEARNER@Example.com ", "programme": "go-backend-development"}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("waitlist first: status %d, body %s", rec.Code, rec.Body.String())
	}
	first := decodeData[WaitlistSignup](t, rec)
	if first.Email != "learner@example.com" {
		t.Fatalf("waitlist email = %q, want lowercased/trimmed learner@example.com", first.Email)
	}
	// The response carries the deterministic CAPI event_id for this
	// signup — the SAME event_id the browser must fire for the Lead,
	// so Meta deduplicates the pair.
	if want := tracking.EventID("waitlist.signed_up", first.ID); first.EventID != want {
		t.Fatalf("waitlist event_id = %q, want the deterministic %s", first.EventID, want)
	}
	rec = doReq(t, ts, "POST", "/api/v1/content/waitlist",
		map[string]any{"email": "learner@example.com", "programme": "go-backend-development"}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("waitlist duplicate: status %d, want 200", rec.Code)
	}
	dup := decodeData[WaitlistSignup](t, rec)
	if dup.ID != first.ID {
		t.Fatalf("waitlist duplicate id = %q, want %q", dup.ID, first.ID)
	}
	// A duplicate writes no new event, so it carries no event_id —
	// the browser must not fire a Lead for it.
	if dup.EventID != "" {
		t.Fatalf("waitlist duplicate event_id = %q, want \"\" (no new event)", dup.EventID)
	}
	// Same email, different programme: a new signup.
	rec = doReq(t, ts, "POST", "/api/v1/content/waitlist",
		map[string]any{"email": "learner@example.com", "programme": "youtube-automation"}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("waitlist other programme: status %d, want 201", rec.Code)
	}
	// Only two outbox events (one per created signup), not three.
	if len(ts.store.outbox) != 2 {
		t.Fatalf("outbox after waitlist = %d rows, want 2", len(ts.store.outbox))
	}
	// Admin export lists both; a plain user is 403.
	rec = doReq(t, ts, "GET", "/api/v1/content/waitlist", nil, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("waitlist export: status %d, want 200", rec.Code)
	}
	signups := decodeData[[]WaitlistSignup](t, rec)
	if len(signups) != 2 {
		t.Fatalf("waitlist export = %d signups, want 2", len(signups))
	}
	rec = doReq(t, ts, "GET", "/api/v1/content/waitlist", nil, userToken(t))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("waitlist export as USER: status %d, want 403", rec.Code)
	}
}

// --- Site pages ---

func TestSitePages(t *testing.T) {
	ts := newTestServer()
	admin := adminToken(t)

	// Seed a page through the store, then read it publicly.
	if _, err := ts.store.UpsertSitePage(context.Background(), "faq", SitePageInput{
		Title:  strptr("Frequently asked questions"),
		Blocks: &[]SitePageBlock{{Heading: "Q?", Body: "A."}},
	}); err != nil {
		t.Fatalf("seed faq page: %v", err)
	}
	rec := doReq(t, ts, "GET", "/api/v1/content/pages/faq", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET faq: status %d, want 200", rec.Code)
	}
	page := decodeData[SitePage](t, rec)
	if page.Title != "Frequently asked questions" || len(page.Blocks) != 1 || page.Blocks[0].Heading != "Q?" {
		t.Fatalf("GET faq = %+v, want the seeded page", page)
	}
	// Unknown slug is 404 on both verbs.
	rec = doReq(t, ts, "GET", "/api/v1/content/pages/nope", nil, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET unknown page: status %d, want 404", rec.Code)
	}
	rec = doReq(t, ts, "PUT", "/api/v1/content/pages/nope", map[string]any{"title": "X"}, admin)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PUT unknown page: status %d, want 404", rec.Code)
	}
	// Admin PUT updates; re-read shows the change.
	rec = doReq(t, ts, "PUT", "/api/v1/content/pages/faq", map[string]any{
		"title":  "FAQ",
		"blocks": []map[string]string{{"heading": "Q2?", "body": "A2."}, {"heading": "Q3?", "body": "A3."}},
	}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT faq: status %d, body %s", rec.Code, rec.Body.String())
	}
	page = decodeData[SitePage](t, rec)
	if page.Title != "FAQ" || len(page.Blocks) != 2 {
		t.Fatalf("PUT faq = %+v, want updated title + 2 blocks", page)
	}
	// Non-admin PUT is 403.
	rec = doReq(t, ts, "PUT", "/api/v1/content/pages/faq", map[string]any{"title": "X"}, userToken(t))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("PUT faq as USER: status %d, want 403", rec.Code)
	}
	// Upsert is idempotent at the store level: same values, same row.
	before, _ := ts.store.GetSitePage(context.Background(), "faq")
	if _, err := ts.store.UpsertSitePage(context.Background(), "faq", SitePageInput{
		Title:  strptr("FAQ"),
		Blocks: &[]SitePageBlock{{Heading: "Q2?", Body: "A2."}, {Heading: "Q3?", Body: "A3."}},
	}); err != nil {
		t.Fatalf("re-upsert faq: %v", err)
	}
	after, _ := ts.store.GetSitePage(context.Background(), "faq")
	if before.ID != after.ID || before.Title != after.Title || len(after.Blocks) != 2 {
		t.Fatalf("re-upsert changed the page: %+v -> %+v", before, after)
	}
}

func strptr(s string) *string { return &s }
