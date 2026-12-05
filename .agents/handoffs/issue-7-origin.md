# Issue 7: MCP Origin validation

## Senior review and GREEN handoff
Senior independently ran `go test ./internal/mcpapi -run '^TestMCPValidatesBrowserOriginsBeforeSessionCreation$' -count=1 -v` at `afe4a98`: no-Origin, same-origin HTTP and HTTPS initialize successfully; foreign, wrong scheme/port, malformed, null, multiple and spoofed proxy origins also initialized and received session IDs instead of 403. RED approved. Developer implements approved Origin validation before SDK handler, does not trust forwarded headers and preserves SDK host protection, without changing tests; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
For all MCP HTTP requests, no Origin is allowed for non-browser clients; a single valid Origin is allowed only if its scheme and host match the direct request TLS scheme and Host. Foreign origin, malformed, `null` and multiple Origin values are rejected with HTTP 403 before an MCP session is issued. Do not trust Forwarded or X-Forwarded-* headers; a proxy that changes scheme/host requires separate safe configuration and is not supported by this decision. Preserve SDK's existing localhost DNS rebinding protection.

`TestMCPValidatesBrowserOriginsBeforeSessionCreation`: use actual Streamable HTTP handler/Task Service and real HTTP initialize POST or official client transport configured with custom Origin. Check no-Origin and same-origin HTTP succeed and yield a real session; foreign, wrong scheme/port, malformed, null, and multiple Origin inputs yield 403 and no `Mcp-Session-Id`; spoofed forwarded headers do not make a foreign Origin acceptable. Include HTTPS same-origin using an httptest TLS server and appropriate trusted client. Do not count SDK's Accept/header validation as origin protection: each allowed control must successfully initialize. Close clients/sessions and preserve data.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds assertions and reports actual RED/pass; Senior verifies before Developer minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite. This does not claim reverse-proxy compatibility or authenticate callers.

## Developer GREEN evidence
Wrapped the official Streamable HTTP handler with direct-request Origin validation. Requests without Origin remain allowed. A single Origin is parsed and accepted only when it is a valid HTTP(S) serialized origin whose scheme matches the direct TLS state and whose host matches `Request.Host`; malformed values, `null`, multiple values, foreign scheme/host, path/query/fragment/userinfo forms, and comma-combined values are rejected with HTTP 403 before reaching the SDK. No forwarded headers are consulted. Valid requests continue to the SDK handler, retaining its localhost DNS-rebinding protection. Tests were not changed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPValidatesBrowserOriginsBeforeSessionCreation$' -count=1 -v`

Result: PASS for missing Origin, same-origin HTTP and HTTPS, foreign origin, wrong scheme/port, malformed and null Origin, multiple Origin values, and spoofed forwarded headers. Allowed cases initialized and received session IDs; denied cases returned 403 without session IDs.

Full command: `go test -race -count=1 ./...`

Result: PASS for `internal/api`, `internal/mcpapi`, `internal/server`, `internal/storage`, and `internal/task`; `cmd/example` and `internal/domain` have no test files.

Limitation: reverse-proxy deployments that change scheme or host are intentionally unsupported by this policy; forwarded headers are not trusted. Origin validation is not caller authentication.

## Test Agent RED evidence

Implemented `TestMCPValidatesBrowserOriginsBeforeSessionCreation` with raw, valid Streamable HTTP `initialize` POST requests against the actual task service. The test checks the response status and `Mcp-Session-Id`; it exercises no-Origin HTTP, same-origin HTTP, and trusted-client same-origin HTTPS controls, plus foreign, wrong-scheme, wrong-port, malformed, literal `null`, multiple Origin values, and foreign Origin with spoofed `Forwarded`/`X-Forwarded-*` headers.

Focused command:

```text
go test ./internal/mcpapi -run '^TestMCPValidatesBrowserOriginsBeforeSessionCreation$' -count=1 -v
```

The command compiled and executed the test, then failed on behavior (exit status 1). The three allowed controls passed: each returned HTTP 200 and a non-empty `Mcp-Session-Id`, including the TLS same-origin request. All seven denied cases failed both assertions: each returned HTTP 200 with a successful initialize response and a non-empty `Mcp-Session-Id`, instead of HTTP 403 before session creation. The spoofed proxy headers did not alter this outcome. This is a behavioral RED, not a compile or placeholder failure. No product code was changed.

## Test Agent independent GREEN verification

At commit `cebe4e2`, the approved Origin test and product implementation were unchanged. Both independent commands passed:

```text
go test -race ./internal/mcpapi -run '^TestMCPValidatesBrowserOriginsBeforeSessionCreation$' -count=1 -v
```

Result: PASS. The focused run passed the no-Origin HTTP, same-origin HTTP, and same-origin HTTPS controls, plus foreign, wrong-scheme, wrong-port, malformed, literal `null`, multiple Origin values, and spoofed proxy headers.

```text
go test -race -count=1 ./...
```

Result: PASS. `internal/api`, `internal/mcpapi`, `internal/server`, `internal/storage`, and `internal/task` passed; `cmd/example` and `internal/domain` have no test files. No tests or product files were edited during this independent run.
