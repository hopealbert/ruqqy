// Package tracking holds the shared, deduplication-critical rules
// for Ruqqy's Meta Pixel / Conversions API and Google AdSense
// integration.
//
// Ownership: the Go backend owns ALL tracking logic and config. The
// Next.js frontend is a thin loader only — one <script> tag for the
// Go-served /tracking.js, one SPA PageView hook, and the AdSense
// <ins> units. There is no GTM, no sGTM, and no CAPI Gateway.
//
// The two invariants this package enforces:
//
//  1. One event, one event_id. A conversion event_id is a UUIDv5
//     derived deterministically from the business record
//     (event type + aggregate ID). The browser event and the server
//     event for the same conversion MUST carry the same event_id and
//     the same event_name, so Meta deduplicates them (same
//     event_id + event_name within 48h). A fresh random UUID per
//     route is a dedup failure — it double-counts.
//  2. User data is hashed only after normalising, and only em/ph
//     are ever hashed. fbp, fbc, client_ip_address and
//     client_user_agent are sent RAW — hashing them breaks Meta's
//     matching.
package tracking

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// namespaceEventID is the UUIDv5 namespace for conversion
// event_ids. It is the RFC 4122 DNS namespace — a well-known constant
// chosen only for stability; any fixed UUID would do. The namespace
// MUST never change: an event_id already sent to Meta must be
// reproducible from the same business record forever.
var namespaceEventID = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

// EventID returns the single, deterministic event_id for one
// conversion. eventType is the domain event type (for example
// "order.completed"); aggregateID is the business record's ID
// (order ID, user ID, waitlist signup ID). Call it exactly once per
// conversion and use the result on BOTH the browser event and the
// server event. Two different conversions never collide, because the
// aggregate ID differs; the same conversion computed twice is
// identical, which is the whole point.
func EventID(eventType, aggregateID string) string {
	return uuid.NewSHA1(namespaceEventID, []byte(eventType+":"+aggregateID)).String()
}

// EventNameFor maps a domain event type to the Meta event name the
// browser and the server must both use. The mapping is the dedup
// contract — event_name is half of the dedup key, so it must be
// identical on both routes. Unknown types return "" (not a Meta
// event).
func EventNameFor(eventType string) string {
	switch eventType {
	case "order.completed":
		return "Purchase"
	case "user.verified":
		return "CompleteRegistration"
	case "waitlist.signed_up":
		return "Lead"
	}
	return ""
}

// ---------------------------------------------------------------------
// Validation (server-side; the admin UI must never be able to save a
// value the renderer then has to refuse silently).
// ---------------------------------------------------------------------

var (
	// pixelIDPattern: a Meta Pixel ID is 15–16 digits. The admin
	// UI's looser /^\d{1,32}$/ check must not be copied here.
	pixelIDPattern = regexp.MustCompile(`^[0-9]{15,16}$`)
	// adsenseClientPattern: a publisher ID is "ca-pub-" + digits.
	adsenseClientPattern = regexp.MustCompile(`^ca-pub-[0-9]+$`)
	// slotIDPattern: an AdSense ad-unit slot ID is digits only.
	slotIDPattern = regexp.MustCompile(`^[0-9]+$`)
)

// IsValidPixelID reports whether id is a plausible Meta Pixel ID
// (15–16 digits).
func IsValidPixelID(id string) bool { return pixelIDPattern.MatchString(id) }

// IsValidAdSenseClient reports whether id is a plausible AdSense
// publisher ID ("ca-pub-" + digits).
func IsValidAdSenseClient(id string) bool { return adsenseClientPattern.MatchString(id) }

// PlaceholderSlotIDs are slot values that must never be rendered or
// saved. "0000000000" is the placeholder the frontend used to
// hard-code; the others are the obvious fillers. Rendering one is a
// hard failure at Google (HTTP 400 and a "Low value content"
// rejection risk), so they are rejected at admin-save AND refused at
// render time.
var PlaceholderSlotIDs = map[string]bool{
	"0000000000": true,
	"1234567890": true,
	"0987654321": true,
	"1111111111": true,
}

