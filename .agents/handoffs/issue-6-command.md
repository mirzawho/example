# Issue 6: REST command wiring and restart

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Scenario and approved test update
`TestCommandExposesRESTAndPreservesTasksAcrossRestart` builds and launches the actual executable against a temporary data file and loopback port, POSTs a task and edits it through the real REST routes, stops and reaps the process, restarts it against the same file, and GETs the saved task and pagination; `/mcp` remains 501. Bound readiness and process lifetimes, report the reserve/release port bind race if used. Verify errors and cleanup.

The Issue #5 command test explicitly expects `/api/v1/tasks` 501 because the REST handler did not exist. Issue #6 intentionally changes that contract. Senior authorizes Test Agent to change only that legacy expectation to 200 with appropriate empty-list assertion; preserve its startup, error and MCP 501 checks. This is a documented behavior change, not weakening a test to hide failure. New scaffold and revised test should both demonstrate RED before wiring.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent implements assertions and the specifically approved legacy expectation update; report actual results, commit. Senior verifies RED before Developer wires `api.New` as the API factory in `cmd/example` (shared `server.go` must not be changed unless necessary); independent GREEN and race suite follow.
