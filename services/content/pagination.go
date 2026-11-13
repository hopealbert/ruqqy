package main

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

// Cursor scheme (Phase 5 decision): an opaque cursor is
// base64url("<RFC3339Nano>|<id>"), where the timestamp is the row's
// ordering timestamp (published_at for blog posts and announcements,
// created_at for waitlist signups) and <id> is the row's UUID. Lists
// order by (timestamp DESC, id DESC) and resume with
// (timestamp, id) < cursor, so the codec is shared by every list in
// the service — only the timestamp column changes. This mirrors the
// identity service's (created_at, id) cursor; catalogue lists sort by
// an ordering column instead, so they use a different codec.
//
// A malformed cursor is an error from DecodeCursor; the store treats
// it as the first page (same convention as the identity and catalogue
// services).
func EncodeCursor(ts time.Time, id string) string {
	raw := ts.UTC().Format(time.RFC3339Nano) + "|" + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor reverses EncodeCursor.
func DecodeCursor(s string) (time.Time, string, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, "", errors.New("invalid cursor")
	}
	parts := strings.SplitN(string(b), "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return time.Time{}, "", errors.New("invalid cursor")
	}
	ts, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, "", errors.New("invalid cursor")
	}
	return ts, parts[1], nil
}

// clampLimit clamps a requested page size to 1..100 (default 20).
func clampLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}
