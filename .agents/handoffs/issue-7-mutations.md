# Issue 7: MCP task mutation tools and full discovery

## Senior review and GREEN handoff
Senior independently ran `go test ./internal/mcpapi -run '^TestMCPDiscoversAndExecutesAllTaskMutations$' -count=1 -v` at `eb2b0af`: official client connected but discovery/catalog omitted the three mutation tools; calls returned unknown tool and the task remained live. RED approved. Developer implements approved tools and updates catalog without changing tests; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`edit_task` requires positive integer `id` and string `text`, optional boolean `completed`; `set_task_completed` requires positive `id` and boolean `completed`; `delete_task` requires positive `id`. Successful output `{"data": task}` is the actual Task SDK result. Deletion is soft, retained and hidden from list. Use official SDK schemas and Task Service only. Catalog and tools/list must enumerate all six required names with accurate, nonempty useful descriptions.

`TestMCPDiscoversAndExecutesAllTaskMutations`: real official v1.9.0 client/Streamable HTTP, actual Store/Service. Verify exact set of six tools, names/descriptions and object input schemas including required id/text/completed; invoke catalog and compare exact inventory/descriptions with tools/list. Via client call create_task, edit_task with and without completion, set_task_completed true/false, delete_task, inspect returned fields/timestamps; list_tasks hides deleted and Store/reopen preserves tombstone. No fake product transport. Separate invalid argument and process-level wiring cycles follow.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds assertions and reports actual RED; Senior verifies before Developer minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite. Catalog currently advertises only the first three tools and is not complete.

## Developer GREEN evidence
Added typed `edit_task`, `set_task_completed`, and `delete_task` handlers with the official Go SDK. Each uses only the shared Task Service and returns the resulting task in the structured `data` envelope. Errors are returned as standard MCP tool errors with generic messages; not-found is reported without exposing storage details. Updated the catalog to describe exactly the six tools registered by this cycle. No tests were changed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPDiscoversAndExecutesAllTaskMutations$' -count=1 -v`

Result: PASS. The official v1.9.0 client verified the exact six-tool inventory, nonempty descriptions and object schemas, required mutation inputs, catalog coverage, edit with and without completion, completion transitions both ways, delete tombstone fields, list hiding deleted records, and persistence after reopen.

Full command: `go test -race -count=1 ./...`

Result: PASS for `internal/api`, `internal/mcpapi`, `internal/server`, `internal/storage`, and `internal/task`; `cmd/example` and `internal/domain` have no test files.

Limitation: invalid input behavior and process-level MCP wiring remain in their separately assigned cycles.

## Independent Test Agent GREEN verification
At `a444698` (`Implement MCP task mutation tools`), I made no test or product changes. Both commands passed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPDiscoversAndExecutesAllTaskMutations$' -count=1 -v`

```text
=== RUN   TestMCPDiscoversAndExecutesAllTaskMutations
--- PASS: TestMCPDiscoversAndExecutesAllTaskMutations (0.03s)
PASS
ok  github.com/mirzawho/example/internal/mcpapi  0.312s
```

Full command: `go test -race -count=1 ./...`

```text
?    github.com/mirzawho/example/cmd/example       [no test files]
ok   github.com/mirzawho/example/internal/api      1.683s
?    github.com/mirzawho/example/internal/domain   [no test files]
ok   github.com/mirzawho/example/internal/mcpapi   1.610s
ok   github.com/mirzawho/example/internal/server   3.099s
ok   github.com/mirzawho/example/internal/storage  4.585s
ok   github.com/mirzawho/example/internal/task     5.877s
```

The focused official-client mutation/discovery test and full race-enabled Go suite passed. Invalid input behavior and process-level MCP wiring remain separate validations.

## Test Agent RED evidence
Implemented the scenario with the official Go SDK v1.9.0 client and `StreamableClientTransport` over a real `httptest.Server`, Task Service, and file-backed Store. The test checks the exact six-tool inventory, useful descriptions and argument schemas, catalog coverage, edit with and without completion, setting completion both ways, delete tombstone fields, list hiding deleted tasks, and persistence after reopen. No product code was changed.

Focused command: `go test ./internal/mcpapi -run '^TestMCPDiscoversAndExecutesAllTaskMutations$' -count=1 -v`

The test compiled, connected with the official client, and was discovered. It failed behaviorally:

```text
tools/list names = [catalog create_task list_tasks], want exactly [catalog create_task list_tasks delete_task edit_task set_task_completed]
tools/list did not advertise delete_task, edit_task, set_task_completed
catalog result does not include delete_task, edit_task, set_task_completed
edit_task, set_task_completed, and delete_task calls failed with unknown tool
list_tasks returned 1 task after delete, want none; Count = 1, want 0
reopened task remained original, incomplete, and not deleted; CompletedAt and DeletedAt were nil
FAIL github.com/mirzawho/example/internal/mcpapi
```

This is behavioral RED: the server still registers only the first three tools, and the task remains unchanged. Since the three mutation tools are absent, their successful schemas and returned task/timestamp assertions are not reached; the list and persistence assertions independently confirm that the requested mutation did not occur. `gofmt` and `git diff --check` completed successfully.
