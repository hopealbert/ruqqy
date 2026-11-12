package main

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
)

// Cursor scheme (Phase 2 decision): an opaque cursor is
// base64url("<ordering>|<id>"), where <ordering> is the integer the
// page is ordered by (programmes/courses/pathways: the ordering
// column; lessons: number) and <id> is the row's UUID. Pages order by
// (ordering ASC, id ASC) and resume with (ordering, id) > cursor, so
// the codec is shared by every list in the service — only the integer
// being encoded changes. This differs from the identity service, whose
// cursor encodes (created_at, id); catalogue lists sort by ordering,
// not by creation time, so created_at would not resume correctly.
//
// A malformed cursor is an error from DecodeCursor; the store treats
// it as the first page (same convention as identity's ListUsers).
func EncodeCursor(ordering int, id string) string {
	raw := strconv.Itoa(ordering) + "|" + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor reverses EncodeCursor.
func DecodeCursor(s string) (int, string, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return 0, "", errors.New("invalid cursor")
	}
	parts := strings.SplitN(string(b), "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return 0, "", errors.New("invalid cursor")
	}
	ordering, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", errors.New("invalid cursor")
	}
	return ordering, parts[1], nil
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
