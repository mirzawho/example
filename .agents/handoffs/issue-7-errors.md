# Issue 7: MCP validation and error reporting

## From / To
Senior to Test Agent, Senior review, Developer if needed, Test Agent independent GREEN.

## Scenario
`TestMCPValidatesToolInputAndReportsErrors`: official v1.9.0 MCP client over real Streamable HTTP and actual Task Service/Store. Exercise each tool with missing required arguments, wrong JSON types, negative/zero IDs, absent/deleted IDs, invalid date, reversed date range, negative page/perpage and perpage above 100. Accept MCP-standard protocol errors or tool results marked `isError`; never count a success-shaped response as error. Verify invalid mutations leave storage byte-for-byte unchanged. Check errors do not leak internal filesystem/JSON details by corrupting storage after server init and invoking create/list/edit/delete/completed; verify errors and corrupt bytes unchanged. Valid inputs remain successful; no fake transport.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds assertions and reports actual RED/pass; Senior independently verifies failures before any fix. Developer fixes only confirmed issues without modifying tests; independent GREEN and race suite follow. Error test should not assume all validation failures are JSON-RPC errors; SDK may return `isError` tool result as appropriate.
