# Issue 7: real executable MCP wiring

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Scenario and approved test update
`TestCommandServesMCPAndPersistsTasksAcrossRestart` builds and launches actual command against temporary data/loopback, uses official v1.9.0 client with Streamable HTTP at `/mcp`, initializes, lists and calls catalog and all five task tools with valid inputs, verifies returned data and delete tombstone. Stops and reaps writer, starts fresh process on same data, verifies persistence through official client. MCP errors and schemas were tested separately; REST/MCP cross-interface full integration is Issue #8. Bound startup and cleanup; note reserve/release port bind race if used.

Issue #5's legacy command test expects bare GET `/mcp` 501 because the handler was missing. Issue #7 intentionally replaces that placeholder with the real MCP transport. Senior authorizes Test Agent to replace only this obsolete assertion with a check consistent with the SDK's real transport (do not claim a bare GET is protocol initialization), while preserving REST, unknown-route and config checks. New official-client scenario must demonstrate RED before wiring.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; not RED. Test Agent implements assertions and specifically approved legacy expectation update; records actual RED; Senior verifies before Developer wires `mcpapi.New` in `cmd/example` without modifying shared server.go or tests. Independent GREEN and race suite follow.
