// Learning client for the identity service (Phase 4).
//
// Identity owns no enrolments; the learning service does. When
// identity issues an access token (signin, refresh, Google callback),
// it asks learning for the user's enrolments so the JWT `enrolled[]`
// claim carries the user's programme slugs.
//
// The call is best-effort by design: it times out after 2 seconds,
// and ANY failure (client unconfigured, token unset, learning
// unreachable, non-200, bad payload) degrades to enrolled=[] with a
// warning log — it must never fail signin or refresh. The claim
// refreshes at the next refresh, so a transient learning outage
// self-heals within one access-token lifetime (15 min). Signup
// deliberately skips the call: a brand-new user has no enrolments.
//
// Endpoint: GET {LEARNING_URL}/api/v1/learning/internal/enrolments
// ?user_id=<uuid>, authenticated with the shared internal bearer
// token (INTERNAL_SERVICE_TOKEN — the same value learning is
// configured with). Direct service-to-service call, not via the
// gateway.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// EnrolmentsClient resolves a user's enrolled programme slugs from
// the learning service.
type EnrolmentsClient interface {
	// ListEnrolledSlugs returns the programme slugs the user is
	// enrolled in. An error means "unknown" — the caller degrades
	// to enrolled=[].
	ListEnrolledSlugs(ctx context.Context, userID string) ([]string, error)
}

// httpLearningClient is the HTTP implementation of EnrolmentsClient.
type httpLearningClient struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewLearningClient returns an EnrolmentsClient talking to the
// learning service at baseURL (e.g. http://localhost:8083), presenting
// token as the shared internal bearer <redacted> A trailing slash on
// baseURL is ignored.
func NewLearningClient(baseURL, token string) EnrolmentsClient {
	return &httpLearningClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 2 * time.Second},
	}
}

// internalEnrolment is one entry of learning's internal enrolment
// listing: the programme id plus its slug. Only the slug is used here.
type internalEnrolment struct {
	ProgrammeID   string `json:"programme_id"`
	ProgrammeSlug string `json:"programme_slug"`
}

func (c *httpLearningClient) ListEnrolledSlugs(ctx context.Context, userID string) ([]string, error) {
	if c.token == "" {
		return nil, errors.New("learning: INTERNAL_SERVICE_TOKEN is not set")
	}
	u := c.baseURL + "/api/v1/learning/internal/enrolments?user_id=" + url.QueryEscape(userID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("learning: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("learning: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("learning: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("learning: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var env struct {
		Data []internalEnrolment `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("learning: invalid response: %w", err)
	}
	slugs := make([]string, 0, len(env.Data))
	for _, e := range env.Data {
		if e.ProgrammeSlug != "" {
			slugs = append(slugs, e.ProgrammeSlug)
		}
	}
	return slugs, nil
}

// loadEnrolled resolves the user's enrolled programme slugs from
// learning, degrading to [] on any failure. A nil client (tests, or
// a server built without one) is the same as "learning unavailable":
// [] with a warning, never an error.
func (s *Server) loadEnrolled(ctx context.Context, userID string) []string {
	if s.Learning == nil {
		s.Log.Warn("learning client not configured; issuing token with enrolled=[]", "user", userID)
		return []string{}
	}
	slugs, err := s.Learning.ListEnrolledSlugs(ctx, userID)
	if err != nil {
		s.Log.Warn("learning enrolment lookup failed; issuing token with enrolled=[]", "user", userID, "error", err)
		return []string{}
	}
	if slugs == nil {
		return []string{}
	}
	return slugs
}
