# Issue 3: task lookup, errors and concurrent creation

## Senior review of RED
Senior independently ran `go test -race -count=1 -run '^Test(GetAndMutationsRejectAbsentOrDeletedTasks|TaskOperationsPropagateStorageErrors|ConcurrentTaskCreationAssignsUniqueIDs)$' -v ./internal/task` at `bf9215e`. Lookup and error propagation failed solely for the unimplemented Get, while concurrent creation passed; no RED was claimed for the latter. RED was approved before implementation.

## From / To
Senior to Developer for compile-ready Get/ErrNotFound surface, Test Agent for scenario evidence, Senior review, Developer if RED, then independent Test Agent verification.

## Contract and scenarios
`Get(id int64) (domain.Task,error)` returns a live task; absent, soft-deleted, zero or negative IDs produce exported `task.ErrNotFound`, also for Edit and SetCompleted, without changing file bytes. `TestGetAndMutationsRejectAbsentOrDeletedTasks`: use valid storage fixture with one live and one deleted task; check successful live Get and all three operations for each absent/deleted/nonpositive ID via `errors.Is`, verifying unchanged bytes. No implementation of deletion is requested.

`TestTaskOperationsPropagateStorageErrors`: create a Store and then replace its file with invalid JSON, verify Create, Get, Edit and SetCompleted report error and don't return success, and original corrupt bytes remain unchanged; errors must not be misreported as `ErrNotFound`. This verifies propagation of real storage errors, not every failure mode.

`TestConcurrentTaskCreationAssignsUniqueIDs`: bounded concurrent Creates through one Service and Store, collect errors, verify each returned ID is unique and the complete sequence starts at 1; reopen and verify all IDs/text persisted and NextID is correct. Run race detector. No cross-instance/process locking is promised.

## Current state
Senior used verified TestGen v0.1.0; the placeholders were not RED. Test Agent completed the three scenarios in `internal/task/service_test.go` without changing product code or previous tests. Developer implemented Get through `Store.Read`; tests were not changed during implementation.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Test Agent focused race evidence
Test Agent ran `go test -race -count=1 -run '^Test(GetAndMutationsRejectAbsentOrDeletedTasks|TaskOperationsPropagateStorageErrors|ConcurrentTaskCreationAssignsUniqueIDs)$' -v ./internal/task`: all three tests were discovered; the command exited 1 because two tests failed and the concurrency test passed.

- `TestGetAndMutationsRejectAbsentOrDeletedTasks` failed because `Get(1)` returned `task get not implemented` instead of the live task. All four invalid/deleted/nonpositive ID `Get` calls also returned that error rather than satisfying `errors.Is(err, task.ErrNotFound)`. The Edit and SetCompleted calls for those four IDs did return ErrNotFound, and the original file bytes remained unchanged. The live task field assertions were not reached because Get returned an error.
- `TestTaskOperationsPropagateStorageErrors` verified direct `Store.Read` returned a `*json.SyntaxError`. Create, Edit and SetCompleted propagated JSON syntax errors and did not report ErrNotFound; Get returned `task get not implemented`, which was not a `*json.SyntaxError`. The corrupted file bytes remained unchanged.
- `TestConcurrentTaskCreationAssignsUniqueIDs` passed under `-race`: all 24 concurrent creates returned unique sequential IDs 1–24, their text/state persisted, `NextID` was 25 and reopening retained the tasks. No race detector warning was reported.

Failures are behavioral evidence for the unimplemented Get path, not compile or placeholder failures. The passing concurrency scenario is recorded as passing and is not claimed as RED.

## Developer GREEN evidence
Developer ran `go test -race -count=1 -run '^Test(GetAndMutationsRejectAbsentOrDeletedTasks|TaskOperationsPropagateStorageErrors|ConcurrentTaskCreationAssignsUniqueIDs)$' -v ./internal/task`: exit 0; all three tests passed. Developer also ran `go test -race -count=1 ./...`: exit 0; all package tests passed under the race detector. The scenarios verified live Get, ErrNotFound for absent/deleted/nonpositive IDs, storage-error propagation without reporting success, unchanged corrupt-file bytes, and unique concurrent Create IDs with persistence. Test source was not modified.

## Next action
Senior reviews the independent GREEN evidence below. The cycle remains limited to task lookup, storage error propagation and concurrent creates through one shared Store.

## Independent Test Agent GREEN verification
At implementation commit `30623ee`, Test Agent independently ran `go test -race -count=1 -run '^Test(GetAndMutationsRejectAbsentOrDeletedTasks|TaskOperationsPropagateStorageErrors|ConcurrentTaskCreationAssignsUniqueIDs)$' -v ./internal/task`: exit 0; all three approved tests passed. Test Agent also ran `go test -race -count=1 ./...`: exit 0; `internal/domain` compiled with no test files, and `internal/storage` and `internal/task` tests passed under the race detector. No test or product files were modified during independent verification. This independently confirms Get/ErrNotFound behavior, propagation of malformed-storage errors without misreporting ErrNotFound, unchanged corrupt-file bytes, and unique concurrent task IDs persisted across reopen.
