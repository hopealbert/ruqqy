// Learning client for the commerce service.
//
// Checkout completion creates the enrolment through the learning
// service's internal endpoints (built by Worker B in parallel —
// this file codes against the contract as written in the Phase 4
// brief, and must not renegotiate it):
//
//   - GET {LEARNING_URL}/api/v1/learning/internal/enrolments?user_id=<uuid>
//     — the user's enrolments (programme_id + programme_slug). Used
//     for the already-enrolled check.
//   - POST {LEARNING_URL}/api/v1/learning/internal/enrolments
//     {user_id, programme_id, order_id} — creates the enrolment
//     (200 existing / 201 created).
//
// (The /api/v1/learning prefix is the codebase convention: every route
// carries its /api/v1/<service> prefix. The learning service and
// identity's client both use it; this client was reconciled to match.)
//
// Both calls authenticate with Authorization: Bearer
// <INTERNAL_SERVICE_TOKEN>. The token has no default: when it is
// unset the client fails every call closed with a 503 LearningError
// instead of ever calling learning unauthenticated.
//
// Failure semantics (handlers rely on these):
//   - ListEnrolments failing (unreachable, 503, bad token) means the
//     already-enrolled check cannot run — the handler fails closed
//     with 503 and never risks a duplicate enrolment.
//   - CreateEnrolment failing after the order was created means the
//     order exists but the enrolment does not — the handler answers
//     502 with the order id and a retryable note, and a re-complete
//     with the same idempotency key retries the enrolment.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// LearningEnrolment is one enrolment as returned by the learning
// service's internal list endpoint.
type LearningEnrolment struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"user_id"`
	ProgrammeID   uuid.UUID  `json:"programme_id"`
	ProgrammeSlug string     `json:"programme_slug"`
	OrderID       *uuid.UUID `json:"order_id"`
	CreatedAt     time.Time  `json:"created_at"`
}

// LearningError is a learning call failure carrying the HTTP status
// the learning service answered with (or 503 when it could not be
// reached / the internal token is not configured), so handlers can
// map it to 503 (fail closed) or 502 (enrolment provisioning
// failed) as the step requires.
type LearningError struct {
	Status  int
	Message string
}

func (e *LearningError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("learning: status %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("learning: status %d", e.Status)
}

// LearningClient talks to the learning service's internal enrolment
// endpoints. It is an interface so checkout handlers are
// unit-testable without a running learning service.
type LearningClient interface {
	// ListEnrolments returns the user's enrolments.
	ListEnrolments(ctx context.Context, userID uuid.UUID) ([]*LearningEnrolment, error)
	// CreateEnrolment creates the enrolment for an order. The
	// learning service answers 200 when the enrolment already
	// exists and 201 when it created one; both are success here.
	CreateEnrolment(ctx context.Context, userID, programmeID, orderID uuid.UUID) (*LearningEnrolment, error)
}

// httpLearningClient is the HTTP implementation of LearningClient.
type httpLearningClient struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewLearningClient returns a LearningClient talking to the learning
// service at baseURL (e.g. http://localhost:8083) with the internal
// service token. A trailing slash on baseURL is ignored. An empty
// token is allowed at construction (startup only warns) — calls then
// fail closed with a 503 LearningError.
func NewLearningClient(baseURL, token string) LearningClient {
	return &httpLearningClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// learningEnvelope is the learning service's success envelope
// {"data": ...}.
type learningEnvelope[T any] struct {
	Data T `json:"data"`
}

func (c *httpLearningClient) do(ctx context.Context, method, path string, body any, out any) error {
	if c.token == "" {
		return &LearningError{Status: http.StatusServiceUnavailable, Message: "internal service token is not configured"}
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return &LearningError{Status: http.StatusInternalServerError, Message: err.Error()}
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, rdr)
	if err != nil {
		return &LearningError{Status: http.StatusServiceUnavailable, Message: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return &LearningError{Status: http.StatusServiceUnavailable, Message: err.Error()}
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return &LearningError{Status: http.StatusBadGateway, Message: err.Error()}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &LearningError{Status: resp.StatusCode, Message: strings.TrimSpace(string(respBody))}
	}
	if out != nil {
		if err := json.Unmarshal(respBody, out); err != nil {
			return &LearningError{Status: http.StatusBadGateway, Message: "invalid learning response: " + err.Error()}
		}
	}
	return nil
}

func (c *httpLearningClient) ListEnrolments(ctx context.Context, userID uuid.UUID) ([]*LearningEnrolment, error) {
	var env learningEnvelope[[]*LearningEnrolment]
	if err := c.do(ctx, http.MethodGet, "/api/v1/learning/internal/enrolments?user_id="+userID.String(), nil, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		env.Data = []*LearningEnrolment{}
	}
	return env.Data, nil
}

func (c *httpLearningClient) CreateEnrolment(ctx context.Context, userID, programmeID, orderID uuid.UUID) (*LearningEnrolment, error) {
	var env learningEnvelope[*LearningEnrolment]
	body := map[string]string{
		"user_id":      userID.String(),
		"programme_id": programmeID.String(),
		"order_id":     orderID.String(),
	}
	if err := c.do(ctx, http.MethodPost, "/api/v1/learning/internal/enrolments", body, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return nil, &LearningError{Status: http.StatusBadGateway, Message: "learning returned no enrolment"}
	}
	return env.Data, nil
}
