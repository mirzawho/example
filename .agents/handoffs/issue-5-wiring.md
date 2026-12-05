# Issue 5: shared server wiring

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^Test(HandlersShareOneTaskServiceAndRouteCorrectly|ServerInitializationRejectsInvalidStorage)$' -v ./internal/server` at `02657fb`: both tests were discovered and failed because New returns its unimplemented error. Invalid-path error assertions alone cannot prove validation because the stub errors for all inputs; later route/shared-service assertions were not reached. RED approved. Developer implements only the approved wiring and initialization contract without changing tests; run focused and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Developer compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`server.New(dataPath string, apiFactory, mcpFactory func(*task.Service) http.Handler) (http.Handler,error)` creates and validates one actual storage and injects the same Task Service into both factories. See `docs/architecture.md` Issue #5 for exact routing, nil factory 501, startup errors, and limitations. No real REST/MCP implementation or fake marked as product capability.

## Scenarios
`TestHandlersShareOneTaskServiceAndRouteCorrectly`: use factories capturing service pointers and fake handlers. Start actual httptest server. Assert same nonnil service pointer; via API fake create a task and via MCP fake fetch it through same service, and vice versa as appropriate; verify `/api/v1`, `/api/v1/tasks` and `/mcp` route with original paths, unknown paths 404, and nil factories produce 501. Fakes are only test scaffolding and not protocol implementations.

`TestServerInitializationRejectsInvalidStorage`: empty data path, missing parent, corrupt existing file each return error; corrupt file bytes remain unchanged and no fake factory is called on failure. Verify valid missing file creates usable initialized storage. Avoid assumptions about process privileges.

## Current state
Senior generated placeholders with verified TestGen v0.1.0; they were not RED. Developer added only the compile-ready `server.New` signature with an explicit unimplemented error and no server behavior. Test Agent has now filled the two scaffolds in `internal/server/server_test.go` without changing product code.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/server`, `internal/storage`, and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Next action
## Test Agent RED evidence
Focused command: `go test -count=1 -run '^Test(HandlersShareOneTaskServiceAndRouteCorrectly|ServerInitializationRejectsInvalidStorage)$' -v ./internal/server`. Exit 1; both tests were discovered and ran, with no compile or placeholder failure.

`TestHandlersShareOneTaskServiceAndRouteCorrectly` stopped at `server.New` with `server wiring not implemented`. Therefore the shared-service identity, cross-handler task visibility, path preservation, exact routing, unknown-path 404 and nil-factory 501 assertions were not reached in this RED run.

`TestServerInitializationRejectsInvalidStorage` observed non-nil errors for empty path, missing parent and corrupt existing data; factory counters stayed zero and corrupt bytes remained unchanged. Those checks alone do not establish the failure reason because the current stub returns an error unconditionally. The valid missing-file case then failed with `server wiring not implemented`, demonstrating the missing behavior. No product files were changed.

## Developer GREEN evidence
Developer implemented `server.New` with one `storage.Store`, one shared `task.Service`, startup `Read` validation before invoking either factory, the API exact/prefix routes and exact `/mcp`, plus temporary 501 handlers for nil factories. Existing corrupt snapshot data is read and rejected without replacement; storage startup errors return before factory calls. No test file was changed.

Focused command: `go test -count=1 -run '^Test(HandlersShareOneTaskServiceAndRouteCorrectly|ServerInitializationRejectsInvalidStorage)$' -v ./internal/server`. Exit 0; both approved tests passed. During implementation, the first focused run exposed that `storage.Open` alone does not read an existing snapshot; adding `store.Read()` before service/factory initialization made corrupt snapshots fail startup as required.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `internal/domain` has no test files.

## Test Agent independent GREEN evidence
Test Agent independently reran `go test -count=1 -run '^Test(HandlersShareOneTaskServiceAndRouteCorrectly|ServerInitializationRejectsInvalidStorage)$' -v ./internal/server`: exit 0; both tests passed without modifying test or product files.

Test Agent independently ran `go test -race -count=1 ./...`: exit 0. `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `internal/domain` has no test files.

The focused checks again verified same-service injection and cross-handler visibility, route/path preservation, 404/501 behavior, invalid storage startup handling, preservation of corrupt bytes, factory call ordering, and successful use of a newly initialized store. CLI startup remains a separate cycle. Limitations: API and MCP are injected handlers or temporary 501 responses; this wiring does not implement either protocol, and storage synchronization remains scoped to the shared Store instance.
