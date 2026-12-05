# Issue 6: OpenAPI contract

## Senior review and GREEN handoff
Senior independently ran `go test ./internal/api -run '^TestOpenAPIDocumentsRESTContract$' -count=1 -v` at `97981af`: test compiled and was discovered, then failed because `docs/openapi.json` is absent; schema assertions were not reached. RED approved. Developer authors the OpenAPI 3.0.3 document matching the real handler and contract without modifying tests, runs focused test and `go test -race -count=1 ./...`, records results and commits. Then Test Agent independently reruns unchanged tests. Full OpenAPI specification validation requires a real validator and is separate from these targeted tests.

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`docs/openapi.json` is a valid OpenAPI 3.0.3 document describing the actual REST contract in `docs/product.md`: all five methods/paths, path IDs, filter/page query types and defaults, date accepted patterns, JSON request required/optional fields and strict additional-properties behavior, Task/data/pagination/error schemas and response statuses 201/200/400/404/405/500 where applicable. `completed=null` query means no filter. Do not claim GET-by-ID exists. Avoid inventing endpoints or security schemes.

`TestOpenAPIDocumentsRESTContract` parses the JSON document using standard Go tools, asserts version, paths/methods, request/response references and key pagination/schema properties and status coverage. Where feasible assert example real HTTP responses correspond to documented JSON shape and status. Missing document is genuine unmet documentation behavior; compilation or placeholder failure is not RED. No new dependency solely for test unless justified.

## State and next action
Senior generated scaffold with verified TestGen v0.1.0; this is not RED. Test Agent implements assertions and reports actual RED. Senior independently verifies before Developer authors OpenAPI document. Preserve tests; Test Agent independently reruns focused and race suite. Any validation limitation must be reported honestly; document is not automatically a proof of all runtime behavior.

## Test Agent RED evidence
Implemented the standard-library JSON contract assertions in `internal/api/handler_test.go`; no product code or OpenAPI document was added at that stage. The test is discovered and compiles. Command:

```text
go test ./internal/api -run '^TestOpenAPIDocumentsRESTContract$' -count=1 -v
```

Observed result:

```text
=== RUN   TestOpenAPIDocumentsRESTContract
    handler_test.go:658: read OpenAPI document: open ../../docs/openapi.json: no such file or directory
--- FAIL: TestOpenAPIDocumentsRESTContract (0.00s)
FAIL
FAIL github.com/mirzawho/example/internal/api 0.347s
FAIL
```

This is the expected missing-document behavior RED, not a compile or placeholder failure. Since the document is absent, assertions about its version, endpoints, schemas, and response statuses were not reached and remain unverified until implementation. `gofmt` and `git diff --check` completed successfully.

## Developer GREEN evidence
Developer added `docs/openapi.json` as an OpenAPI 3.0.3 description of the implemented REST routes: GET/POST on the collection, PATCH/DELETE on a task, and PATCH on task completion. It documents positive path IDs, filter and pagination parameters, both accepted date formats, the `completed=null` query behavior, strict JSON request fields, task and pagination schemas, JSON error envelopes, and the implemented success/error status codes. No tests were changed.

Focused command: `go test ./internal/api -run '^TestOpenAPIDocumentsRESTContract$' -count=1 -v`. Exit 0; all approved document structure and contract assertions passed.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

Limitation: this verifies JSON parsing and the approved structural/contract assertions, not the document with a separate full OpenAPI 3.0.3 validator. Test Agent independently reruns focused and race commands next.

## Independent Test Agent GREEN verification
At `85f13a5` (`Document REST contract in OpenAPI`), I made no test or product changes. Both commands passed:

Focused command: `go test ./internal/api -run '^TestOpenAPIDocumentsRESTContract$' -count=1 -v`

```text
=== RUN   TestOpenAPIDocumentsRESTContract
--- PASS: TestOpenAPIDocumentsRESTContract (0.00s)
PASS
ok  github.com/mirzawho/example/internal/api  0.283s
```

Race suite: `go test -race -count=1 ./...`

```text
?    github.com/mirzawho/example/cmd/example       [no test files]
ok   github.com/mirzawho/example/internal/api      1.513s
?    github.com/mirzawho/example/internal/domain   [no test files]
ok   github.com/mirzawho/example/internal/server   3.107s
ok   github.com/mirzawho/example/internal/storage  4.533s
ok   github.com/mirzawho/example/internal/task     5.765s
```

The focused contract test and full race-enabled Go suite passed. The separate full OpenAPI validator limitation above still applies.
