# Issue 7: MCP transport and discovery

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
