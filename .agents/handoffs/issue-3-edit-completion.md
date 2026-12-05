# Issue 3: edit and completion transitions

## From / To
Senior to Developer for compile-ready surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`Edit(id int64, text string, completed *bool) (domain.Task,error)` changes text exactly as given and changes completion only when nonnil; `SetCompleted(id int64, completed bool) (domain.Task,error)` changes completion only. Both act atomically through the shared store. False→true sets UTC CompletedAt at transition, true→false sets nil, repeating a state preserves existing timestamp. ID, CreatedAt and unrelated fields remain unchanged; persisted values match returned state. Invalid/deleted ID and storage-error cases are separate cycles.

## Scenarios
`TestEditTaskPreservesOptionalCompletion`: create a task, edit whitespace/empty text with nil completed and ensure completion and time unchanged; edit with explicit true and false, verify both status transitions, returned fields, untouched CreatedAt and persistence across reopen. `TestCompletionTransitionsPreserveTimestamps`: on one task, call SetCompleted(true), repeat true, call false, repeat false; verify correct timestamp within before/after UTC interval, exact preservation on repetition, nil on reset, and unchanged text/ID/CreatedAt and persisted state. Tests use actual storage; no sleeps required.

## State and next action
Senior created two placeholders with verified TestGen v0.1.0; not RED. Developer creates only compile-ready `Edit` and `SetCompleted` methods returning explicit unimplemented errors, no business behavior; Test Agent then implements assertions and records behavioral RED. Senior approves before GREEN; no weakening of tests. Independent GREEN and race suite are required.
