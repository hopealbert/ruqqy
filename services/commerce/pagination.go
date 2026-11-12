package main

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

// Cursor scheme (same convention as the identity, catalogue and
// learning services): an opaque cursor is base64url("<RFC3339Nano
// timestamp>|<id>"), where the timestamp is the created_at value the
// page is ordered by and <id> is the row's UUID. Pages order by
// (created_at DESC, id DESC) and resume past the cursor, so the
// codec is shared by every list in the service.
//
// A malformed cursor is an error from DecodeCursor; callers treat it
// as the first page (same convention as identity/catalogue/learning).
func EncodeCursor(t time.Time, id string) string {
	raw := t.Format(time.RFC3339Nano) + "|" + id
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
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, "", errors.New("invalid cursor")
	}
	return t, parts[1], nil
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
