## Chapter 6 — OpenAPI tooling: generation, validation, documentation

**Objectives.** Generate server scaffolding and types from the contract; validate behaviour against it; publish readable documentation. **Time budget:** 2 hours — theory ≈35 minutes, worked example and lab ≈85 minutes.

### Theory

#### Generation closes the loop

Chapter 5 made the contract true on paper. Generation makes it true in the compiler. `oapi-codegen` reads the document and emits: the model types (exactly the schemas in `components`), a server interface with one method per operation, and — in **strict** mode — request/response wrapper types that make a handler return only the responses the contract declares for that operation. A handler that tries to return an undeclared shape no longer compiles. That is the property worth having: drift between contract and code becomes a build error, not a production surprise.

Keep the generated file out of your editor and out of code review debate: it is a build artifact with a `DO NOT EDIT` header, regenerated in CI from the committed document. Hand-written code implements the generated interface; nothing hand-written ever edits the artifact.

#### An honest note on OpenAPI 3.1 tooling

This chapter was produced with `oapi-codegen` v2.4.1, and its real behaviour is part of the lesson. Run against this course's 3.1 document, the generator prints:

```text
WARNING: You are using an OpenAPI 3.1.x specification, which is not yet
supported by oapi-codegen and so some functionality may not be
available. Until oapi-codegen supports OpenAPI 3.1, it is recommended
to downgrade your spec to 3.0.x
```

The generated code for this contract is nonetheless correct and complete (the worked example implements and serves it). The professional lesson generalises: **pin your generator version, read its warnings, and verify the artifact compiles and serves** — and where a tool genuinely cannot handle a 3.1-only feature you need, the pragmatic routes are a 3.0.3 rendition of the document for generation, or a different generator. Pretending the warning is not there is the only wrong answer. You met the same ecosystem reality in Chapter 5 with the validator's `null` handling; contracts are written for the tools that consume them.

#### Validation and documentation

