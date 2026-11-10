## Chapter 2 — Error design: one envelope for every failure

**Objectives.** Design a single error format for the whole API; map domain errors to HTTP responses in one place. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes, exercises as homework if needed.

### Theory

#### Inconsistent errors are a client-side tax

Every client of your API must parse your failures: to decide whether to retry, to show the user something meaningful, to log something greppable. If `GET /orders` fails with `{"error": "not found"}`, `POST /orders` with `{"message": "invalid", "field": "total"}`, and a third endpoint with an HTML error page from the framework, the client needs three parsers and a prayer. Worse, your own on-call engineers need three log formats. One envelope, everywhere, is not tidiness — it is an interface contract with the same status as your success shapes, and Chapter 5 puts it in the OpenAPI document where it belongs.

#### RFC 9457 problem details

RFC 9457 (**Problem Details for HTTP APIs**) standardises the envelope. A problem response is a JSON object served as `application/problem+json`:


| `type` | A URI identifying the **kind** of problem. Doubles as documentation URL. Stable across releases. |
| --- | --- |
| `title` | A short human summary of that kind of problem. Stable. |
| `status` | The HTTP status code, repeated in the body so the body alone is interpretable in a log. |
| `detail` | A human explanation of **this occurrence** ("total_pence must be positive"). May vary; clients must not parse it. |
| `instance` | A URI identifying this occurrence — in this course, the request ID, which is your support-correlation key. |


Extension members are explicitly allowed. This API adds one: `code`, a stable machine-readable string (`order.not_found`, `order.invalid_total`) that clients branch on. The discipline is: *clients branch on `status` and `code`; humans read `title` and `detail`; nobody parses `detail` programmatically.*

One deliberate change from GO106. The service you built there already had one error envelope for every failure — a body wrapped as `{"error": …}` carrying a stable `code`, a human `message` and a `details` map of field-level messages, served as `application/json` with the status present only in the response header. This course keeps the envelope — the concept does not change — and re-specifies its wire shape as RFC 9457 problem details, the standard format the capstone API adopts from here on. The migration is deliberate, and the mapping is mechanical: the `{"error": …}` wrapper is dropped, leaving a flat object; GO106's single `message` splits into `title`, the stable summary of the kind of problem, and `detail`, the explanation of this one occurrence; `status` moves into the body, so a logged body interprets itself; `instance` carries the request ID; the `details` map becomes the `fields` array extension you will add in this chapter's exercises; and `code` survives unchanged, as an extension member — still the value clients branch on. The content type becomes `application/problem+json`. Nothing about the discipline changes — one envelope, one place that renders it, internals never leaking — only the shape is standardised, so clients of the capstone meet the format the wider ecosystem already documents.

#### Two kinds of information, two destinations

An error carries two audiences' worth of information. The client needs to know what **it** can fix. Your logs need the cause: the SQL error, the refused connection, the stack. These must never mix. The single most common API information leak is the framework or a careless handler serialising an internal error — database errors disclose schema and credentials-adjacent detail; Chapter 2's worked example deliberately triggers one so you can watch the envelope swallow it. The rule: handlers return **typed** errors that know their client-facing shape; anything untyped becomes a generic 500 in the body and a detailed line in the log, correlated by the request ID in `instance`.

#### Centralise the mapping

If every handler formats its own errors, you have as many envelopes as handlers. The pattern used throughout this course: handlers return (or record) an `*apperr.Error`; one middleware renders it. The mapping from domain error to status lives in the error's construction — `NotFound(...)`, `Invalid(...)` — not in a switch statement in the handler.

### Worked example 2.1 — the `apperr` pattern and problem-details middleware

```go
// Chapter 2, worked example 1: one error envelope for every failure.
// Handlers return *Error values; a single middleware renders them as
// RFC 9457 problem details. Internals never leak.
package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Error is the only error type handlers return to the middleware.
type Error struct {
	Status int    // HTTP status
	Code   string // stable machine-readable code, e.g. "order.not_found"
	Title  string // short human summary (safe to show)
	Detail string // optional specifics (safe to show)
	cause  error  // internal only — logged, never serialised
}

func (e *Error) Error() string { return e.Code + ": " + e.Title }
func (e *Error) Unwrap() error { return e.cause }

func NotFound(code, title string) *Error {
	return &Error{Status: http.StatusNotFound, Code: code, Title: title}
}
func Invalid(code, title, detail string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: code, Title: title, Detail: detail}
}
func Internal(cause error) *Error {
	return &Error{Status: http.StatusInternalServerError, Code: "internal",
		Title: "internal server error", cause: cause}
}

// problem is the wire shape: RFC 9457 fields plus our stable code and
// the request ID for support correlation.
type problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Code     string `json:"code"`
	Instance string `json:"instance"`
}

var requestSeq int

func errorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestSeq++
		reqID := fmt.Sprintf("req-%04d", requestSeq)
		c.Set("request_id", reqID)
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err
		var ae *Error
		if !errors.As(err, &ae) {
			ae = Internal(err)
		}
		if ae.cause != nil {
			log.Printf("[%s] internal error: %v", reqID, ae.cause)
		}
		c.JSON(ae.Status, problem{
			Type:  "https://shop.example/problems/" + ae.Code,
			Title: ae.Title, Status: ae.Status, Detail: ae.Detail,
			Code: ae.Code, Instance: "/requests/" + reqID,
		})
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(errorMiddleware())

	r.GET("/v1/orders/:id", func(c *gin.Context) {
		if c.Param("id") != "1001" {
			_ = c.Error(NotFound("order.not_found", "order not found"))
			return
		}
		c.JSON(http.StatusOK, gin.H{"id": "1001", "total_pence": 2599})
	})
	r.POST("/v1/orders", func(c *gin.Context) {
		var in struct {
			Total int `json:"total_pence"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			_ = c.Error(&Error{Status: http.StatusBadRequest, Code: "body.malformed",
				Title: "request body is not valid JSON"})
			return
		}
		if in.Total <= 0 {
			_ = c.Error(Invalid("order.invalid_total",
				"total_pence must be positive", "got a non-positive total_pence"))
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": "1002"})
	})
	r.GET("/v1/boom", func(c *gin.Context) {
		// Simulates a database failure: the SQL text must NOT reach the client.
		_ = c.Error(Internal(errors.New("pq: password authentication failed for user \"shop\"")))
	})
	_ = r.Run("127.0.0.1:8102")
}
```

Three details deserve attention. First, `Error` carries an unexported `cause` field: it travels with the error for logging (and unwraps properly for `errors.As`/`Is`) but cannot be serialised — the type makes the leak impossible rather than unlikely. Second, `errors.As` in the middleware means a handler may wrap an `*Error` in context and still get the right rendering. Third, the unknown-error path: anything that is not an `*Error` becomes the generic internal problem **and** a log line carrying the request ID.

Captured traffic — note the third exchange, where the handler "fails" with a database credential error:

```text
$ GET /v1/orders/9999
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:40:54 GMT
Content-Length: 152

