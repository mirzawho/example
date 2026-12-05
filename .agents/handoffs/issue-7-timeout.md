# Issue 7: idle MCP session timeout

## From / To
Senior to Developer for testable surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
Official SDK v1.9.0 `StreamableHTTPOptions.SessionTimeout` zero leaves idle sessions indefinitely; production `mcpapi.New` must use 30 minutes. Provide a small internal-package exported testable factory `NewWithSessionTimeout(*task.Service, time.Duration) http.Handler`; `New` delegates using `DefaultSessionTimeout = 30*time.Minute`. Positive short test timeout is passed unchanged to SDK, not a mock timer. Document that SSE alone is not activity; SDK resets on client requests. No new CLI config is required.

`TestIdleMCPSessionsExpireWhileActiveSessionsPersist`: actual Streamable HTTP and official clients; configure short timeout (e.g. 300ms with generous bounded deadlines). Establish two independent sessions and verify active one survives beyond timeout through periodic successful official protocol calls, while the other sends no requests until past timeout and is then rejected as expired; ensure no periodic probes reset the idle session. Use bounded synchronization and deadline margins to reduce scheduling flakiness; don't sleep for production timeout. Verify the default constant is exactly 30 minutes and the real SDK path is used. Cleanup both sessions/server. Timeout behavior should be checked as session closure, not just tool error. Explain real-time limitations.

## State and next action
Senior generated scaffold with verified TestGen v0.1.0; this is not RED. Developer adds only compile-ready `DefaultSessionTimeout` and `NewWithSessionTimeout` that currently delegates to existing `New` without enforcing timeout, no tests changed; Test Agent fills assertions and records behavioral RED. Senior verifies before Developer connects SDK SessionTimeout. Independent focused repeated race checks and full race suite after GREEN.

## Developer compile-surface evidence
Added exported `DefaultSessionTimeout = 30 * time.Minute` and `NewWithSessionTimeout(*task.Service, time.Duration) http.Handler`. As scoped for this preparation step, the constructor delegates to `New` and ignores the duration; it does not yet configure SDK session expiry. Tests were not changed. The official SDK v1.9.0 `mcp/streamable.go` documents `StreamableHTTPOptions.SessionTimeout` and states that zero leaves idle sessions open indefinitely.

Compile command: `go test -run '^$' ./...`

Result: PASS for all packages; no tests were run. Next, Test Agent adds the short-timeout behavioral scenario and records RED before the implementation cycle.
