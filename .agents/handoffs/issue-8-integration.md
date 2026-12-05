# Issue 8: executable REST/MCP integration

## From / To
Senior to Test Agent, Senior review; Developer only for demonstrated defects; independent Test Agent verification after a fix.

## Scenarios and scope
`TestRESTAndMCPSharePersistedTaskLifecycle`: build and run the actual `cmd/example` executable with temp JSON path and loopback port, use real REST HTTP and official Go MCP SDK v1.9.0 client with Streamable HTTP. Initialize and verify all six tool names/catalog and call each. Create via REST then inspect/edit/complete/list/delete via MCP; create and edit or complete via MCP then observe and mutate via REST. Check filters (inclusive times, completed) and pagination/count/has_next in both interfaces on shared state, soft deletion hidden from lists and retained with timestamp in actual JSON. Check representative invalid REST/MCP input errors without unintended writes. Stop/reap first process, start a fresh executable on same file and verify both interfaces see expected live and tombstone state and IDs continue. No in-memory/fake handler in this test.

`TestRESTAndMCPConcurrentOperationsRemainConsistent`: build the actual executable with `go build -race`, launch against one temp JSON store, perform a bounded number of concurrent task creates via both real REST and official MCP client(s); collect all errors, verify unique IDs and final matching counts/list on both interfaces and persisted file. Stop/reap subprocess and check its stderr/exit evidence for race detector diagnostics. State explicitly if race instrumentation is unavailable on environment rather than claim it ran. No multi-process simultaneous writers or crash durability claim.

Both tests use bounded readiness/deadline and cleanup of child processes and client sessions. Avoid fixed ports; record any reserve/release bind race. Keep test assertions focused on integration, relying on existing detailed unit/protocol tests for exhaustive input permutations.

## State and next action
Senior generated two placeholders with verified TestGen v0.1.0; placeholders are not RED. Test Agent implements assertions and runs focused tests. If an integration scenario passes initially, report the actual GREEN; do not manufacture RED. If failure is a real product defect, Senior independently verifies before Developer fixes without weakening tests. Test Agent independently reruns after fixes; Senior and separate reviewer inspect final evidence.

## Test Agent execution evidence

Implemented both scaffolded integration tests using the real `cmd/example` executable. The lifecycle test builds and launches the binary with a temporary JSON path and released loopback port, connects using the official MCP Go SDK client over `/mcp`, verifies all six advertised tools and catalog descriptions, and exercises REST-to-MCP and MCP-to-REST creation/mutation. It checks inclusive created-time bounds, completed filters, two-page pagination and metadata in both interfaces, a representative invalid REST body and missing-task MCP mutation without changed list count, soft deletion hidden from both lists and retained with `deletedAt` in the actual JSON snapshot, and restart persistence. After restarting the executable on the same file, both interfaces observe the live tasks; REST and MCP cannot mutate the tombstone, and a new REST task receives ID 5.

The concurrency test builds the child with `go build -race`, connects 12 official MCP sessions, and issues 12 REST and 12 MCP creates concurrently. It checks every operation result, the unique sequential ID set, matching REST/MCP list contents and pagination, persisted snapshot count and `nextId`, and child stderr for `DATA RACE` diagnostics. It stops and reaps each child; readiness uses an 8-second bound and HTTP requests have bounded timeouts. The temporary-port reserve/release pattern has the known small bind race; it avoids a fixed port.

Focused command:

```text
go test -race ./internal/integration -run '^(TestRESTAndMCPSharePersistedTaskLifecycle|TestRESTAndMCPConcurrentOperationsRemainConsistent)$' -count=1 -v
```

Result: PASS. Both tests passed. The normal executable lifecycle and process restart completed; the race-instrumented executable started, completed all 24 concurrent creates, retained consistent lists and snapshot state, and emitted no `DATA RACE` diagnostic. Race instrumentation was available and ran successfully. No product files were changed. This is actual GREEN evidence; no artificial RED is claimed.

## Senior independent review and handoff
Senior independently reviewed the test at `b80c21d` and ran `go test -race -count=1 -run '^(TestRESTAndMCPSharePersistedTaskLifecycle|TestRESTAndMCPConcurrentOperationsRemainConsistent)$' -v ./internal/integration`: both passed. Senior then ran `go test -race -count=1 ./...`, `go vet ./...` and `go build -o /tmp/example-issue8-check ./cmd/example`: all exited 0. No implementation change or artificial RED was needed. Independent code review and coordinator PR/check workflow remain before Issue #8 closes; no push or merge by Senior.

Limits: a small loopback port reserve/release race remains; restart is normal sequential process termination, not a power-loss test. Concurrent tests use one process/shared Store, not simultaneous writers in multiple processes. The tests sample errors rather than exhaustively testing every failure mode; command subprocesses are stopped by the test and race diagnostics are checked on stderr.

## Independent review corrections
Review identified that the MCP edit overwrote the REST-edited value before the test proved MCP could observe it, and that cleanup did not fail when a child had already exited unexpectedly. Senior authorized Test Agent to correct the test in `0b3a5ee`: an official `list_tasks` call now checks the same ID, REST-edited text, incomplete status and nil CompletedAt before the later MCP edit; child cleanup reports an unexpected prior exit with status and stderr, while planned termination remains distinguishable and repeat cleanup is safe. `TestChildProcessReportsUnexpectedExit` exercises the diagnostic with a child exiting status 23 and a stderr marker.

Senior independently ran `go test -race -count=1 -run '^(TestRESTAndMCPSharePersistedTaskLifecycle|TestRESTAndMCPConcurrentOperationsRemainConsistent|TestChildProcessReportsUnexpectedExit)$' -v ./internal/integration` and `go test -race -count=1 ./...` after that correction; both exited 0. No product code was changed. Independent reviewer recheck and PR/check workflow remain.

## Senior review correction and verification

Added an MCP `list_tasks` tool call after the REST `PATCH` and before the next MCP `edit_task`. The test verifies that the same MCP-created task is visible with text `edited through REST`, `completed=false`, and `CompletedAt=nil` before MCP changes it again.

Hardened subprocess shutdown: if the executable is already finished before test-initiated `Kill`, the test reports its exit result and captured stderr. If `Kill` wins, the resulting child exit is treated as intentional; a race where the child exits before `Kill` succeeds is reported. Repeated cleanup after a successful test-initiated stop is idempotent and does not create a false failure. `TestChildProcessReportsUnexpectedExit` launches a helper child that writes a stderr marker and exits with status 23, then verifies that the unexpected-exit diagnostic includes both the exit status and stderr. The lifecycle test also explicitly stops and later reaches cleanup again, exercising repeated cleanup.

Focused race command:

```text
go test -race ./internal/integration -run '^(TestRESTAndMCPSharePersistedTaskLifecycle|TestRESTAndMCPConcurrentOperationsRemainConsistent|TestChildProcessReportsUnexpectedExit)$' -count=1 -v
```

Result: PASS. Both executable integration tests passed; the helper-exit assertion also passed with status 23 and stderr evidence.

Full race suite:

```text
go test -race -count=1 ./...
```

Result: PASS. `internal/api`, `internal/integration`, `internal/mcpapi`, `internal/server`, `internal/storage`, and `internal/task` passed; `cmd/example` and `internal/domain` have no test files. No product files were changed.