{"type":"https://shop.example/problems/order.not_found","title":"order not found","status":404,"code":"order.not_found","instance":"/requests/req-0001"}
$ POST invalid total
HTTP/1.1 422 Unprocessable Entity
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:40:54 GMT
Content-Length: 215

{"type":"https://shop.example/problems/order.invalid_total","title":"total_pence must be positive","status":422,"detail":"got a non-positive total_pence","code":"order.invalid_total","instance":"/requests/req-0002"}
$ GET /v1/boom (internal error — note what is NOT in the body)
HTTP/1.1 500 Internal Server Error
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:40:54 GMT
Content-Length: 144

{"type":"https://shop.example/problems/internal","title":"internal server error","status":500,"code":"internal","instance":"/requests/req-0003"}
--- server log ---
2026/11/09 21:40:54 [req-0003] internal error: pq: password authentication failed for user "shop"
```

The client sees `title: internal server error` and an `instance` it can quote to support. The credential-bearing cause exists only in the server log, next to the same request ID. That split is the whole lesson.

### Guided lab — adopt the envelope across the capstone

1. Create an `apperr` package in the capstone from Worked example 2.1, with constructors for the statuses the API uses so far: bad request, not found, conflict, unprocessable, internal.
2. Write the error-code catalogue as a table in the repository README: code, status, when it is returned. **Checkpoint:** every code in code appears in the catalogue and vice versa.


> ***Guided lab.***
>
> If a code is not in the catalogue, it does not ship. The catalogue is part of the API contract.


3. Refactor the capstone's order and product handlers to return typed errors; delete every ad-hoc `gin.H{"error": ...}` error body in the codebase.
4. Add request-ID propagation: an ID is generated (or accepted from `X-Request-Id` after a sanity check), stored in the Gin context, printed in `instance`, and included in every log line the request produces.
5. Prove it: trigger a 404, a 422 and a forced internal error with curl; confirm all three bodies match the envelope exactly and the internal cause appears only in the log.

**Deliverable:** the error-handling package adopted by all capstone routes, plus the written error-code catalogue.

### Practice exercises

1. **(core)** Add an `auth.unauthorized` and a `rate_limited` constructor pair to the `apperr` package, with catalogue entries. Why should `rate_limited` also carry a `Retry-After` header, and where in this design does that header get set?
2. **(core)** A handler currently returns `fmt.Errorf("db: %w", err)` where `err` is a PostgreSQL error saying `duplicate key value violates unique constraint "orders_client_ref_key"`. What should the client see, what should the log see, and which constructor produces it?
3. **(core)** Extend `problem` with a `fields` array for validation failures (field name + reason per entry) in a way that does not break clients that do not know the extension. Justify the shape against RFC 9457's extension rules.
4. **(stretch)** Two teams share your API platform. Team B wants `detail` in their own language. Argue for and against localising `detail` via `Accept-Language`, and state what must never be localised.

### Common errors and pitfalls

- *Serialising `err.Error()` into the response "temporarily".* Temporary leaks become permanent clients. The middleware's generic-500 path exists precisely so there is never a reason.
- *Branching on `detail` in the client.* `detail` is prose; it will be edited. Branch on `code`.
- **A different envelope for validation errors.** Validation failures are problems too, with field detail as an extension member — not a separate `{"errors": [...]}` universe.
- **Logging the cause without the request ID.** An uncorrelated log line is a rumour. The ID is what turns "something failed" into a findable event.

### Session summary


> ***Key points.***
>
> 
> - One envelope for every failure: RFC 9457 problem details, `application/problem+json`, plus a stable machine-readable `code`.
> - Clients branch on `status` + `code`; humans read `title` + `detail`; nobody parses `detail`.
> - Internal causes are logged with the request ID and never serialised. Untyped errors become generic 500s.
> - Handlers return typed errors; one middleware renders them; the code catalogue is part of the contract.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 11 at 37:35–41:43 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch lesson 11 for the error-handling and status-code conventions argued from the client's side, then compare its envelope with RFC 9457.
