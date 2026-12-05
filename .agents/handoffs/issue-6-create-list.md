# Issue 6: REST create and list

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^TestCreateAndListTasksWithPagination$' -v ./internal/api` at `8084b5c`: the first POST returned stub 501 instead of 201; later response/filter/persistence assertions were not reached. RED approved. Developer implements only the approved POST and GET contract without changing tests; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests. Full invalid-input coverage is a later cycle.

## From / To
Senior to Developer for compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`api.New(service *task.Service) http.Handler` consumes only the Task SDK. See `docs/product.md` HTTP contract: POST `/api/v1/tasks` returns 201 `{"data":task}`; GET returns 200 `{"data":[...],"pagination":{"page":...,"perpage":...,"has_next":...,"count":...}}`, filtering, pagination defaults/limits and inclusive date bounds. No direct storage access inside API. PATCH/DELETE and invalid input are later cycles.

## Scenario
`TestCreateAndListTasksWithPagination`: use a real temporary Store and Task Service, real httptest HTTP server. POST multiple tasks with preserved whitespace/empty text and both completion states, including omitted completed=false; assert status, content type, full returned fields and ID/UTC timestamps. GET default, completion true/false/null and combined createdFrom/createdTo filter, pagination with total count and has_next, exclusion of a preexisting soft-deleted record, and response ordering. Verify same data after reopening Store/new handler. Choose deterministic timestamps through a preloaded valid snapshot when testing boundaries. No fake product capability.

## Prior state and compile evidence
Senior generated a placeholder with verified TestGen v0.1.0; it was not RED. Developer added `internal/api/handler.go` with compile-ready `api.New(*task.Service) http.Handler`; it returns a temporary explicit 501 response and contains no REST behavior. At that point no tests had changed.

Compile command: `go test -run '^$' ./...`. Exit 0; `internal/api` and all existing packages compiled, with tests not run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Test Agent RED evidence
Test Agent implemented `TestCreateAndListTasksWithPagination` in `internal/api/handler_test.go`. It uses a real temporary Store and HTTP server, preloads deterministic boundary timestamps plus a soft-deleted task, posts whitespace/empty/default-completion cases, and specifies assertions for response fields/timestamps, default and optional filters (including `completed=null`), inclusive date filtering, pagination/count/has-next/order, and persistence across Store reopen/new handler.

Focused command: `go test -count=1 -run '^TestCreateAndListTasksWithPagination$' -v ./internal/api`. Exit 1; the test was discovered and compiled, then the first POST returned 501 instead of the contract's 201. This is a behavioral failure from the temporary handler, not a compile or placeholder failure.

The test stops at that first status assertion, so response-field checks for created tasks and all subsequent GET filter, pagination, deleted-record exclusion and reopen assertions were not reached in this RED run. No product files were changed.

## Developer GREEN evidence
Developer replaced the temporary API stub with exact `/api/v1/tasks` GET and POST handling using only `task.Service`. POST preserves text as supplied, defaults omitted `completed` to false, and returns the created task in a JSON `data` envelope. GET parses completion and inclusive time filters plus page/perpage defaults and limits, delegates filtering/pagination to `Service.List`, and returns tasks with pagination metadata. Responses use JSON; method and input failures return JSON error envelopes. No test files were changed.

Focused command: `go test -count=1 -run '^TestCreateAndListTasksWithPagination$' -v ./internal/api`. Exit 0; the approved create/list test passed, including create timestamps and completion fields, filters, pagination, soft-delete exclusion, ordering, and persistence after reopening storage.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

## Test Agent independent GREEN evidence
Test Agent independently reran `go test -count=1 -run '^TestCreateAndListTasksWithPagination$' -v ./internal/api`: exit 0; the approved test passed without test or product edits.

Test Agent independently ran `go test -race -count=1 ./...`: exit 0. `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

PATCH, DELETE, OpenAPI and expanded invalid-input coverage remain separate work. The green result covers only the specified create/list scenarios and is not evidence for those other areas.
