# Issue 7: MCP validation and error reporting

## From / To
Senior to Test Agent, Senior review, Developer if needed, Test Agent independent GREEN.

## Scenario
`TestMCPValidatesToolInputAndReportsErrors`: official v1.9.0 MCP client over real Streamable HTTP and actual Task Service/Store. Exercise each tool with missing required arguments, wrong JSON types, negative/zero IDs, absent/deleted IDs, invalid date, reversed date range, negative page/perpage and perpage above 100. Accept MCP-standard protocol errors or tool results marked `isError`; never count a success-shaped response as error. Verify invalid mutations leave storage byte-for-byte unchanged. Check errors do not leak internal filesystem/JSON details by corrupting storage after server init and invoking create/list/edit/delete/completed; verify errors and corrupt bytes unchanged. Valid inputs remain successful; no fake transport.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds assertions and reports actual RED/pass; Senior independently verifies failures before any fix. Developer fixes only confirmed issues without modifying tests; independent GREEN and race suite follow. Error test should not assume all validation failures are JSON-RPC errors; SDK may return `isError` tool result as appropriate.

## Test Agent focused result
Implemented the validation/error scenario with the official Go SDK client and Streamable HTTP against a file-backed Task Service. The test exercises malformed and missing arguments, wrong JSON types, zero/negative and absent/deleted IDs, invalid/reversed dates, invalid pagination, and byte-for-byte nonmutation for invalid mutations. It then verifies valid create/list controls and corrupts storage after server initialization to check create/list/edit/delete/completion errors for internal-detail leaks and storage changes. The test accepts either SDK JSON-RPC protocol errors or MCP tool results marked `isError` and rejects success-shaped results.

Focused command: `go test ./internal/mcpapi -run '^TestMCPValidatesToolInputAndReportsErrors$' -count=1 -v`

Observed result: exit 0. The test was discovered and passed all 39 validation and corrupted-storage subtests; valid create/list controls also passed. No behavioral RED was observed for this scenario on the current implementation, so no developer fix is indicated by this focused run. No product code was changed. `gofmt` and `git diff --check` completed successfully.
