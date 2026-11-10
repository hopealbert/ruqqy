## Chapter 5 — OpenAPI 3.1: the contract as source of truth

**Objectives.** Read and write OpenAPI 3.1 documents; describe the capstone API completely, including errors and security schemes. **Time budget:** 2 hours — theory ≈45 minutes, worked example and lab ≈75 minutes.

### Theory

#### What the contract buys you

An OpenAPI document is a machine-readable description of your API: every path, operation, parameter, body schema and response. Once it exists and is **true**, four things become cheap: client generation, server generation (Chapter 6), documentation rendering, and drift detection (a CI check that the document and the running service agree — Chapter 20 uses the same document as the route inventory). Without it, every one of those is maintained by hand, twice, and diverges silently.

The discipline that makes it work is **one source of truth**. Either the contract is generated from the code (code-first, with the document as a build artifact) or the code is generated from the contract (contract-first). This course works contract-first for the capstone's public surface, because the contract must survive into GO203's restructure unchanged — it is the thing clients depend on while everything behind it is rebuilt.

#### Anatomy

The document has five working parts. `info` names and versions the API. `paths` maps each URL pattern to its operations (get/post/…), each with parameters, a request body, and **every** response — successes and errors alike. `components` holds the reusable pieces: `schemas` (data shapes), `parameters`, `responses`, and `securitySchemes`. `$ref` points at components instead of repeating them — the error envelope, the pagination parameters and the page shapes are each defined exactly once, which is how a document with fifty operations stays consistent. `security` declares which schemes apply, globally or per operation.

Schemas are JSON Schema (2020-12 dialect in 3.1): types, `required`, `additionalProperties: false` on write shapes (the mass-assignment theme returns in Chapter 19 — the contract can forbid extra fields before any code runs), numeric bounds, enums, and formats. Write schemas as **contracts**, not as descriptions of your database: the `Problem` schema below is Chapter 2's envelope, declared once and referenced by every error response in the API.

#### Describing the boring parts is the point

Contracts usually fail by omission in the same three places: error responses (declared as an afterthought or not at all), pagination parameters (named differently on every endpoint), and authentication (a `securitySchemes` block that exists but no operation actually applies). This course's rule: if a client can observe it, the contract declares it — including that `GET /products` is public while everything under `/orders` requires the bearer scheme, expressed by overriding `security` on that one operation.

### Worked example 5.1 — the capstone contract, validated

This is the contract for the capstone's core surface — products, orders, and the shared components every later chapter extends. Read it as the chapter's central text; the lab asks you to write the rest of the API in the same style.

```text
openapi: 3.1.0
info:
  title: E-commerce Order System API
  version: 1.0.0
  description: Capstone API contract for GO202 (products, orders, users).
servers:
  - url: http://localhost:8080/v1
security:
  - bearerAuth: []
paths:
  /products:
    get:
      operationId: listProducts
      security: []   # public catalogue
      parameters:
        - $ref: '#/components/parameters/CursorParam'
        - $ref: '#/components/parameters/LimitParam'
        - name: category
          in: query
          schema: { type: string }
      responses:
        '200':
          description: A page of products.
          content:
            application/json:
              schema: { $ref: '#/components/schemas/ProductPage' }
        '400': { $ref: '#/components/responses/Problem' }
  /orders:
    get:
      operationId: listOrders
      parameters:
        - $ref: '#/components/parameters/CursorParam'
        - $ref: '#/components/parameters/LimitParam'
      responses:
        '200':
          description: A page of the caller's orders.
          content:
            application/json:
              schema: { $ref: '#/components/schemas/OrderPage' }
        '401': { $ref: '#/components/responses/Problem' }
    post:
      operationId: createOrder
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/CreateOrder' }
      responses:
        '201':
          description: Order created.
          headers:
            Location: { schema: { type: string } }
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Order' }
        '401': { $ref: '#/components/responses/Problem' }
        '422': { $ref: '#/components/responses/Problem' }
  /orders/{orderId}:
    get:
      operationId: getOrder
      parameters:
        - name: orderId
          in: path
          required: true
          schema: { type: integer, format: int64 }
      responses:
        '200':
          description: The order, if the caller may see it.
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Order' }
        '401': { $ref: '#/components/responses/Problem' }
        '404': { $ref: '#/components/responses/Problem' }
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
  parameters:
    CursorParam:
      name: cursor
      in: query
      description: Opaque keyset cursor from a previous page.
      schema: { type: string }
    LimitParam:
      name: limit
      in: query
      schema: { type: integer, minimum: 1, maximum: 100, default: 20 }
  responses:
    Problem:
      description: RFC 9457 problem details — the only error shape this API returns.
      content:
        application/problem+json:
          schema: { $ref: '#/components/schemas/Problem' }
  schemas:
    Problem:
      type: object
      required: [type, title, status, code]
      properties:
        type:   { type: string }
        title:  { type: string }
        status: { type: integer }
        detail: { type: string }
        code:   { type: string }
        instance: { type: string }
    Product:
      type: object
      required: [id, name, category, price_pence]
      properties:
        id: { type: integer, format: int64 }
        name: { type: string }
        category: { type: string }
        price_pence: { type: integer, minimum: 0 }
    ProductPage:
      type: object
      required: [data]
      properties:
        data: { type: array, items: { $ref: '#/components/schemas/Product' } }
        next_cursor: { type: string, description: 'Absent when no further page exists.' }
    Order:
      type: object
      required: [id, customer_id, total_pence, status]
      properties:
        id: { type: integer, format: int64 }
        customer_id: { type: integer, format: int64 }
        total_pence: { type: integer, minimum: 0 }
        status: { type: string, enum: [placed, paid, shipped, cancelled] }
    OrderPage:
      type: object
      required: [data]
      properties:
        data: { type: array, items: { $ref: '#/components/schemas/Order' } }
        next_cursor: { type: string, description: 'Absent when no further page exists.' }
    CreateOrder:
      type: object
      required: [items]
      additionalProperties: false
      properties:
        items:
          type: array
          minItems: 1
          items:
            type: object
            required: [product_id, qty]
            additionalProperties: false
            properties:
              product_id: { type: integer, format: int64 }
              qty: { type: integer, minimum: 1, maximum: 99 }
```

