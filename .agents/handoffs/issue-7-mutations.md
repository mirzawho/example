# Issue 7: MCP task mutation tools and full discovery

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`edit_task` requires positive integer `id` and string `text`, optional boolean `completed`; `set_task_completed` requires positive `id` and boolean `completed`; `delete_task` requires positive `id`. Successful output `{"data": task}` is the actual Task SDK result. Deletion is soft, retained and hidden from list. Use official SDK schemas and Task Service only. Catalog and tools/list must enumerate all six required names with accurate, nonempty useful descriptions.

`TestMCPDiscoversAndExecutesAllTaskMutations`: real official v1.9.0 client/Streamable HTTP, actual Store/Service. Verify exact set of six tools, names/descriptions and object input schemas including required id/text/completed; invoke catalog and compare exact inventory/descriptions with tools/list. Via client call create_task, edit_task with and without completion, set_task_completed true/false, delete_task, inspect returned fields/timestamps; list_tasks hides deleted and Store/reopen preserves tombstone. No fake product transport. Separate invalid argument and process-level wiring cycles follow.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent adds assertions and reports actual RED; Senior verifies before Developer minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite. Catalog currently advertises only the first three tools and is not complete.
