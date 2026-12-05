# Issue 6: REST edit, completion and delete

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^TestEditCompleteAndDeleteTasksOverHTTP$' -v ./internal/api` at `d35c38f`: POST succeeds and the first PATCH gets 404 rather than 200; later mutation/persistence checks were not reached. RED approved. Developer implements only the approved PATCH/DELETE contract without changing tests; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests. Full invalid-input coverage is a later cycle.

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
See `docs/product.md` HTTP contract. `TestEditCompleteAndDeleteTasksOverHTTP` uses a real Task SDK/Store and HTTP server. Create a task through POST, PATCH `/api/v1/tasks/{id}` with text and optional completed, verify 200 envelope and preserved values/transition timestamps. PATCH `/api/v1/tasks/{id}/completed` true/false, verify status, timestamp and unchanged text. DELETE returns 200 deleted task with UTC DeletedAt, preserves all other fields; GET list excludes deleted task and count adjusts, repeat deletion returns 404. Inspect actual stored tombstone and reopen store/new handler, verifying deleted item stays hidden and retained. Check JSON content type. Full invalid input and process-level wiring follow separately.

## Prior state
Senior generated scaffold using verified TestGen v0.1.0; it was not RED. Test Agent has filled the scenario in `internal/api/handler_test.go` without changing product code. The API handler supports create/list but does not yet route mutation endpoints.

## Test Agent RED evidence
Focused command: `go test -count=1 -run '^TestEditCompleteAndDeleteTasksOverHTTP$' -v ./internal/api`. Exit 1; the test was discovered and compiled. The initial POST create succeeded, then `PATCH /api/v1/tasks/1` returned 404 instead of the contract's 200, which is a behavioral failure from the missing mutation route, not a compile or placeholder failure.

The focused run stopped at that first PATCH status assertion. Optional-completion preservation, `/completed` true/false transitions and timestamps, DELETE response/tombstone persistence, list exclusion, reopen, and repeated-delete 404 assertions are implemented but were not reached in this RED run. No product files were changed.

## Developer GREEN evidence
Developer added PATCH and DELETE routes for `/api/v1/tasks/{id}` and PATCH `/api/v1/tasks/{id}/completed`, delegating mutations only to `task.Service`. Text edits preserve other task fields, optional completion uses `Service.Edit`, completion-only changes use `Service.SetCompleted`, and DELETE returns the soft-deleted task from `Service.Delete`. Missing/deleted tasks map to JSON 404 responses; successful mutation responses use the JSON `data` envelope. No test files were changed.

Focused command: `go test -count=1 -run '^TestEditCompleteAndDeleteTasksOverHTTP$' -v ./internal/api`. Exit 0; the approved mutation test passed, including completion transition timestamps, tombstone fields, list exclusion, persistence after reopen and repeated-delete 404.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

Next: Test Agent independently reruns the unchanged focused mutation test and full race suite. Expanded invalid-input coverage remains a separate cycle.