Generated binding already validates a surprising amount: path and query parameters are parsed into typed Go values, and a value that cannot satisfy its schema type is rejected before your handler runs (visible in the worked example's third request). Full request/response validation against the schemas — required fields, bounds, enums — comes from a validation middleware built on a parser such as `kin-openapi`, mounted in front of the generated handlers; the lab adds it. Documentation is the third output: render the same document with Swagger UI or Redoc for humans. Because it renders the **same file** the servers are generated from, the docs cannot quietly describe a different API — the failure mode of hand-written docs pages.

Drift discipline ties it together: CI regenerates from the committed document and fails if the tree changes, and Chapter 20 diffs the **running** route table against the document to catch endpoints that exist without being declared.

### Worked example 6.1 — strict server, generated and served

Generation, with this configuration (`cfg.yaml`):

```yaml
package: api
generate:
  models: true
  gin-server: true
  strict-server: true
output: api/api.gen.go
```

The implementation is ordinary Go against the generated interface — note that every return value is a type named after a **declared** response:

```go
// Chapter 6, worked example 1: the strict server generated from the
// contract, implemented and served. If a handler returns a shape the
// contract does not declare, the code does not compile — that is the
// point of contract-first generation.
package main

import (
	"context"
	"net/http"

	"codecheck/ch06ex1/api"

	"github.com/gin-gonic/gin"
)

type server struct{}

func (s server) ListProducts(ctx context.Context, req api.ListProductsRequestObject) (api.ListProductsResponseObject, error) {
	return api.ListProducts200JSONResponse{Data: []api.Product{
		{Id: 1, Name: "Palm Oil 500ml", Category: "oils", PricePence: 349},
	}}, nil
}

func (s server) ListOrders(ctx context.Context, req api.ListOrdersRequestObject) (api.ListOrdersResponseObject, error) {
	return api.ListOrders200JSONResponse{Data: []api.Order{}}, nil
}

func (s server) CreateOrder(ctx context.Context, req api.CreateOrderRequestObject) (api.CreateOrderResponseObject, error) {
	id := int64(1001)
	status := api.Placed
	return api.CreateOrder201JSONResponse{
		Headers: api.CreateOrder201ResponseHeaders{Location: "/v1/orders/1001"},
		Body:    api.Order{Id: id, CustomerId: 42, TotalPence: 349, Status: status},
	}, nil
}

func (s server) GetOrder(ctx context.Context, req api.GetOrderRequestObject) (api.GetOrderResponseObject, error) {
	status := api.Placed
	return api.GetOrder200JSONResponse{
		Id: req.OrderId, CustomerId: 42, TotalPence: 349, Status: status,
	}, nil
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	strict := api.NewStrictHandler(server{}, nil)
	api.RegisterHandlersWithOptions(r, strict, api.GinServerOptions{BaseURL: "/v1"})
	_ = http.ListenAndServe("127.0.0.1:8106", r)
}
```

And the traffic, against the generated server:

```text
$ GET /v1/products (served by the generated strict server)
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 09 Nov 2026 21:49:44 GMT
Content-Length: 80

{"data":[{"category":"oils","id":1,"name":"Palm Oil 500ml","price_pence":349}]}

$ POST /v1/orders
HTTP/1.1 201 Created
Content-Type: application/json
Location: /v1/orders/1001
Date: Mon, 09 Nov 2026 21:49:44 GMT
Content-Length: 65

{"customer_id":42,"id":1001,"status":"placed","total_pence":349}

$ GET /v1/orders/abc (path parameter fails contract type: generated binding rejects it)
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:49:44 GMT
Content-Length: 129

{"msg":"Invalid format for parameter orderId: error binding string parameter: strconv.ParseInt: parsing \"abc\": invalid syntax"}
```

The third response is the quiet triumph: `abc` is not an `int64`, so the generated binding rejects it with a 400 before application code runs. In the pre-contract service from GO106, that same request reached a handler and produced whatever the handler happened to do.

### Guided lab — serve the capstone from its contract

1. Add `cfg.yaml` to the capstone and generate into an `api` package. Commit the document and the configuration; treat `api.gen.go` as a build artifact (regenerate it in the build script; do not hand-edit).
2. Implement the strict interface for products and orders by delegating to the services you already have from Chapters 1–4. The compiler will find every response shape that disagrees with the contract; fix the **implementation or the contract**, consciously, one at a time.


> ***Guided lab.***
>
> Every compile error at this step is a place where code and contract disagreed. Count them. That count is the size of the drift you were carrying unknowingly.


3. Mount a documentation page (Swagger UI or Redoc) serving the same `openapi.yaml` at `/docs`, outside the `/v1` tree.
4. Write the drift check as a script: regenerate to a temporary file and `diff` against the committed artifact; non-empty diff fails the build.
5. Re-run the Chapter 4 drift test and the Chapter 2 envelope checks against the generated server; the contract migration must not have changed observable behaviour.

**Deliverable:** the capstone API served against its contract, docs page reachable, drift check scripted and passing.

### Practice exercises

1. **(core)** Add a new optional field to `Product` in the contract, regenerate, and list everything that changed. Now make a **required** field addition and compare. Which one breaks existing clients, and why does the generator make that visible?
2. **(core)** A generator upgrade changes the emitted code's formatting across the whole file. What is your review process for that pull request? Name the checks that make it safe to approve.
3. **(core)** The strict interface forces one method per operation. A teammate proposes skipping strict mode "to move faster". Write the two-paragraph case for keeping it, in terms of costs paid now versus costs paid later.
4. **(stretch)** Build a contract-testing harness: a test that starts the server, walks every GET operation in the document, and validates each live response against its declared schema with `kin-openapi`. What can this catch that generation cannot?

### Common errors and pitfalls

- **Editing the generated file.** Your change evaporates on the next regeneration, usually during someone else's urgent fix. Change the document or the implementation — never the artifact.
- **Committing the document but not regenerating.** The drift check exists because this is the single most common contract failure in real teams.
- **Treating the warning stream as noise.** The 3.1 warning in this chapter is benign **for this document** — because someone checked. Warnings you have not read are risks you have not priced.
- **Docs from a different source.** If the docs page renders anything other than the committed contract, it will lie eventually. One file, three consumers: generator, validator, renderer.

### Session summary


> ***Key points.***
>
> 
> - Strict-server generation turns contract drift into compile errors — the cheapest place drift can possibly surface.
> - Generated code is a build artifact: regenerated in CI, never edited, and a regeneration diff fails the build.
> - Toolchain honesty is a skill: pin versions, read warnings (OpenAPI 3.1 support is still maturing in Go tooling), verify the artifact serves.
> - Documentation renders the same committed document the code is generated from.
> 


### Recommended videos

- **OpenAPI Best Practices: operationId, Tags, Enums, Pagination** — NativeShip, ≈6 min — https://www.youtube.com/watch?v=vPVIMnVclqA — Revisit with generator eyes: the segment at 3:33 on what OpenAPI cannot describe explains exactly where generated code needs your judgement rather than your trust.
