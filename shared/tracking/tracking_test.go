package tracking

import (
	"strings"
	"testing"
)

func TestEventIDDeterministic(t *testing.T) {
	// The same business record must ALWAYS produce the same
	// event_id — that is the dedup contract.
	a := EventID("order.completed", "11111111-1111-1111-1111-111111111111")
	b := EventID("order.completed", "11111111-1111-1111-1111-111111111111")
	if a != b {
		t.Fatalf("EventID not deterministic: %q != %q", a, b)
	}
	// Different records, and different event types for the same
	// record, must NOT collide.
	if c := EventID("order.completed", "22222222-2222-2222-2222-222222222222"); c == a {
		t.Fatalf("EventID collided across aggregate IDs: %q", c)
	}
	if c := EventID("user.verified", "11111111-1111-1111-1111-111111111111"); c == a {
		t.Fatalf("EventID collided across event types: %q", c)
	}
	// It must be a valid UUID (v5: version digit 5).
	if len(a) != 36 || a[14] != '5' {
		t.Fatalf("EventID %q is not a UUIDv5", a)
	}
}

func TestEventNameFor(t *testing.T) {
	cases := map[string]string{
		"order.completed":    "Purchase",
		"user.verified":      "CompleteRegistration",
		"waitlist.signed_up": "Lead",
		"user.created":       "",
		"lesson.completed":   "",
	}
	for eventType, want := range cases {
		if got := EventNameFor(eventType); got != want {
			t.Fatalf("EventNameFor(%q) = %q, want %q", eventType, got, want)
		}
	}
}

func TestIsValidPixelID(t *testing.T) {
	valid := []string{"123456789012345", "1234567890123456"}
	for _, id := range valid {
		if !IsValidPixelID(id) {
			t.Fatalf("IsValidPixelID(%q) = false, want true", id)
		}
	}
	invalid := []string{
		"", "123", "12345678901234", // 14 digits
		"12345678901234567", // 17 digits
		"12345678901234a", " 123456789012345", "123456789012345 ",
	}
	for _, id := range invalid {
		if IsValidPixelID(id) {
			t.Fatalf("IsValidPixelID(%q) = true, want false", id)
		}
	}
}

func TestIsValidAdSenseClient(t *testing.T) {
	if !IsValidAdSenseClient("ca-pub-1234567890123456") {
		t.Fatal("valid publisher ID rejected")
	}
	invalid := []string{"", "pub-1234567890123456", "ca-pub-", "ca-pub-abc", "ca-pub-123 ", "CA-PUB-123"}
	for _, id := range invalid {
		if IsValidAdSenseClient(id) {
			t.Fatalf("IsValidAdSenseClient(%q) = true, want false", id)
		}
	}
}

func TestIsValidSlotID(t *testing.T) {
	if !IsValidSlotID("9876543210") {
		t.Fatal("valid slot ID rejected")
	}
	// Placeholders and malformed values must be refused.
	invalid := []string{"", "0000000000", "1234567890", "0987654321", "abc123", "12 34", "123-456"}
	for _, id := range invalid {
		if IsValidSlotID(id) {
			t.Fatalf("IsValidSlotID(%q) = true, want false", id)
		}
	}
}

func TestAdSensePublisherDigits(t *testing.T) {
	if got := AdSensePublisherDigits("ca-pub-1234567890123456"); got != "pub-1234567890123456" {
		t.Fatalf("AdSensePublisherDigits = %q, want pub-1234567890123456", got)
	}
	if got := AdSensePublisherDigits("pub-123"); got != "" {
		t.Fatalf("AdSensePublisherDigits(invalid) = %q, want \"\"", got)
	}
}

func TestHashEmail(t *testing.T) {
	// Normalisation: trim + lowercase before hashing.
	if a, b := HashEmail("  User@Example.COM "), HashEmail("user@example.com"); a != b {
		t.Fatalf("HashEmail did not normalise: %q != %q", a, b)
	}
	if got := HashEmail("user@example.com"); len(got) != 64 || got != strings.ToLower(got) {
		t.Fatalf("HashEmail = %q, want a 64-char lowercase hex SHA-256", got)
	}
	if got := HashEmail(""); got != "" {
		t.Fatalf("HashEmail(\"\") = %q, want \"\"", got)
	}
	// The hash is NOT the raw value and is NOT reversible from it.
	if HashEmail("user@example.com") == "user@example.com" {
		t.Fatal("HashEmail returned the raw email")
	}
}

func TestHashPhone(t *testing.T) {
	// Normalisation: digits only (keeps the leading country code).
	if a, b := HashPhone("+1 (555) 123-4567"), HashPhone("15551234567"); a != b {
		t.Fatalf("HashPhone did not normalise: %q != %q", a, b)
	}
	if got := HashPhone("15551234567"); len(got) != 64 {
		t.Fatalf("HashPhone = %q, want a 64-char SHA-256", got)
	}
	if got := HashPhone(""); got != "" {
		t.Fatalf("HashPhone(\"\") = %q, want \"\"", got)
	}
}

func TestSynthesiseFBC(t *testing.T) {
	// Existing fbc is never overwritten.
	if got := SynthesiseFBC("fb.1.123.abc", "def", 456); got != "fb.1.123.abc" {
		t.Fatalf("SynthesiseFBC overwrote an existing fbc: %q", got)
	}
	// fbclid present, fbc absent: synthesised.
	if got := SynthesiseFBC("", "abc123", 1700000000000); got != "fb.1.1700000000000.abc123" {
		t.Fatalf("SynthesiseFBC = %q, want fb.1.1700000000000.abc123", got)
	}
	// Neither present: empty.
	if got := SynthesiseFBC("", "", 1700000000000); got != "" {
		t.Fatalf("SynthesiseFBC = %q, want \"\"", got)
	}
}
