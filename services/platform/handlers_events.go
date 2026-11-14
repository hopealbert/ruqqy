// POST /events — internal event ingestion (Phase 5).
//
// Services post their domain events here; the platform persists them
// to the activity log and fans out to Meta CAPI where the §8 mapping
// applies. Auth is the shared INTERNAL_SERVICE_TOKEN bearer (see
// withInternal in middleware.go); the route is registered outside
// the JWT group and is NOT proxied by the gateway for the internal
// path — direct service-to-service calls only. The gateway's
// POST /events route stays requireAuth as today.
//
// Envelope (fixed contract — Worker C's relay builds to this):
// {"event_id": "<uuid, dedupe key>", "type": "<domain event>",
// "aggregate": "order", "aggregate_id": "<uuid>",
// "user_id": "<uuid or null>", "payload": {...},
// "occurred_at": "<rfc3339>", "consent": true|false}
//
// Validation note (spec TODO resolved): "type" is a DOMAIN event,
// not a §8 CAPI name — the envelope example itself is
// "order.completed", which is not in the §8 catalogue. The incoming
// domain type is validated against the known domain registry below
// (anything else is 400); the §8 catalogue constrains the CAPI event
// names the mapping emits (CompleteRegistration, Purchase, Lead —
// see capiMapping in capi.go), and only mapped events are forwarded.
// PageView / ViewContent / Search are Pixel-only and never
// server-sent.
package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/hopealbert/ruqqy/shared/apierr"
)

// KnownDomainEventTypes is the registry of domain event types the
// platform accepts. It covers every event the plan names as emitted
// by the six services (§4.2–§4.6: user.created, user.verified,
// user.signed_in, password.reset, permissions.changed,
// programme.updated, lesson.published, lesson.completed,
// milestone.completed, course.passed, capstone.graded,
// order.completed, waitlist.signed_up, blog.published) plus the
// legacy ActivityEvent names the current Next.js app records
// (src/lib/events.ts) so history ingested under the old names is
// accepted identically. Anything else is a 400 VALIDATION_FAILED.
var KnownDomainEventTypes = map[string]bool{
	"user.created":             true,
	"user.verified":            true,
	"user.signed_in":           true,
	"password.reset":           true,
	"permissions.changed":      true,
	"programme.updated":        true,
	"lesson.published":         true,
	"lesson.completed":         true,
	"milestone.completed":      true,
	"course.passed":            true,
	"capstone.graded":          true,
	"order.completed":          true,
	"waitlist.signed_up":       true,
	"blog.published":           true,
	"SIGNUP":                   true,
	"SIGNIN":                   true,
	"EMAIL_VERIFIED":           true,
	"PASSWORD_RESET_REQUESTED": true,
	"PASSWORD_RESET_COMPLETED": true,
	"SESSION_COMPLETED":        true,
	"SESSION_REOPENED":         true,
	"SCORE_SAVED":              true,
	"MILESTONE_COMPLETED":      true,
	"CHECKOUT_COMPLETED":       true,
	"DISCOUNT_REDEEMED":        true,
	"waitlist_signup":          true,
}

