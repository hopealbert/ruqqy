// Types for the platform service (Phase 5).
//
// The service owns settings, the activity log, audit trail, outbox
// and contact submissions (REBUILD-BACKEND-PLAN.md §4.7,
// docs/REBUILD-DATABASE-SCHEMA.md §6, docs/api/platform.yaml).
package main

import (
	"time"

	"github.com/google/uuid"
)

// Setting is one row of the settings table. Known keys (see
// KnownSettingKeys in handlers_admin.go): adsense_publisher_id (the
// Google AdSense publisher ID, "ca-pub-…"; empty or malformed means
// no ID) and adsense_enabled ("true" switches advertising on; unset
// or anything else means off — an ID alone never turns ads on),
// meta_pixels (the JSON ad pixel list), meta_pixel_id,
// meta_capi_token, meta_test_event_code, resend_api_key,
// support_email. Values are returned in full to admin callers only;
// they are never written to logs.
type Setting struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SettingInput is one entry of a PUT /admin/settings body.
type SettingInput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ActivityEvent is one row of the activity log — the feed Hermes
// reads for student relations. Metadata carries the ingested
// envelope (event_id, aggregate, aggregate_id, occurred_at,
// consent, payload) plus the CAPI outcome under "capi" when the
// event maps to a Meta event (see capi.go).
type ActivityEvent struct {
	ID        uuid.UUID      `json:"id"`
	EventID   *uuid.UUID     `json:"event_id,omitempty"`
	UserID    *uuid.UUID     `json:"user_id"`
	Type      string         `json:"type"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// ActivityFilter scopes a ListActivity call.
type ActivityFilter struct {
	Type   string
	UserID *uuid.UUID
	Cursor string
	Limit  int
}

// AtRiskStudent is one row of the GET /admin/overview at-risk list.
//
// Heuristic (platform tables only — the service calls no other
// service in this phase): a user who has an order.completed (or
// legacy CHECKOUT_COMPLETED) event but no lesson.completed (or
// legacy SESSION_COMPLETED) event in the last 14 days. "No lesson
// event in the last 14 days" means either never completed a lesson
// (LastLessonCompletedAt nil) or the last one is older than the
// window. This is a nudge list for student relations, not a
// diagnosis — a learner may simply be between modules.
type AtRiskStudent struct {
	UserID                uuid.UUID  `json:"user_id"`
	LastOrderCompletedAt  time.Time  `json:"last_order_completed_at"`
	LastLessonCompletedAt *time.Time `json:"last_lesson_completed_at"`
}

// Overview is the GET /admin/overview response body. All counts come
// from this service's own tables: activity_events and
// contact_submissions. Waitlist signups are counted from
// waitlist.signed_up / waitlist_signup activity events (the content
// service owns the waitlist_signups table in Phase 5; this service
// does not read it).
type Overview struct {
	Counts struct {
		ActivityEvents     int            `json:"activity_events"`
		ActivityByType     map[string]int `json:"activity_by_type"`
		WaitlistSignups    int            `json:"waitlist_signups"`
		ContactSubmissions int            `json:"contact_submissions"`
		AtRiskStudents     int            `json:"at_risk_students"`
	} `json:"counts"`
	AtRiskStudents []*AtRiskStudent `json:"at_risk_students"`
	RecentEvents   []*ActivityEvent `json:"recent_events"`
}

// EventIngestRequest is the fixed POST /events envelope (Worker C's
// relay builds to this; do not change it unilaterally). Type is a
// DOMAIN event (e.g. order.completed); the §8 Meta catalogue
// constrains the CAPI event names the mapping emits, not this field
// — see KnownDomainEventTypes in handlers_events.go.
type EventIngestRequest struct {
	EventID     string         `json:"event_id"`
	Type        string         `json:"type"`
	Aggregate   string         `json:"aggregate"`
	AggregateID string         `json:"aggregate_id"`
	UserID      *string        `json:"user_id"`
	Payload     map[string]any `json:"payload"`
	OccurredAt  string         `json:"occurred_at"`
	Consent     bool           `json:"consent"`
}

// EventIngestResponse is the POST /events response: 201 for a fresh
// event, 200 with deduped:true when the event_id was already logged.
type EventIngestResponse struct {
	EventID  string `json:"event_id"`
	Accepted bool   `json:"accepted"`
	Deduped  bool   `json:"deduped"`
}

// ContactSubmission is one row of contact_submissions.
type ContactSubmission struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// ContactRequest is the POST /contact body.
type ContactRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

// EmailRequest is the POST /email body (internal, service-to-service).
type EmailRequest struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	HTML    string `json:"html"`
}

// EmailResponse is the POST /email success body: the Resend id.
type EmailResponse struct {
	ID   string `json:"id"`
	Sent bool   `json:"sent"`
}

// AuditLogEntry is one row of audit_log (admin writes in this
// service append one; details never carry secret values).
type AuditLogEntry struct {
	ID         uuid.UUID      `json:"id"`
	ActorID    uuid.UUID      `json:"actor_id"`
	Action     string         `json:"action"`
	TargetType *string        `json:"target_type"`
	TargetID   *uuid.UUID     `json:"target_id"`
	Details    map[string]any `json:"details,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}