// IsValidSlotID reports whether id is a real AdSense ad-unit slot ID
// (digits only, not a placeholder).
func IsValidSlotID(id string) bool {
	return slotIDPattern.MatchString(id) && !PlaceholderSlotIDs[id]
}

// AdSensePublisherDigits converts a validated publisher ID
// ("ca-pub-1234567890123456") to the digits ads.txt needs
// ("pub-1234567890123456"). It returns "" for an invalid ID.
func AdSensePublisherDigits(client string) string {
	if !IsValidAdSenseClient(client) {
		return ""
	}
	return "pub-" + strings.TrimPrefix(client, "ca-pub-")
}

// ---------------------------------------------------------------------
// User-data hashing (CAPI user_data). The rules come from Meta's
// CAPI documentation and are dedup-critical:
//   - em: trim + lowercase, then SHA-256.
//   - ph: strip everything that is not a digit, keep the leading
//     country code, then SHA-256.
//   - fbp, fbc, client_ip_address, client_user_agent: NEVER hashed.
// ---------------------------------------------------------------------

// HashSHA256 returns the lowercase hex SHA-256 of s.
func HashSHA256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// HashEmail normalises an email address (trim + lowercase) and
// returns its SHA-256 hex digest for Meta's em field. Empty input
// returns "".
func HashEmail(email string) string {
	normalised := strings.ToLower(strings.TrimSpace(email))
	if normalised == "" {
		return ""
	}
	return HashSHA256(normalised)
}

// HashPhone normalises a phone number (keep digits only, which
// preserves the leading country code) and returns its SHA-256 hex
// digest for Meta's ph field. Empty input returns "".
func HashPhone(phone string) string {
	var digits strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return ""
	}
	return HashSHA256(digits.String())
}

// ---------------------------------------------------------------------
// Browser tracking context (fbp / fbc / fbclid / IP / UA).
// ---------------------------------------------------------------------

// Context is the browser-derived data a server CAPI event needs to
// be matched to the same browser session. It travels with the domain
// event (inside the outbox payload's "tracking" object) — never in
// the URL, never in a cookie the backend sets.
//
//   - FBP is the _fbp cookie (the browser's Meta identifier).
//   - FBC is the _fbc cookie (click identifier, set when the user
//     arrived via a Facebook ad). It may be empty even when FBCLID
//     is present — in that case Go synthesises it (see SynthesiseFBC).
//   - FBCLID is the fbclid query parameter of the landing page.
//   - ClientIP / ClientUA are the raw request IP and User-Agent.
//     They are sent RAW to Meta, never hashed.
type Context struct {
	FBP      string `json:"fbp,omitempty"`
	FBC      string `json:"fbc,omitempty"`
	FBCLID   string `json:"fbclid,omitempty"`
	ClientIP string `json:"client_ip_address,omitempty"`
	ClientUA string `json:"client_user_agent,omitempty"`
}

// IsZero reports whether the context carries no browser data at
// all. Services use it to decide whether to include a "tracking"
// object in an outbox payload (an empty object is noise, not data).
func (c Context) IsZero() bool {
	return c.FBP == "" && c.FBC == "" && c.FBCLID == "" && c.ClientIP == "" && c.ClientUA == ""
}

// SynthesiseFBC builds the fbc value Meta expects when the browser
// had no _fbc cookie but arrived with an fbclid. The format is
// "fb.1.<unixMillis>.<fbclid>" (the "1" is Meta's subdomain index).
// It returns "" when fbclid is empty, and it never overwrites an
// existing fbc.
func SynthesiseFBC(fbc, fbclid string, unixMillis int64) string {
	if fbc != "" {
		return fbc
	}
	if fbclid == "" {
		return ""
	}
	return "fb.1." + strconv.FormatInt(unixMillis, 10) + "." + fbclid
}
