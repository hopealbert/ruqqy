// Package logging provides structured JSON logging shared by every
// Ruqqi Academy Go service. Logs are JSON on stdout with a "service"
// attribute and, when available, a "request_id". No PII or secrets
// may be logged by callers.
package logging

import (
	"context"
	"log/slog"
	"os"
)

type requestIDKey struct{}

// New returns a JSON slog logger tagged with the service name.
func New(service string) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", service)
}

// WithRequestID stores a request ID in ctx for later retrieval.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID returns the request ID stored in ctx, or "" if none.
func RequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}
	return ""
}
