# Issue 6: REST invalid input and error mapping

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^TestRejectInvalidRESTInputAndMapErrors$' ./internal/api` at `f71621c`: null completed, unknown fields and trailing JSON were accepted and mutated storage, contrary to contract. Other documented validation and error cases passed as recorded below. RED approved. Developer corrects only confirmed validation defects without changing tests; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent, Senior RED review, Developer if needed, Test Agent independent GREEN.

## Scenario
`TestRejectInvalidRESTInputAndMapErrors` uses real Store, Task SDK and HTTP handler. Table-drive POST/PATCH bodies: malformed JSON, null/object mismatch, missing required text/completed, null fields, wrong types, unknown fields, trailing JSON; invalid path ID (nonnumeric, zero, negative, overflow); invalid query boolean/date/page/perpage, perpage >100 and reversed dates. Expect 400 JSON error. For valid but missing ID, PATCH/DELETE must return 404 JSON error; disallowed methods on known routes 405 JSON error. Ensure invalid requests do not change stored file bytes. Then corrupt snapshot and request valid GET/POST/PATCH/DELETE: 500 JSON error, no sensitive internal error details and file unchanged. Check response content type and valid error object. Route 404 for unrelated paths is separate from known-route method behavior. Limit cases to documented contract and report actual pass/failure, no artificial RED.

## Prior state
Senior generated scaffold with verified TestGen v0.1.0; it was not RED. Test Agent has filled `TestRejectInvalidRESTInputAndMapErrors` in `internal/api/handler_test.go` without changing product code.

## Test Agent execution evidence
Focused command: `go test -count=1 -run '^TestRejectInvalidRESTInputAndMapErrors$' -v ./internal/api`. Exit 1; the test was discovered and compiled, and the complete table plus corrupt-storage operations ran. The failure is behavioral, not a compile or placeholder failure.

Rejected requests that were incorrectly accepted and changed storage:
- POST with `completed:null`, an unknown field, or trailing JSON returned 201.
- PATCH with `completed:null`, an unknown field, or trailing JSON returned 200 and changed the task.
- PATCH `/completed` with an unknown field or trailing JSON returned 200 and changed completion state.

Other tested behavior passed: malformed/root-type/missing-required/wrong-type bodies; nonnumeric, zero, negative and overflow IDs; invalid boolean/date/page/perpage and reversed date filters; missing/deleted IDs map to JSON 404; known-route unsupported methods map to JSON 405; and valid GET/POST/PATCH/DELETE against corrupt storage map to generic JSON 500 responses without changing bytes or exposing the storage error text. Each invalid request was isolated by restoring the original valid snapshot before the next case.

No product files were changed during the RED run. Senior reviewed these concrete failures before implementation.

## Developer GREEN evidence
Developer added strict JSON body decoding for POST/PATCH requests: unknown fields are rejected, exactly one JSON value is required, and `optionalBool` distinguishes an omitted optional field from an explicit `null`. Required text/completion fields and all existing query/path checks continue to return JSON 400 without mutating storage. Storage failures remain generic JSON 500 responses without exposing internal details. No tests were changed.

Focused command: `go test -count=1 -run '^TestRejectInvalidRESTInputAndMapErrors$' -v ./internal/api`. Exit 0; all malformed, wrong-type, missing/null, unknown-field and trailing-value cases returned 400 without changing the snapshot; invalid IDs/queries, reversed dates, missing/deleted tasks, unsupported methods and corrupt-storage error mapping also passed.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

## Test Agent independent GREEN evidence
Test Agent independently reran `go test -count=1 -run '^TestRejectInvalidRESTInputAndMapErrors$' -v ./internal/api`: exit 0; the entire invalid-input/error-mapping test and all subtests passed without test or product edits.

Test Agent independently ran `go test -race -count=1 ./...`: exit 0. `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

The independent focused run again covered invalid JSON shapes and fields, IDs, queries, 404/405/400 mappings, storage 500 redaction, and unchanged snapshots/corrupt bytes. Other interface behavior remains outside this handoff.
