# Issue 7: idle MCP session timeout

## Senior review and GREEN handoff
Senior independently ran `go test ./internal/mcpapi -run '^TestIdleMCPSessionsExpireWhileActiveSessionsPersist$' -count=1 -v` at `f9010a9`: idle session still returned successfully instead of `mcp.ErrSessionMissing`; active session calls succeeded. RED approved. Developer connects positive timeout to the real SDK, `New` using the 30-minute default, without changing tests. Run focused repeated test and full race suite, record results and commit; Test Agent independently reruns unchanged tests. Timing tests have bounded real-time scheduling limits.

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

## Test Agent RED evidence
Implemented the test with two independent official SDK v1.9.0 Streamable HTTP sessions, pinning the client protocol to `2025-11-25` per the SDK's own `TestStreamableSessionTimeout` guidance. The idle session receives no requests for three times the configured 600 ms timeout. A second session sends successful `tools/list` requests every 150 ms for four timeout intervals, then receives one more successful request. The test checks the idle session specifically returns `mcp.ErrSessionMissing`, the SDK signal that the server has closed the session. The production default is asserted to equal 30 minutes. No product implementation was changed.

Focused stability command: `go test ./internal/mcpapi -run '^TestIdleMCPSessionsExpireWhileActiveSessionsPersist$' -count=2 -v`

Both repetitions produced the same behavioral failure:

```text
idle session tools/list error = <nil>, want expired-session error session not found
--- FAIL: TestIdleMCPSessionsExpireWhileActiveSessionsPersist (about 2.5s)
```

The active session's periodic and final `tools/list` calls succeeded in both repetitions. Thus the failure is specifically that `NewWithSessionTimeout` currently leaves an idle session open; the assertion checks session closure rather than a tool-level error. Both runs completed within the test's bounded 8-second context. This is behavioral RED, not a compile or placeholder failure. `gofmt` and `git diff --check` completed successfully.
