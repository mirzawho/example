# Issue 3: task creation

## Senior RED review and Developer handoff
Senior found an inconsistent completion-time expectation in the initial test; Test Agent corrected it with Senior approval at `87d0472`, preserving the nonnil/equal and incomplete/nil checks. Senior independently reran `go test -count=1 -run '^TestCreatePersistsTaskWithSequentialIDs$' -v ./internal/task` and observed the first Create fail with `task create not implemented`; later assertions have not yet run. Behavioral RED approved. Developer implements only the approved Create behavior without changing tests; run the focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Developer for compile-ready surface, Test Agent for RED, Senior for approval, Developer for GREEN and Test Agent for independent verification.

## Contract and scope
`task.New(store *storage.Store) *task.Service` and `Create(text string, completed bool) (domain.Task, error)`. Create preserves text exactly, including empty and whitespace; allocates IDs starting at 1 via the shared Store's atomic Update; records CreatedAt in UTC. Completed false means CompletedAt nil; completed true means CompletedAt equals the exact CreatedAt instant. Deleted false and DeletedAt nil. `NextID` is persisted and advances. See `docs/architecture.md`. No REST/MCP or list/edit/status implementation in this cycle.

## Scenario
`TestCreatePersistsTaskWithSequentialIDs`: with a real temp JSON Store, create one false task with whitespace text and one true task with empty text; assert exact text, sequential IDs, flags and timestamps. Bound creation timestamps by before/after UTC times without sleeps; verify completed timestamp equals creation time when true. Read storage and reopen a fresh store and verify both tasks and next ID are persisted. Avoid testing implementation details or unapproved constraints.

## Current state
Senior used verified TestGen v0.1.0 to create the placeholder; it was not RED. Test Agent completed the specified assertions and helpers in `internal/task/service_test.go` without changing product code. Developer added only the compile-ready `New`, `Service`, and `Create` surface with a clearly unimplemented error and no task-creation behavior.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Next action
Senior independently reviews the behavioral RED below before Developer implements minimal GREEN. Tests must not be changed after approval. Test Agent independently reruns focused and regression tests after implementation.

## Test Agent RED evidence
Test Agent ran `go test -count=1 -run '^TestCreatePersistsTaskWithSequentialIDs$' -v ./internal/task`: the test was discovered and the command exited 1 at `service_test.go:28` with `create first task: task create not implemented`. This is a behavioral RED from the explicit unimplemented product API, not a compile or placeholder failure. The first Create call failed; the second task creation, timestamp/field assertions, store read, and reopen persistence assertions were not reached.

## Senior review correction and RED rerun
Senior review found the second task's expected record left `CompletedAt` nil while the test separately required it to equal `CreatedAt`, making GREEN impossible. Test Agent corrected only the test expectation: the completed task now expects `CompletedAt` at its `CreatedAt`, while the incomplete task still expects nil; the separate equality check remains. The focused command was rerun and again discovered the test and exited 1 at `service_test.go:28` with `task create not implemented`. This remains behavioral RED; later creation, field, storage-read and reopen assertions are still not reached.
