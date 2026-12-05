# Issue 7: MCP create and list

## Senior review and GREEN handoff
Senior independently ran `go test ./internal/mcpapi -run '^TestMCPCreateAndListTasksWithFilters$' -count=1 -v` at `94df4d6`: official client connected but discovery/catalog omitted create/list and calls returned unknown tool. Filter and persistence assertions could not establish behavior. RED approved. Developer implements only approved create/list tools and updates catalog without changing tests; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`create_task` requires string `text`, preserves it, optional boolean `completed` defaults false; `list_tasks` accepts optional `createdFrom`, `createdTo` (RFC3339 or date UTC midnight), `completed`, `page`, `perpage` with the same Core rules. Success outputs structured JSON objects: creation `{"data": task}`; listing `{"data":[...],"pagination":{"page":...,"perpage":...,"has_next":...,"count":...}}`. Exclude deleted records, boundaries inclusive. Use SDK `mcp.AddTool` and Task Service, not storage SDK. `tools/list` and catalog descriptions must include the newly registered tools.

`TestMCPCreateAndListTasksWithFilters` uses official v1.9.0 client over real Streamable HTTP and actual Task Service/temp Store. Check `tools/list` contains names and object input schemas including required text; call create twice with exact whitespace/empty text and omitted/true completion, assert output and fields; call list with completed true/false/null or omitted as supported and pagination, deterministic date-boundary fixtures including deleted records, and inspect persisted snapshot/reopen. Catalog must report the tools and descriptions. Explicit null filter means absent; validation and other tools separate cycles.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds official client assertions, records actual RED; Senior verifies before Developer minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite. No fake product capability.

## Developer GREEN evidence
Implemented `create_task` and `list_tasks` with the official SDK's typed `mcp.AddTool` handlers. Both call only the shared Task Service. Create preserves supplied text, defaults omitted `completed` to false, and returns the structured `data` envelope. List parses RFC3339 and `YYYY-MM-DD` bounds (UTC midnight for dates), delegates inclusive filtering and pagination to Core, and returns the structured data/pagination envelope. Tool failures return generic MCP tool errors without exposing storage details. `tools/list` and catalog now describe catalog, create_task, and list_tasks, the tools currently registered in this cycle. Tests were not changed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPCreateAndListTasksWithFilters$' -count=1 -v`

Result: PASS. The official MCP client verified advertised object schemas and required text, exact and empty text creation, default/explicit completion, timestamps, persistence after reopen, catalog descriptions, inclusive date bounds, true/false/null completion filters, and pagination.

Full command: `go test -race -count=1 ./...`

Result: PASS for `internal/api`, `internal/mcpapi`, `internal/server`, `internal/storage`, and `internal/task`; `cmd/example` and `internal/domain` have no test files.

Limitation: this handoff implements only the approved create/list cycle. Catalog lists the three tools registered so far; later MCP cycles add the remaining tools.

## Independent Test Agent GREEN verification
At `e4fa0e1` (`Implement MCP task creation and listing`), I made no test or product changes. Both commands passed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPCreateAndListTasksWithFilters$' -count=1 -v`

```text
TestMCPCreateAndListTasksWithFilters: PASS
  true filter and inclusive date bounds: PASS
  false filter: PASS
  null filter disables completion filter: PASS
  pagination first page and second page: PASS
ok  github.com/mirzawho/example/internal/mcpapi  0.388s
```

Full command: `go test -race -count=1 ./...`

```text
?    github.com/mirzawho/example/cmd/example       [no test files]
ok   github.com/mirzawho/example/internal/api      1.560s
?    github.com/mirzawho/example/internal/domain   [no test files]
ok   github.com/mirzawho/example/internal/mcpapi   1.462s
ok   github.com/mirzawho/example/internal/server   2.954s
ok   github.com/mirzawho/example/internal/storage  4.441s
ok   github.com/mirzawho/example/internal/task     5.796s
```

The focused official-client test passed its schema, create/default, persistence/reopen, catalog, date-boundary, filter and pagination assertions. The full race-enabled Go suite passed. Later MCP tools remain outside this cycle.

## Test Agent RED evidence
Implemented the test with the official Go SDK v1.9.0 client and `StreamableClientTransport` over a real `httptest.Server` backed by a temporary file Store and Task Service. It checks `tools/list` schemas and descriptions, exact text/empty-text creates and completion defaults, persistence after reopen, catalog descriptions, date-boundary and completion filters, and pagination. No product implementation was changed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPCreateAndListTasksWithFilters$' -count=1 -v`

The test compiled and was discovered. It connected over Streamable HTTP and produced these behavioral failures:

```text
tools/list did not advertise "create_task"
tools/list did not advertise "list_tasks"
call create_task: calling "tools/call": unknown tool "create_task"  (twice)
successful create_task results = 0, want 2
reopened snapshot has 4 tasks and next ID 5, want 6 tasks and next ID 7
catalog cannot describe undiscovered tool "create_task"
catalog cannot describe undiscovered tool "list_tasks"
call list_tasks: calling "tools/call": unknown tool "list_tasks"  (five filter/page scenarios)
FAIL github.com/mirzawho/example/internal/mcpapi
```

This is behavioral RED, not a compile or placeholder failure: the connected server only exposes `catalog` and the official client rejects calls to the absent tools. Because both tools are absent, successful create-result/schema assertions and list data, date-boundary, completion-filter, and pagination assertions are not reached; the reopened snapshot confirms no creates occurred. `gofmt` and `git diff --check` completed successfully.