// IngestEvent handles POST /api/v1/platform/events.
//
// Behaviour:
//  1. Validate the envelope (event_id + type + payload required;
//     type must be in the registry; aggregate_id / user_id must be
//     UUIDs when present; occurred_at must be RFC 3339 when
//     present).
//  2. Persist to activity_events, deduped by event_id: a duplicate
//     returns the existing row with 200 and deduped:true, never a
//     second row and never a second fan-out.
//  3. Fan out to Meta CAPI when the type maps (see capi.go): with
//     consent=false the event is logged but NOT forwarded
//     ("skipped: no consent"); when Meta is unconfigured the event
//     is recorded only ("capi: unconfigured, event recorded only");
//     a failed send is recorded as "failed" with the HTTP status.
//     The outcome is merged into the activity row's metadata under
//     "capi". A fan-out failure never fails the ingest — the event
//     is already logged.
//  4. Fresh events answer 201, duplicates 200, both with
//     {"event_id", "accepted": true, "deduped": bool}.
func (s *Server) IngestEvent(w http.ResponseWriter, r *http.Request) {
	var body EventIngestRequest
	if !decodeJSONBody(w, r, &body) {
		return
	}
	var details []fieldError
	eventID, err := uuid.Parse(body.EventID)
	if err != nil {
		details = append(details, fieldError{Field: "event_id", Message: "event_id must be a uuid"})
	}
	if body.Type == "" {
		details = append(details, fieldError{Field: "type", Message: "type is required"})
	} else if !KnownDomainEventTypes[body.Type] {
		details = append(details, fieldError{Field: "type", Message: "unknown event type"})
	}
	if body.Payload == nil {
		details = append(details, fieldError{Field: "payload", Message: "payload is required"})
	}
	var aggregateID *uuid.UUID
	if body.AggregateID != "" {
		parsed, err := uuid.Parse(body.AggregateID)
		if err != nil {
			details = append(details, fieldError{Field: "aggregate_id", Message: "aggregate_id must be a uuid"})
		} else {
			aggregateID = &parsed
		}
	}
	var userID *uuid.UUID
	if body.UserID != nil && *body.UserID != "" {
		parsed, err := uuid.Parse(*body.UserID)
		if err != nil {
			details = append(details, fieldError{Field: "user_id", Message: "user_id must be a uuid"})
		} else {
			userID = &parsed
		}
	}
	var occurredAt time.Time
	if body.OccurredAt != "" {
		parsed, err := time.Parse(time.RFC3339, body.OccurredAt)
		if err != nil {
			details = append(details, fieldError{Field: "occurred_at", Message: "occurred_at must be RFC 3339"})
		} else {
			occurredAt = parsed
		}
	} else {
		occurredAt = time.Now().UTC()
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	// The full envelope rides in metadata so the activity row is a
	// complete record of what was ingested (the table has no
	// per-field columns for aggregate/payload).
	metadata := map[string]any{
		"event_id":    eventID.String(),
		"occurred_at": occurredAt.Format(time.RFC3339),
		"consent":     body.Consent,
		"payload":     body.Payload,
	}
	if body.Aggregate != "" {
		metadata["aggregate"] = body.Aggregate
	}
	if aggregateID != nil {
		metadata["aggregate_id"] = aggregateID.String()
	}

	ev, deduped, err := s.Store.IngestEvent(r.Context(), eventID, userID, body.Type, metadata)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if deduped {
		// Never fan out twice for one event_id.
		apierr.WriteData(w, http.StatusOK, EventIngestResponse{EventID: eventID.String(), Accepted: true, Deduped: true})
		return
	}

	// Fan-out: only mapped domain events reach Meta, and only with
	// consent and configuration. The outcome is recorded on the row.
	if capiEvent := capiMapping(body.Type); capiEvent != "" {
		outcome := s.forwardToCAPI(r, ev, capiEvent, body, occurredAt)
		if err := s.Store.UpdateActivityMetadata(r.Context(), ev.ID, map[string]any{"capi": outcome}); err != nil {
			s.Log.Error("recording capi outcome failed", "event_id", eventID, "error", err)
		}
	}

	apierr.WriteData(w, http.StatusCreated, EventIngestResponse{EventID: eventID.String(), Accepted: true, Deduped: false})
}

// forwardToCAPI resolves config, applies the consent and
// configuration gates, and posts to Meta when allowed — to EVERY
// enabled pixel with a token, with the SAME payload (and the same
// shared event_id, so Meta dedupes per pixel). It returns the
// outcome to record in the activity row's metadata: the aggregate
// status plus one outcome per pixel.
//
// The event_id is the envelope's event_id, verbatim. The services
// write tracking.EventID(domainType, aggregateID) (UUIDv5) into the
// outbox, so the envelope already carries the one deterministic
// event_id the browser fired for the same conversion — this function
// never invents one. event_time is the action's time (occurredAt),
// not the send time. The tracking context (fbp/fbc/fbclid/IP/UA)
// rides in the payload's "tracking" object.
func (s *Server) forwardToCAPI(r *http.Request, ev *ActivityEvent, capiEvent string, body EventIngestRequest, occurredAt time.Time) metaCAPIOutcome {
	if !body.Consent {
		return metaCAPIOutcome{Status: "skipped_no_consent", Detail: "skipped: no consent", EventName: capiEvent}
	}
	configs := s.resolveMetaConfigs(r.Context())
	if len(configs) == 0 {
		return metaCAPIOutcome{Status: "unconfigured", Detail: "capi: unconfigured, event recorded only", EventName: capiEvent}
	}
	email, _ := body.Payload["email"].(string)
	phone, _ := body.Payload["phone"].(string)
	sourceURL, _ := body.Payload["event_source_url"].(string)
	if sourceURL == "" {
		sourceURL, _ = body.Payload["source_url"].(string)
	}
	in := capiEventInput{
		EventName:      capiEvent,
		EventID:        body.EventID,
		EventSourceURL: sourceURL,
		Email:          email,
		Phone:          phone,
		Tracking:       parseTrackingContext(body.Payload),
		EventTimeUnix:  occurredAt.Unix(),
		CustomData:     capiCustomData(capiEvent, body.Payload),
	}
	sent, failed := 0, 0
	outcomes := []metaPixelOutcome{}
	for _, cfg := range configs {
		in.TestEventCode = cfg.TestEventCode
		payload := buildCapiPayload(in)
		status, err := s.sendCAPIEvent(r.Context(), cfg, payload)
		if err != nil {
			s.Log.Error("meta capi event failed", "event_name", capiEvent, "event_id", body.EventID, "pixel_id", cfg.PixelID, "status", status, "error", err)
			outcomes = append(outcomes, metaPixelOutcome{PixelID: cfg.PixelID, Status: "failed", Detail: "capi: send failed", HTTPStatus: status})
			failed++
			continue
		}
		outcomes = append(outcomes, metaPixelOutcome{PixelID: cfg.PixelID, Status: "sent", Detail: "capi: sent", HTTPStatus: status})
		sent++
	}
	outcome := metaCAPIOutcome{EventName: capiEvent, Pixels: outcomes}
	switch {
	case failed == 0:
		outcome.Status = "sent"
		outcome.Detail = "capi: sent"
	case sent == 0:
		outcome.Status = "failed"
		outcome.Detail = "capi: send failed"
	default:
		outcome.Status = "partial"
		outcome.Detail = "capi: sent to some pixels"
	}
	if len(configs) == 1 {
		// Single-pixel shape is unchanged: the top-level HTTP
		// status is the one pixel's status.
		outcome.HTTPStatus = outcomes[0].HTTPStatus
	}
	return outcome
}
