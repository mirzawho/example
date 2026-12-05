# Issue 6: REST command wiring and restart

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Scenario and approved test update
`TestCommandExposesRESTAndPreservesTasksAcrossRestart` builds and launches the actual executable against a temporary data file and loopback port, POSTs a task and edits it through the real REST routes, stops and reaps the process, restarts it against the same file, and GETs the saved task and pagination; `/mcp` remains 501. Bound readiness and process lifetimes, report the reserve/release port bind race if used. Verify errors and cleanup.

The Issue #5 command test explicitly expects `/api/v1/tasks` 501 because the REST handler did not exist. Issue #6 intentionally changes that contract. Senior authorizes Test Agent to change only that legacy expectation to 200 with appropriate empty-list assertion; preserve its startup, error and MCP 501 checks. This is a documented behavior change, not weakening a test to hide failure. New scaffold and revised test should both demonstrate RED before wiring.

## Prior state
Senior generated scaffold using verified TestGen v0.1.0; it was not RED. Command startup works, but `cmd/example` still constructs the server without an API factory, so API requests use the temporary 501 handler.

## Test Agent RED evidence
Test Agent implemented `TestCommandExposesRESTAndPreservesTasksAcrossRestart` plus `startCommandProcess`, request and JSON helpers in `internal/server/command_test.go`. It builds the executable, starts and reaps real child processes with bounded readiness, POSTs/edits a task, restarts against the same snapshot, and checks the task and pagination after restart.

As specifically approved by Senior, the existing `TestCommandStartsServerAndReportsConfigurationErrors` legacy assertion for `GET /api/v1/tasks` was changed from 501 to 200, with an empty default-list and pagination assertion added. Its existing `/mcp` 501, unknown-route 404, initialized storage, startup-error and corrupt-byte-preservation checks remain in place.

Focused command: `go test -count=1 -run '^Test(CommandStartsServerAndReportsConfigurationErrors|CommandExposesRESTAndPreservesTasksAcrossRestart)$' -v ./internal/server`. Exit 1; both tests were discovered, built the executable and reached HTTP responses. The legacy test received 501 (with `text/plain` body) instead of 200 JSON for `/api/v1/tasks`; its later preserved startup/MCP/error checks produced no additional failures. The new executable test received 501 instead of 201 for its first POST. These are behavioral failures because the executable has not wired the REST handler, not compile or placeholder failures.

The new test stops at the first POST, so subsequent edit, restart and persisted GET assertions were not reached. No product files were changed.

Senior independently reviews this RED before `cmd/example` wires the already implemented API factory into the shared server. Preserve tests; Test Agent independently reruns focused and race suite afterward.
