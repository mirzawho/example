# Issue 3: task lookup, errors and concurrent creation

## From / To
Senior to Developer for compile-ready Get/ErrNotFound surface, Test Agent for scenario evidence, Senior review, Developer if RED, then independent Test Agent verification.

## Contract and scenarios
`Get(id int64) (domain.Task,error)` returns a live task; absent, soft-deleted, zero or negative IDs produce exported `task.ErrNotFound`, also for Edit and SetCompleted, without changing file bytes. `TestGetAndMutationsRejectAbsentOrDeletedTasks`: use valid storage fixture with one live and one deleted task; check successful live Get and all three operations for each absent/deleted/nonpositive ID via `errors.Is`, verifying unchanged bytes. No implementation of deletion is requested.

`TestTaskOperationsPropagateStorageErrors`: create a Store and then replace its file with invalid JSON, verify Create, Get, Edit and SetCompleted report error and don't return success, and original corrupt bytes remain unchanged; errors must not be misreported as `ErrNotFound`. This verifies propagation of real storage errors, not every failure mode.

`TestConcurrentTaskCreationAssignsUniqueIDs`: bounded concurrent Creates through one Service and Store, collect errors, verify each returned ID is unique and the complete sequence starts at 1; reopen and verify all IDs/text persisted and NextID is correct. Run race detector. No cross-instance/process locking is promised.

## Current state
Senior used verified TestGen v0.1.0; placeholders are not RED. Developer added public sentinel `ErrNotFound`, changed existing Edit/SetCompleted missing-ID errors to use that sentinel without changing their valid-ID behavior, and added a `Get` method that returns an explicit unimplemented error. The test placeholders remain unchanged.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Next action
Test Agent adds assertions and reports actual failures; tests that already pass must be recorded as such, never manufactured RED. Senior independently verifies any real RED before Developer implements minimal fixes. Independent GREEN and race suite follow.
