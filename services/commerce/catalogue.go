// Catalogue client for the commerce service.
//
// The commerce service never reads catalogue rows directly (one
// database per service, no cross-service joins — schema doc §0). It
// resolves a programme's id, price and published flag over HTTP
// against the catalogue service. The pricing endpoint is public, so
// no caller token is forwarded — the catalogue's
// GET /programmes/{slug} is a public read.
//
// Base URL: CATALOGUE_URL, default http://localhost:8082 — the
// catalogue service DIRECT, not the gateway (same pattern as the
// learning service's catalogue.go: the gateway would add a hop and
// its own rate limits).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ProgrammeRef is a programme as returned by the catalogue's
// programme detail: only the fields commerce needs — id, slug,
// title, price and published. (The catalogue's full ProgrammeDetail
// carries modules and a capstone summary too; unknown fields are
// ignored on decode.)
type ProgrammeRef struct {
	ID        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Price     float64   `json:"price"`
	Published bool      `json:"published"`
}

// CatalogueError is a catalogue call failure carrying the HTTP status
// the catalogue answered with (or 503 when it could not be reached),
// so handlers can map catalogue-404 → 404 and
// catalogue-unreachable → 503 instead of a generic 500.
type CatalogueError struct {
	Status  int
	Message string
}

func (e *CatalogueError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("catalogue: status %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("catalogue: status %d", e.Status)
}

// CatalogueClient resolves programme data over HTTP.
type CatalogueClient interface {
	GetProgramme(ctx context.Context, slug string) (*ProgrammeRef, error)
}

// httpCatalogueClient is the HTTP implementation of CatalogueClient.
type httpCatalogueClient struct {
	baseURL string
	http    *http.Client
}

// NewCatalogueClient returns a CatalogueClient talking to the
// catalogue service at baseURL (e.g. http://localhost:8082). A
// trailing slash on baseURL is ignored.
func NewCatalogueClient(baseURL string) CatalogueClient {
	return &httpCatalogueClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// dataEnvelope is the catalogue's success envelope {"data": ...}.
type dataEnvelope[T any] struct {
	Data T `json:"data"`
}

// get performs a GET against path (relative to baseURL) and decodes
// the data envelope into out. Transport failures are 503; a non-2xx
// status is returned verbatim as a *CatalogueError.
func (c *httpCatalogueClient) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return &CatalogueError{Status: http.StatusServiceUnavailable, Message: err.Error()}
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return &CatalogueError{Status: http.StatusServiceUnavailable, Message: err.Error()}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return &CatalogueError{Status: http.StatusBadGateway, Message: err.Error()}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &CatalogueError{Status: resp.StatusCode, Message: strings.TrimSpace(string(body))}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return &CatalogueError{Status: http.StatusBadGateway, Message: "invalid catalogue response: " + err.Error()}
	}
	return nil
}

func (c *httpCatalogueClient) GetProgramme(ctx context.Context, slug string) (*ProgrammeRef, error) {
	var env dataEnvelope[*ProgrammeRef]
	if err := c.get(ctx, "/api/v1/catalogue/programmes/"+slug, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return nil, &CatalogueError{Status: http.StatusNotFound, Message: "programme not found"}
	}
	return env.Data, nil
}
