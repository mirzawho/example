# Issue 7: MCP transport and discovery

## Senior review and GREEN handoff
After SDK transitive checksum setup in `28fe084`, Senior independently ran `go test ./internal/mcpapi -run '^TestMCPClientDiscoversCatalogOverHTTP$' -count=1 -v` at `6d04fbc`; the official client failed initialize with Not Implemented from the 501 stub. Discovery and catalog assertions were not reached. RED approved. Developer implements only Streamable HTTP and catalog per contract without modifying tests; run focused and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests. Additional tools remain separate cycles.

## From / To
Senior to Developer for pinned SDK and compile-ready surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
Use official `github.com/modelcontextprotocol/go-sdk` stable release `v1.9.0` pinned in go.mod, Streamable HTTP and official client; see https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.0/docs/protocol.md and `docs/product.md`. `mcpapi.New(*task.Service) http.Handler` is the server factory. This cycle only requires standard initialize, tools/list and a real `catalog` tool with useful names/descriptions for tools actually available. The final Issue requires all six tools, but later cycles add the remaining five. No fake product transport.

## Scenario
`TestMCPClientDiscoversCatalogOverHTTP`: real temp Store and Task Service, real httptest HTTP server exposing `/mcp`, official Go SDK client + StreamableClientTransport; initialize/connect succeeds and `tools/list` advertises catalog with useful nonempty description and object input schema. `tools/call` catalog returns successful MCP tool result with useful name/description for catalog, rather than a pretend HTTP endpoint. Reject protocol or tool errors; close session and server. Later tests cover complete final six-tool inventory.

## State and next action
Senior generated placeholder with verified TestGen v0.1.0; this is not RED. Developer pinned SDK v1.9.0 and added only compile-ready `New(*task.Service) http.Handler` with explicit 501; no MCP behavior or test changes.

Dependency command: `go get github.com/modelcontextprotocol/go-sdk@v1.9.0`. Go tooling downloaded the requested release and recorded its module checksums in `go.sum`. Since the compile-only stub does not import the SDK package yet, the module requirement is marked indirect until a behavior cycle uses it.

Compile command: `go test -run '^$' ./...`. Exit 0; `internal/mcpapi` and all project packages compiled with tests not run. This confirms compile readiness only, not behavioral RED or GREEN.

Next: Test Agent adds the official client assertions and records behavioral RED; Senior verifies before Developer implements minimum protocol behavior. Preserve tests; Test Agent independently reruns focused and race suite. The future MCP behavior must use the pinned official SDK; no fake transport is permitted.

## Test Agent RED evidence
Implemented the scaffold as an end-to-end test using the pinned official Go SDK v1.9.0 `mcp.Client` and `StreamableClientTransport`, connected to an `httptest.Server` exposing `mcpapi.New` at `/mcp`. The test connects, lists tools, checks the `catalog` description and object input schema, calls `catalog`, and requires a successful result containing useful catalog information. This follows the official SDK protocol documentation's `StreamableClientTransport` plus `Client.Connect` lifecycle. No product implementation or module files were changed.

The first focused run was blocked before test compilation by a missing `go.sum` entry for the SDK's transitive `github.com/google/jsonschema-go/jsonschema` dependency. I coordinated with Senior and did not edit `go.mod` or `go.sum`; Senior committed the dependency checksum fix at `28fe084`.

After that dependency fix, focused command `go test ./internal/mcpapi -run '^TestMCPClientDiscoversCatalogOverHTTP$' -count=1 -v` compiled and discovered the test, then produced this protocol-level RED:

```text
=== RUN   TestMCPClientDiscoversCatalogOverHTTP
    handler_test.go:41: connect official MCP client over Streamable HTTP: calling "initialize": sending "initialize": Not Implemented
--- FAIL: TestMCPClientDiscoversCatalogOverHTTP (0.03s)
FAIL
FAIL github.com/mirzawho/example/internal/mcpapi 0.975s
FAIL
```

The client reaches the `/mcp` handler, whose current stub returns HTTP 501; the official client's `initialize` request therefore fails. This is behavioral RED, not a placeholder or build failure. Since session initialization fails, `tools/list`, the catalog schema assertions, and `tools/call` assertions are not reached in this run and remain unverified until the MCP handler is implemented. `git diff -- go.mod go.sum` was empty after the dependency fix; `gofmt` and `git diff --check` completed successfully.

## Developer GREEN evidence
Developer replaced the 501 stub with the official SDK implementation: `mcp.NewServer`, a registered `catalog` tool using `mcp.AddTool` and an object input schema, and `mcp.NewStreamableHTTPHandler` serving the same server for HTTP sessions. The catalog result describes the catalog tool currently available. The dependency is now a direct requirement pinned to `github.com/modelcontextprotocol/go-sdk v1.9.0`; `go mod tidy` recorded the SDK's transitive module metadata. No tests were changed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPClientDiscoversCatalogOverHTTP$' -count=1 -v`. Exit 0; the official client connected over Streamable HTTP, discovered the catalog tool and object schema, and called it successfully with useful description text.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/api`, `internal/mcpapi`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

This cycle implements only discovery and catalog. The remaining five MCP tools and executable MCP wiring remain later work.

## Independent Test Agent GREEN verification
At `1a54b55` (`Implement MCP catalog over Streamable HTTP`), I made no test or product changes. Both commands passed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPClientDiscoversCatalogOverHTTP$' -count=1 -v`

```text
=== RUN   TestMCPClientDiscoversCatalogOverHTTP
--- PASS: TestMCPClientDiscoversCatalogOverHTTP (0.01s)
PASS
ok  github.com/mirzawho/example/internal/mcpapi  0.284s
```

Full command: `go test -race -count=1 ./...`

```text
?    github.com/mirzawho/example/cmd/example       [no test files]
ok   github.com/mirzawho/example/internal/api      1.509s
?    github.com/mirzawho/example/internal/domain   [no test files]
ok   github.com/mirzawho/example/internal/mcpapi   1.334s
ok   github.com/mirzawho/example/internal/server   2.869s
ok   github.com/mirzawho/example/internal/storage  4.446s
ok   github.com/mirzawho/example/internal/task     5.756s
```

The focused official-client discovery and catalog call passed, as did the full race-enabled Go suite. Remaining MCP tools and executable wiring are outside this cycle.
