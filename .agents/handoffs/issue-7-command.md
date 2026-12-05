# Issue 7: real executable MCP wiring

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^Test(CommandStartsServerAndReportsConfigurationErrors|CommandServesMCPAndPersistsTasksAcrossRestart)$' -v ./internal/server` at `d65e789`: real command returns 501 on `/mcp`, and official client initialize fails Not Implemented. Tool/restart checks have not run. The old 501 expectation was explicitly corrected for the new transport. RED approved. Developer wires `mcpapi.New` as MCP factory in `cmd/example` without changing tests or shared server.go; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Scenario and approved test update
`TestCommandServesMCPAndPersistsTasksAcrossRestart` builds and launches actual command against temporary data/loopback, uses official v1.9.0 client with Streamable HTTP at `/mcp`, initializes, lists and calls catalog and all five task tools with valid inputs, verifies returned data and delete tombstone. Stops and reaps writer, starts fresh process on same data, verifies persistence through official client. MCP errors and schemas were tested separately; REST/MCP cross-interface full integration is Issue #8. Bound startup and cleanup; note reserve/release port bind race if used.

Issue #5's legacy command test expects bare GET `/mcp` 501 because the handler was missing. Issue #7 intentionally replaces that placeholder with the real MCP transport. Senior authorizes Test Agent to replace only this obsolete assertion with a check consistent with the SDK's real transport (do not claim a bare GET is protocol initialization), while preserving REST, unknown-route and config checks. New official-client scenario must demonstrate RED before wiring.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; not RED. Test Agent implements assertions and specifically approved legacy expectation update; records actual RED; Senior verifies before Developer wires `mcpapi.New` in `cmd/example` without modifying shared server.go or tests. Independent GREEN and race suite follow.

## Developer GREEN evidence
Wired `mcpapi.New` as the executable's MCP factory in `cmd/example`; left the shared server router and tests unchanged.

Focused command: `go test ./internal/server -run '^(TestCommandStartsServerAndReportsConfigurationErrors|TestCommandServesMCPAndPersistsTasksAcrossRestart)$' -count=1 -v`

Result: PASS. Configuration behavior remained correct; the real command accepted official MCP Streamable HTTP initialization, served all task tools, and retained task mutations across process restart.

Full command: `go test -race -count=1 ./...`

Result: PASS for `internal/api`, `internal/mcpapi`, `internal/server`, `internal/storage`, and `internal/task`; `cmd/example` and `internal/domain` have no test files.

Tests were preserved. No additional limitation observed in this wiring cycle.

## Independent Test Agent GREEN verification
At `7ff1bb3` (`Wire MCP into executable startup`), I made no test or product changes. Both commands passed.

Focused command: `go test -count=1 -run '^(TestCommandStartsServerAndReportsConfigurationErrors|TestCommandServesMCPAndPersistsTasksAcrossRestart)$' -v ./internal/server`

```text
TestCommandStartsServerAndReportsConfigurationErrors: PASS
TestCommandServesMCPAndPersistsTasksAcrossRestart: PASS
ok  github.com/mirzawho/example/internal/server  1.749s
```

Full command: `go test -race -count=1 ./...`

```text
?    github.com/mirzawho/example/cmd/example       [no test files]
ok   github.com/mirzawho/example/internal/api      1.629s
?    github.com/mirzawho/example/internal/domain   [no test files]
ok   github.com/mirzawho/example/internal/mcpapi   1.648s
ok   github.com/mirzawho/example/internal/server  3.982s
ok   github.com/mirzawho/example/internal/storage  4.546s
ok   github.com/mirzawho/example/internal/task     5.900s
```

The focused executable configuration, MCP client, and restart checks passed; the complete race-enabled Go suite passed.

## Test Agent RED evidence
Implemented the executable test by building and launching the real `cmd/example` binary, connecting with official Go SDK v1.9.0 `mcp.Client` and `StreamableClientTransport` at `/mcp`, checking the six-tool inventory and catalog descriptions, calling create/list/edit/completion/delete, then stopping and restarting the command on the same data file. It checks that delete returns a tombstone, the restarted MCP client sees an empty live list, and storage retains the tombstone. No product code was changed.

Applied only the Senior-approved legacy expectation update in `TestCommandStartsServerAndReportsConfigurationErrors`: bare `GET /mcp` now expects 400, matching the Streamable HTTP SDK's real stateful transport response when GET lacks the required `Accept: text/event-stream`; a bare GET is not protocol initialization. Existing REST, unknown-route and configuration assertions were preserved.

Focused command: `go test ./internal/server -run '^(TestCommandStartsServerAndReportsConfigurationErrors|TestCommandServesMCPAndPersistsTasksAcrossRestart)$' -count=1 -v`

The test files compiled and the command binary built. Actual failures:

```text
TestCommandStartsServerAndReportsConfigurationErrors:
  GET /mcp status = 501, want 400
TestCommandServesMCPAndPersistsTasksAcrossRestart:
  connect official client to executable MCP endpoint: calling "initialize": sending "initialize": Not Implemented
FAIL github.com/mirzawho/example/internal/server
```

This is behavioral RED: the executable still passes a nil MCP factory and serves the 501 placeholder. The official-client test stops at initialization, so discovery, task tool calls, process restart, and persistence assertions are not reached. The only test-contract adjustment is the approved bare-GET expectation above. `gofmt` and `git diff --check` completed successfully.
