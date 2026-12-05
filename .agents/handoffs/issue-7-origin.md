# Issue 7: MCP Origin validation

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
For all MCP HTTP requests, no Origin is allowed for non-browser clients; a single valid Origin is allowed only if its scheme and host match the direct request TLS scheme and Host. Foreign origin, malformed, `null` and multiple Origin values are rejected with HTTP 403 before an MCP session is issued. Do not trust Forwarded or X-Forwarded-* headers; a proxy that changes scheme/host requires separate safe configuration and is not supported by this decision. Preserve SDK's existing localhost DNS rebinding protection.

`TestMCPValidatesBrowserOriginsBeforeSessionCreation`: use actual Streamable HTTP handler/Task Service and real HTTP initialize POST or official client transport configured with custom Origin. Check no-Origin and same-origin HTTP succeed and yield a real session; foreign, wrong scheme/port, malformed, null, and multiple Origin inputs yield 403 and no `Mcp-Session-Id`; spoofed forwarded headers do not make a foreign Origin acceptable. Include HTTPS same-origin using an httptest TLS server and appropriate trusted client. Do not count SDK's Accept/header validation as origin protection: each allowed control must successfully initialize. Close clients/sessions and preserve data.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds assertions and reports actual RED/pass; Senior verifies before Developer minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite. This does not claim reverse-proxy compatibility or authenticate callers.