One deliberate choice needs explaining before the validation output makes sense. The page schemas declare `next_cursor` as a plain optional string ("absent when no further page exists") rather than the JSON-Schema form `type: [string, "null"]`. The array form is legal OpenAPI 3.1 — and the current Go validator used below rejects it (`unsupported 'type' value "null"`), as do several other tools in the ecosystem. Contracts live in an ecosystem, not in a specification vacuum: when two legal spellings exist, choose the one your toolchain validates. The pack's rule is to **say so in the document** (the `description` on the field) rather than let the choice look accidental.

Validation and inventory, with the `kin-openapi` library (the same parser the generation and validation tooling in Chapter 6 builds on):

```go
// Chapter 5, worked example 1: load and validate the capstone's
// OpenAPI 3.1 contract with kin-openapi, and inventory its surface.
package main

import (
	"context"
	"fmt"
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
)

func main() {
	doc, err := new(openapi3.Loader).LoadFromFile("openapi.yaml")
	if err != nil {
		panic(err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		panic(err)
	}
	fmt.Println("contract loads and validates: OK")
	fmt.Println("title:", doc.Info.Title, "| openapi:", doc.OpenAPI)

	var paths []string
	for p := range doc.Paths.Map() {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		pi := doc.Paths.Find(p)
		var ops []string
		if pi.Get != nil {
			ops = append(ops, "GET")
		}
		if pi.Post != nil {
			ops = append(ops, "POST")
		}
		fmt.Printf("path %-16s operations: %v\n", p, ops)
	}
	fmt.Println("security schemes:", keys(doc.Components.SecuritySchemes))
	fmt.Println("shared schemas:", keys(doc.Components.Schemas))
}

func keys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
```

```text
contract loads and validates: OK
title: E-commerce Order System API | openapi: 3.1.0
path /orders          operations: [GET POST]
path /orders/{orderId} operations: [GET]
path /products        operations: [GET]
security schemes: [bearerAuth]
shared schemas: [CreateOrder Order OrderPage Problem Product ProductPage]
```

`doc.Validate` checks the document against the OpenAPI schema **and** resolves every `$ref` — a contract that loads but does not validate is a contract with dangling pointers, and it will fail inside a generator at the worst possible moment.

### Guided lab — author the full contract

1. Starting from Worked example 5.1, extend `openapi.yaml` to the whole public API from your Chapter 1 inventory: carts, cart items, users (registration and profile), and the login operation. Login responses carry the token shape from Chapter 11's design; you are declaring it now and implementing it in Week 2.
2. Every operation declares its error responses by `$ref` to the shared `Problem` response. **Checkpoint:** a text search finds no inline error schema anywhere in the document.


> ***Guided lab.***
>
> One Problem schema, referenced everywhere. Duplicated error shapes in a contract are how inconsistent envelopes get standardised by accident.


3. Apply security precisely: global bearer requirement; `security: []` overrides on the public operations only (product reads, registration, login).
4. Add the pagination parameters and page schemas for carts exactly as for orders — by reference, not by copy.
5. Validate with the Chapter 5 checker (adapt it to print every path and operation), and fix what it finds. Commit the document and the checker run's output.

**Deliverable:** `openapi.yaml` covering products, orders and users, validating cleanly.

### Practice exercises

1. **(core)** Add a `PATCH /orders/{orderId}` operation that changes only `status`, with a request schema that forbids every other field. Which two schema keywords do the forbidding?
2. **(core)** A teammate proposes documenting a **fifth** response on `createOrder`: `200` "or maybe this, from the old behaviour". Write the review comment you leave on the pull request.
3. **(core)** Declare an `Idempotency-Key` header parameter as a reusable component and apply it to `createOrder`. Where in the document does the **semantics** of the key belong, if anywhere?
4. **(stretch)** Your API needs a second representation of `Order` for staff, including two internal fields. Model it: two schemas, one schema with optional fields, or content negotiation? Defend the choice in terms of what a client generator produces from each.

### Common errors and pitfalls

- **Documenting only the happy path.** A contract without error responses teaches client generators that errors have no shape — and their users discover yours at runtime.
- *Copy-pasting schemas instead of `$ref`.* The copies diverge within a month; the generator happily produces three slightly different `Problem` types.
- *Versioning the document's `info.version` and calling it API versioning.** Document version ≠ API version. The API's versioning strategy is Chapter 12's subject; the contract **declares* it (in the path) rather than replacing it.
- **Writing schemas that mirror tables.** The contract outlives the schema design by years. Model the client's world: pence as integers, statuses as enums, internal columns absent.

### Session summary


> ***Key points.***
>
> 
> - The OpenAPI document is the single source of truth for the public surface; everything else is generated from it or checked against it.
> - `components` + `$ref` keep errors, pagination and security defined exactly once.
> - Declare what clients can observe: error responses, pagination parameters, per-operation security.
> - Choose the spellings your toolchain validates, and record deliberate choices in the document itself.
> 


### Recommended videos

- **OpenAPI Best Practices: operationId, Tags, Enums, Pagination** — NativeShip, ≈6 min — https://www.youtube.com/watch?v=vPVIMnVclqA — Watch for `operationId` treated as a stable name (0:37), honest pagination description (3:33), and spec linting (4:19) — the habits that keep a contract trustworthy as it grows.
