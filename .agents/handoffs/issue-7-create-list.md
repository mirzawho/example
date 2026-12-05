# Issue 7: MCP create and list

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`create_task` requires string `text`, preserves it, optional boolean `completed` defaults false; `list_tasks` accepts optional `createdFrom`, `createdTo` (RFC3339 or date UTC midnight), `completed`, `page`, `perpage` with the same Core rules. Success outputs structured JSON objects: creation `{"data": task}`; listing `{"data":[...],"pagination":{"page":...,"perpage":...,"has_next":...,"count":...}}`. Exclude deleted records, boundaries inclusive. Use SDK `mcp.AddTool` and Task Service, not storage SDK. `tools/list` and catalog descriptions must include the newly registered tools.

`TestMCPCreateAndListTasksWithFilters` uses official v1.9.0 client over real Streamable HTTP and actual Task Service/temp Store. Check `tools/list` contains names and object input schemas including required text; call create twice with exact whitespace/empty text and omitted/true completion, assert output and fields; call list with completed true/false/null or omitted as supported and pagination, deterministic date-boundary fixtures including deleted records, and inspect persisted snapshot/reopen. Catalog must report the tools and descriptions. Explicit null filter means absent; validation and other tools separate cycles.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds official client assertions, records actual RED; Senior verifies before Developer minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite. No fake product capability.
