# Issue 6: REST edit, completion and delete

## From / To
Senior to Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
See `docs/product.md` HTTP contract. `TestEditCompleteAndDeleteTasksOverHTTP` uses a real Task SDK/Store and HTTP server. Create a task through POST, PATCH `/api/v1/tasks/{id}` with text and optional completed, verify 200 envelope and preserved values/transition timestamps. PATCH `/api/v1/tasks/{id}/completed` true/false, verify status, timestamp and unchanged text. DELETE returns 200 deleted task with UTC DeletedAt, preserves all other fields; GET list excludes deleted task and count adjusts, repeat deletion returns 404. Inspect actual stored tombstone and reopen store/new handler, verifying deleted item stays hidden and retained. Check JSON content type. Full invalid input and process-level wiring follow separately.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; this is not RED. Test Agent fills assertions and records actual RED; Senior verifies before Developer minimum GREEN. Preserve approved tests; Test Agent independently reruns focused and race suite. Initial REST handler returns 501 on other paths, so no additional API surface stub is needed.
