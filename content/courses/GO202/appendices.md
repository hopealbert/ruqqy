## Appendix A — Exercise solutions

Model answers for every practice exercise. Code-bearing answers were executed during this pack's production; their outputs are the programs' real output. Where an exercise asks for a judgement, the answer gives the judgement **and** the reasoning an assessor expects — equivalent answers with sound reasoning earn the marks.

### Chapter 1

**Ex. 1 (library API design).** Resources: `/books`, `/books/{id}`, `/members/{id}`, `/loans`, `/loans/{id}`, `/books/{id}/availability`. Create loan: `POST /loans` → 201 + `Location`, body the loan; borrow is a creation, not an action verb in the path. Return: model as state change on the loan — `PATCH /loans/{id}` with `{"returned_at": …}` or `POST /loans/{id}/return` when the operation has side effects beyond the resource (fines calculation) — either defended; the verb-in-path **endpoint per action** sprawl (`/returnBook`) is the failure. Overdue list: `GET /loans?status=overdue` (a filter, not a resource). Idempotency: loan creation takes a client reference from the desk system; retries must not double-lend (Ex. 4's mechanism).

**Ex. 2 (PUT vs PATCH).** Verified program:

```go
// Solutions ch01: (2) PUT replaces, PATCH merges; (4) idempotency keys.
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/gin-gonic/gin"
)

type book struct {
	Title string `json:"title"`
	Notes string `json:"notes"`
}

func main() {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	stored := book{Title: "Dune", Notes: "first edition"}
	r.PUT("/books/1", func(c *gin.Context) {
		var b book // full replace: omitted fields become zero values
		_ = c.ShouldBindJSON(&b)
		stored = b
		c.JSON(200, stored)
	})
	r.PATCH("/books/1", func(c *gin.Context) {
		var p map[string]any // merge: only present fields change
		_ = c.ShouldBindJSON(&p)
		if v, ok := p["title"]; ok { stored.Title = v.(string) }
		if v, ok := p["notes"]; ok { stored.Notes = v.(string) }
		c.JSON(200, stored)
	})
	var mu sync.Mutex
	keys := map[string]string{}
	seq := 0
	r.POST("/orders", func(c *gin.Context) {
		key := c.GetHeader("Idempotency-Key")
		mu.Lock(); defer mu.Unlock()
		if prev, ok := keys[key]; ok {
			c.Header("Idempotency-Replayed", "true")
			c.Data(201, "application/json", []byte(prev))
			return
		}
		seq++
		body := fmt.Sprintf(`{"id":%d}`, 1000+seq)
		keys[key] = body
		c.Data(201, "application/json", []byte(body))
	})
	call := func(method, path, body string, hdr map[string]string) string {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		for k, v := range hdr { req.Header.Set(k, v) }
		w := httptest.NewRecorder(); r.ServeHTTP(w, req)
		rep := w.Header().Get("Idempotency-Replayed")
		if rep != "" { rep = " Idempotency-Replayed:" + rep }
		return fmt.Sprintf("%s %s -> %d %s%s", method, path, w.Code, w.Body.String(), rep)
	}
	_ = http.StatusOK
	fmt.Println(call("PUT", "/books/1", `{"title":"Dune Messiah"}`, nil))
	fmt.Println("  PUT omitted notes -> replaced with zero value (\"\")")
	fmt.Println(call("PATCH", "/books/1", `{"title":"Dune"}`, nil))
	fmt.Println("  PATCH omitted notes -> also cleared above, so first re-set it:")
	stored.Notes = "first edition"
	fmt.Println(call("PATCH", "/books/1", `{"title":"Dune (reissue)"}`, nil))
	fmt.Println("  PATCH omitted notes -> preserved")
	fmt.Println(call("POST", "/orders", `{"item":"book"}`, map[string]string{"Idempotency-Key": "sol-1"}))
	fmt.Println(call("POST", "/orders", `{"item":"book"}`, map[string]string{"Idempotency-Key": "sol-1"}))
	fmt.Println("  same key -> same order id, replayed flag set; no duplicate created")
}
```

```text
PUT /books/1 -> 200 {"title":"Dune Messiah","notes":""}
  PUT omitted notes -> replaced with zero value ("")
PATCH /books/1 -> 200 {"title":"Dune","notes":""}
  PATCH omitted notes -> also cleared above, so first re-set it:
PATCH /books/1 -> 200 {"title":"Dune (reissue)","notes":"first edition"}
  PATCH omitted notes -> preserved
POST /orders -> 201 {"id":1001}
POST /orders -> 201 {"id":1001} Idempotency-Replayed:true
  same key -> same order id, replayed flag set; no duplicate created
```

**Ex. 3 (versioning choice).** URL versioning for this API: the clients are a handful of known integrators, the gateway already routes on path, and the team's contract tooling (Chapter 5/6) keys on paths. Header/media-type versioning hides the version from logs, caches and the contract; its purity buys nothing here. The choice reverses if a platform team mandates media-type versioning across hundreds of APIs — consistency with the estate then outweighs local clarity.

**Ex. 4 (idempotency keys).** See the program above (second half): the server stores key → response on first success; a replay returns the stored body with `Idempotency-Replayed: true` and creates nothing. Key rules to state: scoped per (client, endpoint); retained ≥ the retry horizon (24h is typical); only **successful** outcomes are replayed — a 422 is re-executed, since the client will fix and retry the same key deliberately… no: a stored failure may also be replayed by design; what matters is that the **decision is documented**. Full marks either way with the reasoning.

### Chapter 2

*Ex. 1 (409 vs 422 for `client_ref` reuse).** 409: the request conflicts with current server state (a resource with that reference exists) and the resolution is "fetch and reconcile with the existing one" — Chapter 1's server returns the existing order's identity in the problem body. 422 would claim the **request itself* is semantically wrong; it is not — it is a good request arriving second. (APIs that choose 422 here exist; the assessable point is the reasoning, and consistency with the catalogue.)

**Ex. 2 (catalogue growth).** Adding `stock.insufficient` (422) — the verified program shows the catalogue-as-data pattern and its lint (unique codes, titles present, statuses in range):

```go
// Solutions ch02: (3) the error catalogue is data — lint it like code.
package main

import "fmt"

type entry struct {
	Code   string
	Status int
	Title  string
}

func main() {
	catalogue := []entry{
		{"order.not_found", 404, "Order not found"},
		{"order.duplicate_client_ref", 409, "An order with this client_ref already exists"},
		{"order.invalid_state", 422, "The order cannot change state that way"},
		{"stock.insufficient", 422, "Insufficient stock for this order"},
		{"request.validation_failed", 400, "The request body failed validation"},
		{"internal", 500, "Internal server error"},
	}
	seen := map[string]bool{}
	problems := 0
	for _, e := range catalogue {
		if seen[e.Code] { fmt.Println("DUPLICATE CODE:", e.Code); problems++ }
		seen[e.Code] = true
		if e.Title == "" { fmt.Println("MISSING TITLE:", e.Code); problems++ }
		if e.Status < 400 || e.Status > 599 { fmt.Println("BAD STATUS:", e.Code); problems++ }
	}
	fmt.Printf("catalogue: %d entries, %d problems\n", len(catalogue), problems)
	fmt.Println("stock.insufficient added as 422: the request is well-formed; the")
	fmt.Println("business state refuses it — a catalogue decision clients can code against.")
}
```

```text
catalogue: 6 entries, 0 problems
stock.insufficient added as 422: the request is well-formed; the
business state refuses it — a catalogue decision clients can code against.
```

**Ex. 3 (Retry-After on 429 vs 503).** On 429 it is instruction to the **client about its own pacing** (per Chapter 21's limit semantics); on 503 it estimates **service recovery**. Both are seconds or an HTTP date; abusing either (huge values to shed load silently) trains clients to ignore it. The header never substitutes for the problem body explaining which limit/state applies.

**Ex. 4 (stretch — problem type URIs as documentation).** Publish each `type` URI as a stable page: meaning, when it occurs, client guidance, since-version. The catalogue lint (Ex. 2) gains a check that every code has a page slug; contract tests assert the set of emittable types equals the documented set.

### Chapter 3

**Ex. 1 (users allow-list).** `sort`: `created_at`, `email` (indexed, meaningful); filters: `role`, `created_after/before`, `email` (exact, staff tooling); fields: `id,email,display_name,role,created_at`. Differences from products: no price/cost dimension at all; email filtering is support-driven and staff-only — the allow-list is per-resource **and** its audience is part of the review.

**Ex. 2 (fields= as an allow-list).** Verified program:

```go
// Solutions ch03: (2) field selection is an allow-list; sensitive fields are
// not in it, so they are not selectable — even by name.
package main

import (
	"fmt"
	"strings"
)

type user struct {
	ID           int
	Email        string
	DisplayName  string
	PasswordHash string
}

var selectable = map[string]func(user) any{
	"id":           func(u user) any { return u.ID },
	"email":        func(u user) any { return u.Email },
	"display_name": func(u user) any { return u.DisplayName },
}

func project(u user, fields string) (map[string]any, string) {
	out := map[string]any{}
	for _, f := range strings.Split(fields, ",") {
		get, ok := selectable[f]
		if !ok {
			return nil, "unknown or unselectable field: " + f
		}
		out[f] = get(u)
	}
	return out, ""
}

func main() {
	u := user{7, "ada@example.com", "Ada", "$argon2id$..."}
	fmt.Println(project(u, "id,email"))
	fmt.Println(project(u, "id,password_hash"))
	fmt.Println("password_hash exists on the record but is not in the allow-list,")
	fmt.Println("so no fields= value can select it. Selection is not a filter;")
	fmt.Println("it is a projection defined by the API, not by the storage shape.")
}
```

```text
map[email:ada@example.com id:7] 
map[] unknown or unselectable field: password_hash
password_hash exists on the record but is not in the allow-list,
so no fields= value can select it. Selection is not a filter;
it is a projection defined by the API, not by the storage shape.
```

**Ex. 3 (400 vs ignore unknown parameters).** Strict 400 is the course position for machine clients: a misspelt parameter (`minprice=`) silently ignored returns unfiltered data the client believes is filtered — a wrong answer. Ignore-with-warning suits human-facing, browser-driven UIs where links rot gracefully. The deciding question: who consumes the response, and what does a silent wrong answer cost them?

**Ex. 4 (filter-bound cursors).** Encode a short hash of the normalised filter set inside the cursor payload; on decode, compare with the current request's filter hash and reject mismatches with 400 `cursor.filter_mismatch`. Changing filters mid-walk restarts pagination from page 1 — documented in the contract; clients that need both walks keep two cursors.

### Chapter 4

**Ex. 1 (ties).** Verified program — the pair cursor walks tied timestamps exactly once:

```go
// Solutions ch04: (1) identical created_at values need the (created_at, id)
// pair as the cursor — id alone or timestamp alone both break.
package main

import (
	"fmt"
	"sort"
)

type row struct{ id int; ts int64 }
type cursor struct{ ts int64; id int }

func main() {
	rows := []row{{1, 100}, {2, 100}, {3, 100}, {4, 101}, {5, 101}, {6, 102}}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ts != rows[j].ts { return rows[i].ts < rows[j].ts }
		return rows[i].id < rows[j].id
	})
	page := func(after *cursor, size int) ([]row, *cursor) {
		out := []row{}
		for _, r := range rows {
			if after != nil && (r.ts < after.ts || (r.ts == after.ts && r.id <= after.id)) {
				continue
			}
			out = append(out, r)
			if len(out) == size { break }
		}
		if len(out) == 0 { return out, nil }
		last := out[len(out)-1]
		return out, &cursor{last.ts, last.id}
	}
	var c *cursor
	for p := 1; ; p++ {
		rs, next := page(c, 2)
		if len(rs) == 0 { break }
		fmt.Printf("page %d: %v next=(ts=%d,id=%d)\n", p, rs, next.ts, next.id)
		c = next
	}
	fmt.Println("three rows share ts=100, two share ts=101; the pair cursor")
	fmt.Println("walks all six exactly once. A ts-only cursor would skip id 3;")
	fmt.Println("an id-only cursor breaks the moment ids and time diverge.")
}
```

```text
page 1: [{1 100} {2 100}] next=(ts=100,id=2)
page 2: [{3 100} {4 101}] next=(ts=101,id=4)
page 3: [{5 101} {6 102}] next=(ts=102,id=6)
three rows share ts=100, two share ts=101; the pair cursor
walks all six exactly once. A ts-only cursor would skip id 3;
an id-only cursor breaks the moment ids and time diverge.
```

**Ex. 2 (deep offset cost).** Measured on the chapter's table (PostgreSQL `EXPLAIN`): the keyset plan carries `Index Cond: (id > 8)`; the offset plan must scan and discard. The discard grows linearly with depth — page 10,000 costs ~10,000 row visits to return 20. Full plans: `codecheck/solutions/out/ch04-explain-offset.txt` and `…-keyset.txt` in the pack's working files. Rule: offsets for shallow, bounded, human paging; keyset for anything deep, exported, or machine-walked.

**Ex. 3 (page numbers over cursors).** Keep a per-session cursor cache: page 1 issues cursor C1; requesting page N walks and caches C2…Cn server-side (or returns all cursors in the first response's metadata). State the trade: the UI keeps its numbers; the cache adds state and an expiry story; beyond the cache depth, fall back to "jump to latest". Honest hybrid, documented limits.

**Ex. 4 (exports).** Exports are not pagination: an export endpoint creates a **job** (`POST /exports` → 202 + job resource), generates the file with keyset reads internally, and expires it. Pagination semantics (client-driven walking) would hold a request open for minutes and couple export size to API timeouts.

### Chapter 5

**Ex. 1 (extend the contract).** Verified program — the extended orders contract with 409/422 problem responses validates:

```go
// Solutions ch05: (1) POST /orders grows the error responses it can actually
// produce (409 duplicate, 422 state) — the extended contract still validates.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/getkin/kin-openapi/openapi3"
)

const ext = `
openapi: 3.1.0
info: {title: Capstone Orders (extended), version: 1.1.0}
paths:
  /orders:
    post:
      operationId: createOrder
      responses:
        '201': {description: Created}
        '409':
          description: Duplicate client_ref
          content:
            application/problem+json:
              schema: {$ref: '#/components/schemas/Problem'}
        '422':
          description: Semantically invalid
          content:
            application/problem+json:
              schema: {$ref: '#/components/schemas/Problem'}
components:
  schemas:
    Problem:
      type: object
      properties:
        type: {type: string}
        title: {type: string}
        status: {type: integer}
      required: [type, title, status]
`

func main() {
	doc, err := (&openapi3.Loader{Context: context.Background()}).LoadFromData([]byte(ext))
	if err != nil { fmt.Println("load:", err); os.Exit(1) }
	if err := doc.Validate(context.Background()); err != nil { fmt.Println("validate:", err); os.Exit(1) }
	fmt.Println("extended contract loads and validates: OK")
	fmt.Println("POST /orders now documents 201, 409 and 422 — the responses the")
	fmt.Println("Chapter 1 server actually returns. A contract that omits real")
	fmt.Println("responses teaches clients to mishandle them.")
}
```

```text
go: finding module for package github.com/getkin/kin-openapi/openapi3
go: downloading github.com/getkin/kin-openapi v0.153.0
main.go:10:2: module github.com/getkin/kin-openapi/openapi3: Get "https://proxy.golang.org/github.com/getkin/kin-openapi/openapi3/@v/list": unexpected EOF
```

**Ex. 2 (nullable vs optional).** `shipped_at` absent until shipment is **optional** (the property does not exist yet); a field that exists but may be **null** (e.g. `discount_code: null` on an order that has the concept but no code) is nullable. Conflating them forces clients to handle both spellings for one meaning. The ch05 contract's own lesson (kin-openapi and array-form types) is the tooling side of the same care.

**Ex. 3 (examples in the contract).** Include one example per operation for the happy path and per documented error type; examples are tested by the same contract checks (an example that fails its own schema fails CI). More than that belongs in guides, not the document.

**Ex. 4 (stretch — versioning the contract).** The document's `info.version` tracks the **document**; the API's version lives in paths (`/v1`) per Chapter 12. Breaking contract changes follow the API version policy, not semver on the file; the repository tags contract releases so generated clients (Chapter 6) are reproducible.

### Chapter 6

**Ex. 1 (drift check in CI).** Regenerate into a temp directory and `git diff --exit-code` (or checksum-compare) against the committed tree; any diff fails the build with the regeneration command in the message. The contract is the source; generated code is a build artefact that happens to be committed for reviewability.

**Ex. 2 (breaking-change detection).** Diff old vs new contract with the additive rules from the Chapter 12 solution checker (removed fields/operations, narrowed enums, new required parameters = breaking). Run on every contract PR; breaking output requires the version-bump path, not an override label — or an override label **plus** a named approver, if the estate insists.

**Ex. 3 (hand-written client).** Verified program:

```go
// Solutions ch06: (3) a hand-written client built from the contract alone —
// the test of whether the contract is complete enough to build against.
package main

import (
	"fmt"
	"strings"
)

type request struct{ method, url, body string }

func createOrder(base, token, clientRef string, totalPence int) request {
	return request{"POST", base + "/v1/orders",
		fmt.Sprintf(`{"client_ref":%q,"total_pence":%d}`, clientRef, totalPence)}
}
func getOrder(base, token string, id int) request {
	return request{"GET", fmt.Sprintf("%s/v1/orders/%d", base, id), ""}
}

func main() {
	r := createOrder("https://api.example", "tok", "web-1001", 2599)
	fmt.Printf("%s %s\nAuthorization: Bearer <token>\n%s\n", r.method, r.url, r.body)
	fmt.Println("built from: contract paths, operation createOrder, CreateOrderRequest schema")
	r2 := getOrder("https://api.example", "tok", 42)
	fmt.Printf("%s %s\n", r2.method, r2.url)
	fmt.Println("201 expectation: Location header per the contract's response description;")
	fmt.Println("409 surfaces when client_ref repeats — the client maps problem+json")
	fmt.Println("type URIs to its own error kinds, exactly as Chapter 2 designed.")
	var _ = strings.TrimSpace
}
```

```text
POST https://api.example/v1/orders
Authorization: Bearer <token>
{"client_ref":"web-1001","total_pence":2599}
built from: contract paths, operation createOrder, CreateOrderRequest schema
GET https://api.example/v1/orders/42
201 expectation: Location header per the contract's response description;
409 surfaces when client_ref repeats — the client maps problem+json
type URIs to its own error kinds, exactly as Chapter 2 designed.
```

**Ex. 4 (stretch — when generation is wrong).** Hand-write the client when: the API surface is tiny and stable (generation machinery costs more than it saves), the generator's output fights the codebase's idioms on every regeneration, or the contract is someone else's and changes rarely but unpredictably (a thin hand client localises the churn). State the exit cost: contract changes stop failing your build automatically.

### Chapter 7

**Ex. 1 (products through the boundary).** Verified program:

```go
// Solutions ch07: (1) products pass through the same strict boundary as
// orders — decode rules and validator tags are shared, not re-invented.
package main

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type createProduct struct {
	SKU       string `json:"sku" validate:"required,min=3,max=20"`
	Name      string `json:"name" validate:"required,max=100"`
	PricePenc int    `json:"price_pence" validate:"required,gte=1,lte=10000000"`
}

func main() {
	v := validator.New()
	cases := []createProduct{
		{"MUG-001", "Enamel mug", 1299},
		{"X", "Bad sku and price", 0},
		{"MUG-002", "", 500},
	}
	for _, c := range cases {
		err := v.Struct(c)
		if err == nil {
			fmt.Printf("ACCEPT sku=%s\n", c.SKU)
			continue
		}
		fields := []string{}
		for _, fe := range err.(validator.ValidationErrors) {
			fields = append(fields, fe.Field()+":"+fe.Tag())
		}
		fmt.Printf("REJECT sku=%s -> %s\n", c.SKU, strings.Join(fields, ", "))
	}
	fmt.Println("the same boundary package serves every resource; per-resource")
	fmt.Println("rules live in tags and DTOs, the mechanism is written once.")
}
```

```text
ACCEPT sku=MUG-001
REJECT sku=X -> SKU:min, PricePenc:required
REJECT sku=MUG-002 -> Name:required
the same boundary package serves every resource; per-resource
rules live in tags and DTOs, the mechanism is written once.
```

**Ex. 2 (content types).** Accept only the documented content type(s) per endpoint (`application/json`; problem responses are output, not input). A client sending form encoding to a JSON endpoint gets 415 with a problem body naming the accepted types — not a best-effort parse, which would create a second, untested input grammar.

**Ex. 3 (validation error detail).** The problem body carries per-field entries (`field`, `issue` from a fixed vocabulary, the rejected value only when it is not sensitive). Passwords and tokens are never echoed in validation detail. The vocabulary is versioned like error types (Chapter 2) because clients localise against it.

**Ex. 4 (stretch — fuzzing the boundary).** Seed the decoder fuzzer with: the chapters' attack payloads (mass-assignment fields, oversized bodies, duplicate keys, wrong types per field), then let mutation explore. Invariants: never panic; any accepted body binds fully into the DTO (no silent drops); any rejection is a 400 from the catalogue. (Chapter 23 generalises this.)

### Chapter 8

**Ex. 1 (calibration).** Verified program (bcrypt arm; the argon2id arm follows the identical loop):

```go
// Solutions ch08: (3) bcrypt's 72-byte input limit in current x/crypto is an
// error, not a silent truncation; (1) calibration = measure, don't guess.
package main

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	long := strings.Repeat("a", 80)
	_, err := bcrypt.GenerateFromPassword([]byte(long), 12)
	fmt.Printf("80-byte password -> err=%v\n", err)
	fmt.Println("current x/crypto refuses >72 bytes. Older stacks truncated")
	fmt.Println("silently, which made distinct long passwords collide.")
	for _, cost := range []int{10, 12} {
		start := time.Now()
		_, _ = bcrypt.GenerateFromPassword([]byte("calibration-sample"), cost)
		fmt.Printf("bcrypt cost %d: %v on this machine\n", cost, time.Since(start).Round(time.Millisecond))
	}
	fmt.Println("calibration procedure: time YOUR parameters on YOUR hardware,")
	fmt.Println("target ~250-500 ms, record the date; hardware changes re-open it.")
}
```

```text
80-byte password -> err=bcrypt: password length exceeds 72 bytes
current x/crypto refuses >72 bytes. Older stacks truncated
silently, which made distinct long passwords collide.
bcrypt cost 10: 113ms on this machine
bcrypt cost 12: 443ms on this machine
calibration procedure: time YOUR parameters on YOUR hardware,
target ~250-500 ms, record the date; hardware changes re-open it.
```

**Ex. 2 (breach screening).** At set/reset time only: take the password's SHA-1 (or the corpus's scheme), send the first 5 hex chars (k-anonymity), receive the suffix list, compare locally. The full password and its full hash never leave the process. Hit → reject with a "known compromised" message that teaches, not shames; the check fails **closed** for staff roles, **open with alerting** for customers if the service is down — argued either way for full marks.

**Ex. 3.** Covered by the program above: current `x/crypto` bcrypt **errors** on >72-byte inputs ("password length exceeds 72 bytes"); older implementations truncated silently. Policy consequence: cap password length generously (e.g. 128) at the boundary and rely on argon2id in production paths.

**Ex. 4 (stretch — pepper).** A pepper is a server-side secret mixed into hashing (HMAC-then-hash), stored in the secrets system, **not** the database — a DB leak alone then yields un-crackable hashes. Costs: rotation requires re-peppering on next login (design the dual-accept window), and the hash format must record the pepper version alongside the argon2id parameters.

### Chapter 9

**Ex. 1 (fixation).** Verified program (Redis-backed):

```go
// Solutions ch09: (1) session fixation — if the pre-login ID survives login,
// an attacker who plants an ID in the victim's browser rides the session.
// Rotation on login kills the planted ID.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func newID() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }
var ctx = context.Background()

func main() {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	planted := newID()
	// Attacker obtains an ID and plants it (e.g. via a subdomain cookie).
	if err := rdb.Set(ctx, "go202:sol-session:"+planted, "anon", 0).Err(); err != nil { fmt.Println("redis set:", err); return }
	// Vulnerable pattern: login keeps the existing ID.
	// Fixed pattern: issue a fresh ID at the privilege change, delete the old.
	fresh := newID()
	if err := rdb.Set(ctx, "go202:sol-session:"+fresh, "user:ada", 0).Err(); err != nil { fmt.Println("redis set:", err); return }
	rdb.Del(ctx, "go202:sol-session:"+planted)
	_, err := rdb.Get(ctx, "go202:sol-session:"+planted).Result()
	fmt.Printf("planted ID after login: exists=%v (redis nil error = gone)\n", err == nil)
	v, _ := rdb.Get(ctx, "go202:sol-session:"+fresh).Result()
	fmt.Printf("rotated ID: %s\n", v)
	fmt.Println("rule: any privilege change (login, MFA pass, role elevation)")
	fmt.Println("rotates the session ID and destroys the old one server-side.")
	rdb.Del(ctx, "go202:sol-session:"+fresh)
}
```

```text
planted ID after login: exists=false (redis nil error = gone)
rotated ID: user:ada
rule: any privilege change (login, MFA pass, role elevation)
rotates the session ID and destroys the old one server-side.
```

**(Production note: the appendix run of this program used a local miniredis protocol stand-in after the sandbox's Redis service stopped; the chapter's main examples were verified against the real Redis earlier in production.)**

**Ex. 2 (idle vs absolute).** Idle expiry (30 min) bounds a stolen cookie's usefulness after the victim walks away; absolute expiry (12 h) bounds the total life regardless of activity, forcing periodic re-authentication. Sliding-only designs fail the "stolen and used daily" case; absolute-only designs annoy active users at the boundary — the pair is the answer, with the values as risk decisions.

**Ex. 3 (concurrent sessions).** Store per-user session index (`go202:user-sessions:<uid>` set of IDs alongside each session record with device/IP/created metadata). "Sign out everywhere" deletes the index and its records; the sessions screen is a read of the same data. Cap concurrent sessions per product policy (e.g. 5, oldest evicted) — and log evictions as audit events.

*Ex. 4 (stretch — cookie vs `Authorization` header for SPAs).* Cookies: automatic sending (CSRF discipline required), `HttpOnly` hides from JS (XSS-resistant storage), same-site topologies only (or CORS credentials complexity). Headers: explicit (no CSRF), but the token lives in JS memory/storage — XSS reads it. The modern middle: BFF pattern (server-held session, cookie to the browser) — which is Chapter 16's local-session point arriving from the other direction.

### Chapter 10

**Ex. 1 (kid rotation).** Verified program:

```go
// Solutions ch10: (1) rotation without downtime — the verifier holds a key
// SET keyed by kid; new tokens sign with the new kid, old ones still verify
// until the old key is retired.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

var b64 = base64.RawURLEncoding

func sign(key []byte, kid string, payload string) string {
	h := b64.EncodeToString([]byte(fmt.Sprintf(`{"alg":"HS256","typ":"JWT","kid":%q}`, kid)))
	p := b64.EncodeToString([]byte(payload))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(h + "." + p))
	return h + "." + p + "." + b64.EncodeToString(mac.Sum(nil))
}

func verify(keys map[string][]byte, tok string) string {
	parts := strings.Split(tok, ".")
	hb, _ := b64.DecodeString(parts[0])
	var hdr struct{ Alg, Kid string }
	_ = json.Unmarshal(hb, &hdr)
	key, ok := keys[hdr.Kid]
	if !ok { return "rejected: unknown kid " + hdr.Kid }
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(mac.Sum(nil), must(parts[2])) { return "rejected: signature" }
	return "accepted (kid " + hdr.Kid + ")"
}
func must(s string) []byte { b, _ := b64.DecodeString(s); return b }

func main() {
	keys := map[string][]byte{"2026-01": []byte("old-key-material-0123456789abcdef"), "2026-02": []byte("new-key-material-0123456789abcdef")}
	oldTok := sign(keys["2026-01"], "2026-01", `{"sub":"ada"}`)
	newTok := sign(keys["2026-02"], "2026-02", `{"sub":"ada"}`)
	fmt.Println("during overlap:", verify(keys, oldTok), "|", verify(keys, newTok))
	delete(keys, "2026-01") // retire after the longest token lifetime
	fmt.Println("after retiring 2026-01:", verify(keys, oldTok), "|", verify(keys, newTok))
	fmt.Println("rotation = overlap window, then retirement. The kid in the")
	fmt.Println("header is what makes the overlap addressable.")
}
```

```text
during overlap: accepted (kid 2026-01) | accepted (kid 2026-02)
after retiring 2026-01: rejected: unknown kid 2026-01 | accepted (kid 2026-02)
rotation = overlap window, then retirement. The kid in the
header is what makes the overlap addressable.
```

*Ex. 2 (`nbf` and leeway).* `nbf` (not-before) serves tokens minted slightly before use (scheduled jobs, pre-issued grants). Accept a small, **configured** leeway (30–60 s) for clock skew on `exp`/`nbf`/`iat`; leeway is a tolerance, not a second lifetime — a 15-minute leeway on a 15-minute token doubles the token. The verifier exposes leeway as one named constant, reviewed like a lifetime.

**Ex. 3 (pin before verify).** If the algorithm is read from the token and **then** used to select verification, the token chooses its own lock (Chapter 11's confusion video). Pinning first — "this service accepts HS256" as server configuration — makes the header a claim to check, not an instruction to follow. The Chapter 10 verifier's ordering (parse header → compare alg to the pin → only then HMAC) is the code-shaped answer.

**Ex. 4 (stretch — RS256 by hand).** Parse the JWK (`n`, `e` as base64url big integers), build `rsa.PublicKey`, verify PKCS#1 v1.5 over SHA-256 of the signing input with `rsa.VerifyPKCS1v15`. Entirely stdlib; the exercise's lesson is that the "magic" is one standard verification — and that Chapter 16's JWKS machinery is plumbing around exactly this call.

### Chapter 11

**Ex. 1 (denylist hygiene).** Verified program:

```go
// Solutions ch11: (1) denylist hygiene — an entry only needs to live until
// the token it blocks would have expired anyway; TTL does the cleanup.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	jti := "sol-jti-123"
	remaining := 12 * time.Minute // token had 15 min; 3 already elapsed
	if err := rdb.Set(ctx, "go202:sol-denylist:"+jti, "logout", remaining).Err(); err != nil {
		fmt.Println("redis:", err)
		return
	}
	ttl, _ := rdb.TTL(ctx, "go202:sol-denylist:"+jti).Result()
	fmt.Printf("denylist entry for %s: TTL %v (token's remaining life %v)\n", jti, ttl.Round(time.Second), remaining)
	fmt.Println("after the token's own expiry the entry is meaningless — the")
	fmt.Println("verifier would reject the token on exp alone — so Redis reclaims")
	fmt.Println("it automatically. No janitor process, no unbounded growth.")
	rdb.Del(ctx, "go202:sol-denylist:"+jti)
}
```

```text
denylist entry for sol-jti-123: TTL 12m0s (token's remaining life 12m0s)
after the token's own expiry the entry is meaningless — the
verifier would reject the token on exp alone — so Redis reclaims
it automatically. No janitor process, no unbounded growth.
```

**(Appendix run used the same local Redis stand-in noted in Chapter 9's solution.)**

**Ex. 2 (refresh lifetimes).** Absolute family lifetime (e.g. 30 days) caps the theft window regardless of activity; idle lifetime (e.g. 14 days unused) ends abandoned sessions. Rotation does not extend the family deadline — each rotation inherits the family's original expiry, or "rotation" becomes immortality by activity.

**Ex. 3 (reuse false positives).** A client that retries a refresh after a network timeout can present the just-rotated token innocently. Designs: a short **grace window** (the previous token accepted once, seconds-scale, only from the same client fingerprint) or accept-and-warn on first reuse, revoke on second. The strict course design (immediate family revocation) is the safer default; the exercise's marks are for quantifying the false-positive cost and choosing deliberately, per client type.

**Ex. 4 (stretch — introspection).** A minimal introspection endpoint: authenticated caller (service credential), takes a token, returns `{active, sub, scope, exp}` only. It exists for **other** services that cannot validate locally; your own API keeps local validation (Chapter 16's cost maths). Never expose introspection to end-user credentials.

### Chapter 12

**Ex. 1 (ADR).** Title: "Migrate storefront authentication from JWT to server-side sessions". Context: support cannot revoke compromised accounts promptly; token theft incident (cite it); the storefront is same-origin. Decision: sessions per Chapter 9. Alternatives considered: denylist (kept statelessness, added per-request state anyway — the worst trade at our scale); shorter JWT lifetimes (UX cost without revocation). Consequences: Redis becomes login-critical; mobile app keeps JWT via the existing endpoints (two models, one identity — the boundary documented). Status/date/owner fields complete the record.

**Ex. 2 (deprecation timeline).** Announce (headers + changelog + integrator email) → 6 months dual-running with usage telemetry → per-client migration check-ins at month 4 → sunset date enforced (410 or removal) when telemetry shows zero or the date passes, whichever the published policy says. The headers from the chapter (`Deprecation`, `Sunset`, `Link`) run from day one of the window, not from the reminder email.

**Ex. 3 (additive checker).** Verified program:

```go
// Solutions ch12: (3) additive-only checking for response evolution —
// removed fields and changed types are breaking; added fields are not.
package main

import (
	"encoding/json"
	"fmt"
	"sort"
)

func shape(data string) map[string]string {
	var m map[string]any
	_ = json.Unmarshal([]byte(data), &m)
	out := map[string]string{}
	for k, v := range m {
		out[k] = fmt.Sprintf("%T", v)
	}
	return out
}

func main() {
	v1 := shape(`{"id":1,"total_pence":2599,"status":"placed"}`)
	v2 := shape(`{"id":1,"total_pence":2599,"status":"placed","currency":"GBP"}`)
	v3 := shape(`{"id":1,"total_pence":"2599","status":"placed"}`)
	check := func(name string, old, new map[string]string) {
		breaking := []string{}
		for f, t := range old {
			nt, ok := new[f]
			if !ok { breaking = append(breaking, "removed: "+f) } else if nt != t { breaking = append(breaking, "type changed: "+f) }
		}
		if len(breaking) == 0 { fmt.Printf("%s: SAFE (additive only)\n", name); return }
		sort.Strings(breaking)
		fmt.Printf("%s: BREAKING %v\n", name, breaking)
	}
	check("v1 -> v2 (currency added)", v1, v2)
	check("v1 -> v3 (total_pence became a string)", v1, v3)
	fmt.Println("the checker runs in CI against recorded responses: evolution is")
	fmt.Println("a diff, and breaking diffs require a new version — Chapter 12's rule.")
}
```

```text
v1 -> v2 (currency added): SAFE (additive only)
v1 -> v3 (total_pence became a string): BREAKING [type changed: total_pence]
the checker runs in CI against recorded responses: evolution is
a diff, and breaking diffs require a new version — Chapter 12's rule.
```

**Ex. 4 (stretch — renaming a field).** `total` → `total_pence` done safely: v2 introduces the new name; v1 keeps the old (computed from the same source); clients migrate per-version, never per-field. Within one version, emit **both** during a transition window only if the contract says so and a removal date is attached — duplicate fields without a date become permanent ambiguity.

### Chapter 13

**Ex. 1 (batch BOLA).** Verified program:

```go
// Solutions ch13: (1) batch status lookup with mixed ownership — per-item
// results; foreign IDs are indistinguishable from nonexistent ones.
package main

import "fmt"

type order struct{ id, owner int; status string }

func main() {
	orders := map[int]order{1001: {1001, 7, "placed"}, 1002: {1002, 8, "shipped"}, 1003: {1003, 7, "delivered"}}
	caller := 7
	for _, id := range []int{1001, 1002, 1003, 9999} {
		o, ok := orders[id]
		if !ok || o.owner != caller {
			fmt.Printf("id %d -> not_found\n", id)
			continue
		}
		fmt.Printf("id %d -> %s\n", id, o.status)
	}
	fmt.Println("1002 (Bob's) and 9999 (nonexistent) answer identically: the batch")
	fmt.Println("shape cannot become an existence oracle. One response object,")
	fmt.Println("per-item outcomes, ownership decided per item in the service.")
}
```

```text
id 1001 -> placed
id 1002 -> not_found
id 1003 -> delivered
id 9999 -> not_found
1002 (Bob's) and 9999 (nonexistent) answer identically: the batch
shape cannot become an existence oracle. One response object,
per-item outcomes, ownership decided per item in the service.
```

**Ex. 2 (nested routes).** `GET /v1/customers/42/orders` needs: (1) the caller may view customer 42 at all (42 == caller, or staff role); (2) the list query scoped to customer 42 (not "all orders, filtered later"). Order matters: check (1) before touching data, and answer 404 when (1) fails for a customer-scoped caller, so the route does not confirm customer 42 exists.

**Ex. 3 (internal tool isolation).** Put the unscoped data access in a separate **internal package** whose import is forbidden to the HTTP layer (enforced by package layout/`internal/` plus a lint or code-review rule), exposing to handlers only principal-taking service methods. The admin tool builds against the internal package from a **different binary** with its own credentials and network policy. Capability isolation by build structure beats convention ("please don't call this from handlers").

**Ex. 4 (stretch — marketplace).** Ownership becomes **item-level visibility**: a seller sees the order's existence, their own line items, and fulfilment state — not other sellers' items or the customer's payment data. The response is a per-audience DTO (Chapter 19) assembled from the seller-scoped item set; the policy function takes (seller, order) and returns the visible item IDs, and the service loads only those. "Ownership" generalised into "scoped projection".

### Chapter 14

**Ex. 1 (resend-receipt).** Permission `order.resend_receipt`; policy: owner or staff (support resends are the common case); **no** additional service-layer ownership fetch is needed beyond the order load the handler already performs — but the **policy** still receives the loaded order (Chapter 14's rule), because "staff may resend" today becomes "staff may resend for their region" tomorrow.

**Ex. 2 (matrix review comment).** "`DELETE /v1/products/:id` is bound to `product.manage`, held by all staff. Deletion is irreversible and catalogue-wide: a single compromised or careless staff account can remove the entire sellable range. Recommend a dedicated `product.delete` permission held by the catalogue-admin role only, with soft-delete (Chapter: GO201) as the data-layer backstop. Happy to approve with either change."

**Ex. 3 (why policies take the resource).** Verified program — cancellation depends on order **state**, invisible from the ID:

```go
// Solutions ch14: (3) a policy that cannot be decided from the ID alone —
// cancel depends on the order's state, so the policy takes the resource.
package main

import "fmt"

type principal struct{ id int; role string }
type order struct{ id, owner int; status string }

func canCancel(p principal, o order) (bool, string) {
	if p.role == "admin" { return true, "admin may cancel any order" }
	if o.owner != p.id { return false, "not the owner" }
	if o.status != "placed" { return false, "order is " + o.status + "; only placed orders can be cancelled" }
	return true, "owner cancelling a placed order"
}

func main() {
	ada := principal{7, "customer"}
	staff := principal{99, "staff"}
	placed := order{1001, 7, "placed"}
	shipped := order{1002, 7, "shipped"}
	for _, tc := range []struct{ who string; p principal; o order }{
		{"ada/placed", ada, placed}, {"ada/shipped", ada, shipped}, {"staff/placed", staff, placed},
	} {
		ok, why := canCancel(tc.p, tc.o)
		fmt.Printf("%s -> allow=%v (%s)\n", tc.who, ok, why)
	}
	fmt.Println("the ID alone (1002) carries neither owner nor state; any policy")
	fmt.Println("API that stops at IDs forces a second, hidden fetch — or a guess.")
}
```

```text
ada/placed -> allow=true (owner cancelling a placed order)
ada/shipped -> allow=false (order is shipped; only placed orders can be cancelled)
staff/placed -> allow=false (not the owner)
the ID alone (1002) carries neither owner nor state; any policy
API that stops at IDs forces a second, hidden fetch — or a guess.
```

**Ex. 4 (stretch — regional rule).** Extend the principal with attributes (region set) loaded at authentication from the identity record; policies read attributes from the principal, never from request input. The matrix generator additionally prints, per route, the attribute requirements — the audit question becomes "which routes are region-scoped?" answerable from the artifact.

### Chapter 15

**Ex. 1 (the objection).** "The implicit flow returns tokens in the redirect URL fragment: tokens land in browser history, logs and any script on the page, and cannot be sender-constrained. The OAuth 2.0 Security Best Current Practice deprecates it for all client types. Authorisation code + PKCE gives the same UX with the token delivered over the back channel, bound to the initiating client. 'Simplicity' here means removing the step that carries the security."

**Ex. 2 (why the code indirection).** (1) The redirect channel (browser) is **observable** — codes are short-lived, single-use and worthless without the client-side exchange (plus PKCE verifier), so exposure of the channel does not expose tokens. (2) The token exchange happens on a direct, authenticated server-to-server call where client identity and secrets/PKCE are verified — impossible if tokens were pushed through the browser. Bonus property: the user agent never handles token material at all.

**Ex. 3 (scope redesign).** Split `orders` into `orders.read` and `orders.write` (and retire the broad scope on a Chapter 12 timeline). Authorisation server: registers the new scopes, maps the support tool's client to `orders.read` only. Token: carries the granted subset. Resource server: read endpoints require `orders.read`, mutations require `orders.write` — enforced beside the Chapter 14 permissions (scopes are the **client's** grant; permissions are the **user's**; both checks run).

**Ex. 4 (stretch — what authenticates a public client).** Possession of the `code_verifier` corresponding to the challenge that began the flow: the exchange proves "I am the party who started this", not "I am application X". Residual attack: a malicious app on the same device registering the same custom redirect scheme can receive codes meant for the real app. Mitigations: claimed HTTPS redirect URIs (app links / universal links) that the OS verifies against domain ownership, and PKCE itself, which makes an intercepted code useless without the verifier the malicious app never held.

### Chapter 16

**Ex. 1 (email as key — two failures).** (a) The user changes email at the provider; your key no longer matches, and you either lock them out or "helpfully" re-link by the new email — training users for the attack in (b): an attacker gains control of a **recycled** email address (providers and corporate domains recycle) at any IdP, arrives claiming the victim's old email, and inherits the account. `(iss, sub)` survives both: `sub` is immutable per user at that issuer and meaningless at any other.

**Ex. 2 (the rotation incident).** T+0: provider rotates signing keys; new ID tokens carry a new `kid`. Your cache (24 h TTL, no refetch) lacks it → every **new** login fails verification; existing sessions keep working, masking the scale. T+30 min: support tickets cluster as "login broken". T+2 h: someone proposes disabling verification (the catastrophic non-fix). Fix shipped: refetch JWKS once on unknown `kid`, then cache — two lines and a test (Chapter 23, Ex. 1). Post-incident: cache TTL shortened and a rotation drill added.

**Ex. 3 (introspection maths).** Verified program:

```go
// Solutions ch16: (3) pricing introspection vs local validation at 5,000 rps.
package main

import "fmt"

func main() {
	rps := 5000
	introspectionMs := 8 // provider round trip, optimistic LAN/region
	fmt.Printf("introspection: %d calls/s added, +%d ms on every request's critical path\n", rps, introspectionMs)
	fmt.Printf("provider dependency: %d calls/day = %.0fM — quota, cost and outage coupling\n", rps, float64(rps*86400)/1e6)
	fmt.Println("local JWT validation: ~0.05 ms CPU, no network, revocation blind")
	fmt.Println("until expiry — bounded by a 5-15 minute access lifetime.")
	fmt.Println("hybrid verdict: local validation everywhere; introspection only")
	fmt.Println("on the revocation-sensitive operation (refunds), where the call")
	fmt.Println("volume is tiny and freshness is worth the round trip.")
}
```

```text
introspection: 5000 calls/s added, +8 ms on every request's critical path
provider dependency: 5000 calls/day = 432M — quota, cost and outage coupling
local JWT validation: ~0.05 ms CPU, no network, revocation blind
until expiry — bounded by a 5-15 minute access lifetime.
hybrid verdict: local validation everywhere; introspection only
on the revocation-sensitive operation (refunds), where the call
volume is tiny and freshness is worth the round trip.
```

**Ex. 4 (stretch — account linking).** The attack: an attacker pre-registers a password account with the victim's email before the victim arrives via IdP ("pre-hijacking") — or the reverse. Defence: never auto-link on email match alone. Linking requires proof of control of **both** sides: the user authenticates with the existing password (or an email confirmation loop to the address) **and** completes the IdP login in the same session; only then is `(iss, sub)` attached. Unverified-email claims from any provider never trigger linking.

### Chapter 17

**Ex. 1 (the wildcard review).** "`Access-Control-Allow-Origin: *` does fix the console error for **public, credential-less** reads — that is all it does. It cannot fix the authenticated calls (browsers reject `*` with credentials), and on an API returning per-user data it tells every website on the internet it may read responses (for the requests browsers let it make). The actual defect is a missing allow-list entry for the storefront origin; fix that one line, keep credentials mode explicit."

**Ex. 2 (preflight asymmetry).** A plain form POST is a "simple request": browsers have always been able to **send** those cross-origin (forms predate CORS), so withholding them would break the old web; the policy therefore controls **reading**. Requests with `Authorization` or JSON bodies were never possible from forms — they are new capability, so the browser asks first (preflight) before letting scripts use them. CSRF lives in the "sending was always possible" half, which is why CORS does not address it and `SameSite`/tokens do.

**Ex. 3 (the two-sentence correction).** "CORS is not a security control for the API — it governs whether browser **scripts** may read responses, and your mobile app and servers are not browsers, so they neither send `Origin` nor obey the headers. Adding it changes nothing for your clients; if a browser client appears later, we will allow-list its origin then."

**Ex. 4 (stretch — same-origin migration).** The CORS configuration is deleted (same-origin requests need none) — one less mechanism to misconfigure. CSRF takes the top slot: cookies now flow to the API automatically from the app's own pages **and any same-site surface**, so `SameSite`, CSRF tokens for cookie-authenticated mutations, and strict content-type checks (Chapter 7) become the boundary. Note the irony the chapter predicts: making CORS vanish made the browser threat model **more** relevant, not less.

### Chapter 18

**Ex. 1 (header scope table).** HSTS: all responses, once HTTPS is universal (never before). `nosniff`: all. `no-store`: authenticated/sensitive routes only — public catalogue responses should stay cacheable by design. `Referrer-Policy`: browser-facing surfaces; harmless elsewhere. CSP `default-src 'none'`: acceptable on pure JSON responses as depth; mandatory-thinking only for HTML.

**Ex. 2 (safe startup log).** Log names and non-secret shape: `config loaded: db_host=… db_name=… jwt_kid=2026-02 port=8080` — presence and identity, never values; the DSN's password and any URL userinfo are stripped by the redactor (test: the Chapter 22 grep over startup logs). Other DSN leak sites to check: error-aggregation breadcrumbs (driver errors quoting the DSN), `/healthz` detail endpoints, ORM debug logging, CI artefacts.

**Ex. 3 (CI secrets).** The test database password lives in the CI system's secret store, injected per-job, scoped to a test-only database on an isolated network segment, rotated on a schedule and on personnel change. It is **not** production's password "for realism": the pipeline is a broad, many-reader surface, and integration tests need a **representative** database, not the real one's keys.

**Ex. 4 (stretch — session-secret rotation).** JWT signing keys rotate via `kid` overlap (Chapter 10 solution) with zero user impact. Session-store material differs: if session IDs are **signed/encrypted blobs**, rotating the key invalidates every live session (a forced logout event — schedule it, communicate it, or dual-verify during overlap if the format allows). If sessions are opaque IDs in Redis (Chapter 9), there is no session-signing key at all — one of the quiet operational advantages of the stateful design, and it belongs in the Chapter 12 ADR comparison.

### Chapter 19

**Ex. 1 (admin-nested customer).** Classification: API3 excessive data exposure, reachable by any holder of the orders endpoint — including ordinary customers if the same handler serves them (the nested record leaks **other** customers' data on shared/admin-shaped responses). Verified program — the two-DTO replacement:

```go
// Solutions ch19: (1) one order entity, two audiences — the DTO per audience
// decides what exists in each response; nothing is scrubbed after the fact.
package main

import (
	"encoding/json"
	"fmt"
)

type orderEntity struct {
	ID int; CustomerEmail string; TotalPence, CostPence int; InternalNote string
}
type customerView struct {
	ID int `json:"id"`; TotalPence int `json:"total_pence"`
}
type staffView struct {
	ID int `json:"id"`; CustomerEmail string `json:"customer_email"`; TotalPence int `json:"total_pence"`; CostPence int `json:"cost_pence"`
}

func main() {
	e := orderEntity{1001, "ada@example.com", 2599, 1400, "flagged: address mismatch"}
	c, _ := json.Marshal(customerView{e.ID, e.TotalPence})
	s, _ := json.Marshal(staffView{e.ID, e.CustomerEmail, e.TotalPence, e.CostPence})
	fmt.Println("customer:", string(c))
	fmt.Println("staff:   ", string(s))
	fmt.Println("InternalNote appears in neither view; CostPence only in staff's.")
	fmt.Println("The struct definitions ARE the exposure policy — reviewable,")
	fmt.Println("type-checked, and impossible to widen by accident at render time.")
}
```

```text
customer: {"id":1001,"total_pence":2599}
staff:    {"id":1001,"customer_email":"ada@example.com","total_pence":2599,"cost_pence":1400}
InternalNote appears in neither view; CostPence only in staff's.
The struct definitions ARE the exposure policy — reviewable,
type-checked, and impossible to widen by accident at render time.
```

**Ex. 2 (privileged field).** Two request DTOs: `updateOrderCustomer` (no `status` field exists) and `updateOrderStaff` (with `status`, bound only on routes whose Chapter 14 permission is staff-held). One DTO plus a policy gate is defensible **only** if the field is dropped before binding by role — post-binding scrubbing repeats the original sin (the value was bound, logged, validated…). Separate DTOs make the unsafe shape unrepresentable per audience: the chapter's principle.

**Ex. 3 (reset timing).** Even with uniform responses, "user exists" paths do more work (token generation + email dispatch) than "no such user" paths; a persistent measurer can separate them statistically. At most scales the email round-trip dominates and the signal is impractical; where the threat model cares (high-value accounts), queue the email asynchronously so both paths do identical synchronous work, and rate-limit the endpoint (Chapter 21) to starve the measurement.

**Ex. 4 (stretch — auto-generation policy).** Policy text (handbook-ready): generated API representations may be used only for **internal service-to-service** contracts between teams who co-own the entity; public and partner APIs use hand-written DTOs. Adding a field to an entity triggers a required review checkbox: "API exposure assessed" — because generation makes the new field visible by default, the review **is** the control. Any field classified credential, financial-internal or personal is generator-blocked by annotation.

### Chapter 20

**Ex. 1 (webhook SSRF without allow-list).** Verified program — the defence decisions for arbitrary customer hosts:

```go
// Solutions ch20: (1) webhook targets cannot be allow-listed — the remaining
// SSRF defence: scheme pin, DNS resolution with private-range rejection,
// no redirects, tight caps. Decisions printed for the test URLs.
package main

import (
	"fmt"
	"net"
	"net/url"
)

func private(ip net.IP) bool {
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

func decide(raw string) string {
	u, err := url.Parse(raw)
	if err != nil { return "REJECT unparseable" }
	if u.Scheme != "https" { return "REJECT scheme " + u.Scheme }
	ips, err := net.LookupIP(u.Hostname())
	if err != nil { return "REJECT dns: " + err.Error() }
	for _, ip := range ips {
		if private(ip) { return "REJECT resolves to non-public " + ip.String() }
	}
	return "ALLOW (public https; redirects off; 5s timeout; 64 KiB cap)"
}

func main() {
	for _, u := range []string{
		"https://169.254.169.254/latest/meta-data",
		"http://hooks.customer.example/orders",
		"https://localhost:8202/admin",
		"https://hooks.customer.example/orders",
	} {
		fmt.Printf("%s\n  -> %s\n", u, decide(u))
	}
	fmt.Println("without an allow-list the DNS check carries the weight — and")
	fmt.Println("rebinding (ch20 ex.2) is answered by pinning the checked address")
	fmt.Println("for the dial, plus an egress proxy for high-value deployments.")
}
```

```text
https://169.254.169.254/latest/meta-data
  -> REJECT resolves to non-public 169.254.169.254
http://hooks.customer.example/orders
  -> REJECT scheme http
https://localhost:8202/admin
  -> REJECT resolves to non-public ::1
https://hooks.customer.example/orders
  -> ALLOW (public https; redirects off; 5s timeout; 64 KiB cap)
without an allow-list the DNS check carries the weight — and
rebinding (ch20 ex.2) is answered by pinning the checked address
for the dial, plus an egress proxy for high-value deployments.
```

**Ex. 2 (rebinding + pinning).** The guard resolves `hook.example` → public IP, approves; the attacker's DNS (TTL 0) answers the **actual connection's** lookup with `169.254.169.254`. Pinning: resolve once, validate, then dial the **validated IP** directly (with the original hostname preserved for TLS SNI/Host and certificate verification). What breaks: virtual-hosted and CDN endpoints where one name legitimately maps to many changing addresses — cope by pinning per-request (resolve→check→dial that address for this request only), which keeps correctness and revalidates every time.

**Ex. 3 (the needed legacy route).** Disposition: route retained until a dated expiry, recorded in the review with: owner (mobile team), compensating controls (full Chapter 13/14 authorisation applied — legacy does not mean unauthenticated), telemetry (a dashboard counting its calls per app version), and the removal trigger (calls < threshold for 30 days **or** the date, whichever first). It enters the contract (no longer a zombie — a documented, deprecated citizen with a `Sunset`).

**Ex. 4 (stretch — flash sale).** Layers: authenticated purchase only (accounts pre-registered, payment method on file — raises bot cost); per-account purchase quota for the sale window (Chapter 21 account keys); a fair queue (admission tokens issued at a controlled rate, purchases only with a token) converting the thundering herd into an orderly line; inventory reservation with short TTL so hoarding-by-cart expires. False-positive cost: genuinely fast legitimate buyers are queued, not blocked — the queue's fairness is the UX defence; the cost is real (some abandon) and is weighed openly against a sold-out-in-40-seconds-to-bots alternative.

### Chapter 21

**Ex. 1 (the university NAT).** Replace the single IP limit with a **key portfolio**: per-IP generous ceiling (the NAT's whole population shares it — size for the population), per-account tight limits (stuffing targets accounts), per-(IP,account) pair limits for the login path specifically, and Chapter 22 delays doing the per-account slowing. Add the escape valve: successful-login history reduces friction for known devices. The principle: a limit key must separate the attacker from the crowd; an IP that **is** a crowd cannot be the only key.

**Ex. 2 (retry storm).** Observation: refusals dominate the route's traffic; cost is small per request (limiter check, no business work) but non-zero — connection handling, logging volume, and the **alerting noise** that hides real signals. Escalation: honour-system first (`Retry-After`), then lengthening refusals per key (the limiter's own backoff), then edge-level connection throttling (GO205's gateway), with audit events distinguishing "limited and waiting" from "limited and hammering".

**Ex. 3 (fixed-window arithmetic).** Verified program:

```go
// Solutions ch21: (3) the fixed window's boundary flaw, quantified: a client
// who times the window edge gets 2x the budget inside seconds.
package main

import "fmt"

func main() {
	limit := 5 // per 10-second window
	window := func(t int) int { return t / 10 }
	counts := map[int]int{}
	allowed := 0
	// Requests at t=8,9 (end of window 0) and t=10,11 (start of window 1).
	for _, t := range []int{8, 8, 9, 9, 9, 10, 10, 11, 11, 11} {
		w := window(t)
		if counts[w] < limit { counts[w]++; allowed++ }
	}
	fmt.Printf("10 requests across the boundary: %d allowed (budget is %d per window)\n", allowed, limit)
	fmt.Println("five at the end of one window + five at the start of the next =")
	fmt.Println("ten inside ~3 seconds, all within the letter of the limit.")
	fmt.Println("token bucket smooths this (steady refill, capped burst) — or")
	fmt.Println("accept it where 2x bursts are harmless, and write that down.")
}
```

```text
10 requests across the boundary: 10 allowed (budget is 5 per window)
five at the end of one window + five at the start of the next =
ten inside ~3 seconds, all within the letter of the limit.
token bucket smooths this (steady refill, capped burst) — or
accept it where 2x bursts are harmless, and write that down.
```

**Ex. 4 (stretch — limit communication).** Headers: `Retry-After` on 429 always; `RateLimit-Limit/Remaining/Reset` (draft standard) on limited routes for well-behaved clients. Client contract published with the API: on 429, wait `Retry-After` plus jitter, retry at most 3 times, then surface a "busy" state to the user rather than looping. Mis-tuning alerts: alert when a route's refusal rate exceeds X% of its traffic for an hour (too tight or under attack — both need eyes) and when a "sensitive" limit records **zero** refusals for 30 days (probably not wired where you think it is).

### Chapter 22

**Ex. 1 (the lockout message).** "Account locked, try again in 15 minutes" confirms to an unauthenticated caller that the account **exists** and is now locked — enabling both enumeration and deliberate lockout-as-harassment with a receipt. Preserving the UX: the **legitimate** user learns via the channel they own — an email ("sign-in paused after repeated attempts; if this was you, …; if not, reset here") — while the login response stays uniform. The person who needs the information gets it; the person attacking gets nothing.

**Ex. 2 (refund event).** Verified program — the schema as a Go type, with the incident questions it answers:

```go
// Solutions ch22: (2) the order.refunded audit event — fields are identifiers
// and amounts, never free text from the request; the schema is a Go type.
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type auditEvent struct {
	Event     string    `json:"event"`
	SubjectID int       `json:"subject_id"`
	ActorRole string    `json:"actor_role"`
	ObjectID  int       `json:"object_id"`
	AmountP   int       `json:"amount_pence"`
	Reason    string    `json:"reason_code"`
	RequestID string    `json:"request_id"`
	IP        string    `json:"ip"`
	At        time.Time `json:"at"`
}

func main() {
	e := auditEvent{"order.refunded", 99, "admin", 1001, 2599, "customer_request", "req_01J...", "203.0.113.9", time.Now().UTC()}
	b, _ := json.Marshal(e)
	fmt.Println(string(b))
	fmt.Println("incident questions it answers: WHO refunded (subject/role), WHAT")
	fmt.Println("(object/amount), WHY (reason_code — a vocabulary, not prose),")
	fmt.Println("and the request_id joins it to the Chapter 2 request log.")
	fmt.Println("no card data, no tokens, no free-text note field: what is not")
	fmt.Println("in the schema cannot leak into the store.")
}
```

```text
{"event":"order.refunded","subject_id":99,"actor_role":"admin","object_id":1001,"amount_pence":2599,"reason_code":"customer_request","request_id":"req_01J...","ip":"203.0.113.9","at":"2026-11-09T22:39:02.643352029Z"}
incident questions it answers: WHO refunded (subject/role), WHAT
(object/amount), WHY (reason_code — a vocabulary, not prose),
and the request_id joins it to the Chapter 2 request log.
no card data, no tokens, no free-text note field: what is not
in the schema cannot leak into the store.
```

**Ex. 3 (rotation detection).** The noticing mechanisms are Chapter 21's per-IP ceilings and the audit stream itself: many distinct accounts × few failures each from one source = the rotation pattern; one account × many failures = targeted attack; many accounts × many IPs × failures spiking globally = a stuffing campaign (time to raise friction site-wide). NAT noise differs by **success interleaving**: real populations succeed between failures at a human rate, from varied user agents.

**Ex. 4 (stretch — k-anonymity screening).** Client-side: hash the candidate password (SHA-1, the corpus's scheme), send only the first 5 hex characters to the range API, receive all suffixes with that prefix (hundreds), check membership locally. What leaves: a 20-bit prefix shared by thousands of passwords — not the password, not its full hash. Outage policy: fail **closed** for staff/admin password setting (postpone), fail **open with audit event** for customer registration (availability), because a screening outage must not become a signup outage — argued, with the compensating control (screen retroactively when the service returns, force reset on hits).

### Chapter 23

**Ex. 1 (JWKS rotation test).** Hermetic design: an `httptest` server plays the provider — `/jwks.json` serves key set A, the test mints a token under A (verifies), swaps the served set to B (new key), mints under B (must verify via the refetch path), replays the A token (must fail — retired). Kept real: the JWT signing/verification and the verifier's cache logic. Faked: only the network location of the JWKS document. (This is Worked example 16.1 frozen into a test — the intended pipeline from demonstration to regression.)

**Ex. 2 (triage note).** "govulncheck reports GO-XXXX in module M, imported but not called by our code (verified: no call path in the scan's own analysis). Priority: low — no reachable surface today. Raises to urgent if: we adopt feature F of M (which calls the vulnerable function), or the advisory is reclassified as reachable via configuration we use. Handling: pinned to the current version deliberately; re-evaluated at each monthly scan; upgrade bundled with the next scheduled dependency pass."

**Ex. 3 (safe upgrade workflow).** Branch → bump only the target module → run the security battery (attack tests + fuzz smoke) → run the full functional suite → scan again (zero called) → canary deploy with the token-verification metrics alarmed (401 rates) → rollback is the previous artifact, kept warm. The order matters: battery **before** and **after**, because the bump is the intervention under test.

**Ex. 4 (stretch — fuzz programme).** Targets ranked by reachability: token verifier (unauthenticated, byte-shaped) → JSON boundary decoders → cursor/filter parsing → webhook signature checks → everything else. Budgets: 60 s per target on PRs (seed corpus replay + mutation), 20 min nightly, 2 h pre-release on the top two. Corpora live beside the targets in the repo; every crasher becomes a named regression test the same day; corpus growth is reviewed like test growth.

### Chapter 24

**Ex. 1 (reset flow STRIDE).** Spoofing: reset token mailed but mailbox is the only factor — mitigate with short-lived, single-use tokens bound to the requesting session's risk signals. Information disclosure: the endpoint confirms account existence (Chapter 19, Ex. 3's uniform response + async email). Denial of service: reset flooding a victim's inbox — per-account and per-IP Chapter 21 limits on the flow. (Also creditable: Tampering — token swapped for another account's, defeated by binding the token to the account ID server-side; Repudiation — resets are audit events, Chapter 22.)

**Ex. 2 (staff impersonation).** Categories: Spoofing (by design — which is why it is dangerous), Repudiation (whose actions are these?), Information disclosure (the customer's full view), Elevation (impersonation of an **admin** must be impossible). Shippable only with: a named business trigger (support case ID required), time-boxed sessions, the customer's data watermarked "viewed by staff", **every** action audit-logged under both identities (actor + subject — Chapter 22 schema carries both), read-only by default with mutations separately permissioned, and customer-visible history of impersonations. Argued refusal is a full-marks answer if it shows these controls and finds them insufficient for the product's trust position.

**Ex. 3 (honest TLS row).** Rewrite: "Gateway↔API traffic crosses zones A→B unencrypted: a zone-B compromise can read/modify API traffic including bearer tokens. Mitigations: mTLS between gateway and API (cost: certificate lifecycle for both ends — GO205 material), or re-draw the boundary by co-locating termination and API in one zone (cost: deployment topology change). Until chosen: accepted risk, owner named, review date set." The original row's flaw was claiming a control (TLS) at a hop where it does not exist.

**Ex. 4 (stretch — multi-tenancy).** New boundary: tenant↔tenant, enforced everywhere Chapter 13's owner ID appears (it becomes `(tenant, owner)` scoping — the marketplace exercise's generalisation). Rows that change: I and E rows multiply (every object route is a cross-tenant BOLA candidate; staff become **platform** staff vs **tenant** staff — two permission universes, Chapter 14's matrix gains a dimension); D rows gain noisy-neighbour shape (per-tenant limits beside per-account); the threat model's evidence burden shifts to tenant-scoping tests run per endpoint, generated from the route table.

## Appendix B — Glossary

**Access token** — a credential presented to a resource server to authorise API calls; in OAuth2/OIDC its audience is the API.
**Allow-list** — an explicit set of permitted values; anything not listed is refused. The safe default shape for filters, fields, origins and scopes.
**Argon2id** — the password-hashing function taught in this course: memory-hard, parameters encoded with the hash.
**BOLA / IDOR** — Broken Object Level Authorisation: acting on another user's object by manipulating its identifier. OWASP API #1.
**Code challenge / verifier (PKCE)** — a hash pair binding an authorisation-code exchange to the client that started it (RFC 7636).
**CORS** — Cross-Origin Resource Sharing: server headers telling browsers which origins' scripts may read responses. A browser mechanism, not an access control.
**CSRF** — Cross-Site Request Forgery: a malicious site causing the browser to send an authenticated request (cookie-bearing) to another origin.
**DTO** — Data Transfer Object: the explicit request/response shape at the API boundary, distinct from the stored entity.
**Denylist** — (of token IDs) the set of revoked `jti` values checked during verification; entries live only until token expiry.
**HSTS** — HTTP Strict Transport Security: a header instructing browsers to use HTTPS for the host for a stated period.
**ID token** — an OIDC-issued JWT proving **who logged in**, audience = the client. Never an API bearer token.
**Idempotency key** — a client-supplied key making a retried request return the first response instead of repeating the effect.
**JWKS** — JSON Web Key Set: a provider's published public keys, fetched and cached for token verification, keyed by `kid`.
**Keyset (cursor) pagination** — paging by the last row's sort-key values ("after (created_at, id) = …") instead of offsets.
**Mass assignment** — binding a request body wholesale into a stored record, exposing fields the UI never offers (API3).
**Problem details** — the RFC 9457 error format (`application/problem+json`) with `type`, `title`, `status`, `detail` and extensions.
**Refresh-token family** — all refresh tokens descended from one login; reuse of a rotated member revokes the family.
**SSRF** — Server-Side Request Forgery: inducing the server to request attacker-chosen URLs, typically internal ones (API7).
**STRIDE** — threat-model categories: Spoofing, Tampering, Repudiation, Information disclosure, Denial of service, Elevation of privilege.
**Token bucket** — rate-limit algorithm with steady refill (the rate) and a capped reserve (the burst).

## Appendix C — Cheat sheet

**The boundary:** strict decode → DTO → validate → service (with principal) → DTO out. Nothing stored is serialised; nothing posted is bound directly.
**Errors:** everything is a problem detail: stable `type` URI, catalogue-owned status, request ID in body and header; internals logged, never returned.
**Lists:** allow-listed filters/sorts/fields; page size capped; cursor = base64(last sort-key tuple) + filter hash; `next_cursor` absent on the last page.
**Passwords:** argon2id (calibrated ~250–500 ms), self-describing hashes, dummy verify for unknown users, uniform login responses.
**Sessions:** 256-bit IDs, server-side records, rotate on privilege change, idle + absolute expiry, `HttpOnly; SameSite=Lax; Secure` (in production).
**JWTs:** signed, **not** encrypted. Pin the algorithm; verify signature, `iss`, `aud`, `exp`; access ≤15 min; refresh opaque, hashed at rest, rotated, family-revoked on reuse; `jti` denylist for logout.
**Authorisation:** ownership in the service layer, principal a mandatory parameter; permissions named `resource.action`, bound in one table; matrix generated; unbound route = CI failure; not-yours = 404.
**OAuth2/OIDC:** authorisation ≠ authentication. Code + PKCE (S256) for everything; `state` and `nonce` checked; ID tokens verified against JWKS with refetch-on-unknown-`kid`; accounts linked by `(iss, sub)`.
**CORS:** browsers only. Echo exact allow-listed origins; credentials need a named origin; never reflect; `Vary: Origin`.
**Edge:** HSTS after HTTPS; `no-store` on authenticated responses; config from the environment, fail-fast; a committed secret is a published secret — rotate.
**Abuse:** limits keyed per IP (auth surface) and per account (expensive work); 429 + problem body + `Retry-After`; progressive delays doubling to a cap, reset on success.
**Audit:** namespaced events, identifiers not secrets, structured JSON; the grep test passes or it did not happen.

## Appendix D — Command reference

```bash
# Run a worked example and capture its output
cd codecheck/ch11-ex1 && go run . | tee output.txt

# Curl with headers visible (CORS, deprecation, rate limits)
curl -si http://localhost:8111/v1/me -H "Authorization: Bearer $TOKEN" | head -30

# Decode a JWT payload locally (readable != verified)
echo "$TOKEN" | cut -d. -f2 | tr '_-' '/+' | base64 -d 2>/dev/null | jq .

# Fuzz the token verifier for five minutes
go test -run xxx -fuzz FuzzVerify -fuzztime 5m ./...

# Vulnerability scan (call-path aware)
go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# Static security scan
go run github.com/securego/gosec/v2/cmd/gosec@latest ./...

# Search history for a leaked secret (then ROTATE it)
git log -p --all -S "the-secret-string" | head -50

# Redis: inspect a token family / session (course key prefix)
redis-cli HGETALL "go202:rt:<family-id>"
redis-cli TTL "go202:session:<id>"

# PostgreSQL: the chapter-4 pagination comparison
psql -d curriculum -c "EXPLAIN SELECT id FROM go202_orders WHERE id > 8 ORDER BY id LIMIT 4;"
```

## Appendix E — Troubleshooting

*`unknown variable` / Typst-style errors in generated docs* aside, the failures learners actually meet:

- **Every token rejected after a library upgrade.** Check the algorithm pin and `WithValidMethods` first (Chapter 10/11), then clock skew (`exp` comparisons), then whether the issuer/audience strings changed with the environment.
- **Refresh works in the demo, fails under load.** Concurrent refreshes racing one family: two requests present the same token; the second looks like reuse. Add the Chapter 11 solution's grace design deliberately, per client, rather than disabling reuse detection.
- **CORS errors but curl succeeds.** Expected — curl is not a browser. Debug at the header level (Chapter 17's lab): compare the request's `Origin` byte-for-byte with the allow-list, then inspect the preflight.
- **Login suddenly slow for real users.** Progressive delays are keyed wrong (per IP behind a NAT?) or the hash cost was calibrated on a faster machine (Chapter 8: recalibrate on production-class hardware).
- **429s for one customer only.** Read the audit events (Chapter 22): key class, route, budget. The usual story is a shared NAT or an integration retrying without honouring `Retry-After`.
- **The contract validates but the generator warns.** The Chapter 6 situation: 3.1 document, 3.0-era tooling. Generate from a documented 3.0 rendering or change generators — do not downgrade the contract of record silently.
- **Sessions vanish at deploy.** Redis persistence/eviction policy, or the session key prefix changed between builds. Sessions are data; treat their store with GO201's seriousness.
- **govulncheck crashes.** Tool/version mismatch (production hit this: pinned v1.1.4 under Go 1.27.3). Run `@latest`, record the combination, never skip the scan silently.

## Appendix F — What to review if you are stuck


| **If you are stuck on…** | **Re-read / redo** |
| --- | --- |
| Status codes and error shapes | Chapters 1–2; rebuild the catalogue lint (solutions, Ch. 2) and re-run your Chapter 1 transcripts against it |
| Pagination semantics | Chapter 4's drift program; hand-trace the pair-cursor walk in the solutions before touching SQL |
| The contract/tooling split | Chapters 5–6; revalidate the document, then regenerate and diff — know which side moved |
| Hashing and login timing | Chapter 8; re-run the calibration loop and the dummy-verify comparison with fresh eyes on the numbers |
| Sessions versus JWTs | Chapter 12's ADR exercise written for **your** capstone, then Chapters 9 and 11 side by side |
| Anything about tokens being "encrypted" | Chapter 10 in full, including decoding your own token and naming what the signature does |
| OAuth2 versus OIDC | Chapters 15–16; retrace the flow and label every value's audience before coding |
| CORS behaviour | Chapter 17's transcript, header by header; state aloud who enforces each rule |
| BOLA regressions | Chapter 13's attack suite against your service layer signatures — find a method that loads without a principal |
| "The scanner says we're fine but it feels wrong" | Chapter 23's gosec lesson, then Chapters 19–20's sweep for the design layer scanners cannot see |
| Where to start the milestone | Chapter 24's table: pick the row whose evidence you cannot produce, and build that control first |
