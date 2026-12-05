# Issue 3: task creation

## From / To
Senior to Developer for compile-ready surface, Test Agent for RED, Senior for approval, Developer for GREEN and Test Agent for independent verification.

## Contract and scope
`task.New(store *storage.Store) *task.Service` and `Create(text string, completed bool) (domain.Task, error)`. Create preserves text exactly, including empty and whitespace; allocates IDs starting at 1 via the shared Store's atomic Update; records CreatedAt in UTC. Completed false means CompletedAt nil; completed true means CompletedAt equals the exact CreatedAt instant. Deleted false and DeletedAt nil. `NextID` is persisted and advances. See `docs/architecture.md`. No REST/MCP or list/edit/status implementation in this cycle.

## Scenario
`TestCreatePersistsTaskWithSequentialIDs`: with a real temp JSON Store, create one false task with whitespace text and one true task with empty text; assert exact text, sequential IDs, flags and timestamps. Bound creation timestamps by before/after UTC times without sleeps; verify completed timestamp equals creation time when true. Read storage and reopen a fresh store and verify both tasks and next ID are persisted. Avoid testing implementation details or unapproved constraints.

## Current state
Senior used verified TestGen v0.1.0 to create the placeholder; it is not RED. Developer added only the compile-ready `New`, `Service`, and `Create` surface with a clearly unimplemented error and no task-creation behavior. `internal/task/service_test.go` was not changed.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Next action
Test Agent adds assertions, records and commits actual RED; Senior verifies it before Developer implements minimal GREEN. Tests must not be changed after approval. Test Agent independently reruns focused and regression tests after implementation.
