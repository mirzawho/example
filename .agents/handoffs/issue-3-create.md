# Issue 3: task creation

## Senior RED review
Senior found an inconsistent completion-time expectation in the initial test; Test Agent corrected it with Senior approval at `87d0472`, preserving the nonnil/equal and incomplete/nil checks. Senior independently reran `go test -count=1 -run '^TestCreatePersistsTaskWithSequentialIDs$' -v ./internal/task` and observed the first Create fail with `task create not implemented`; later assertions had not yet run. Behavioral RED was approved before implementation.

## From / To
Senior to Developer for compile-ready surface, Test Agent for RED, Senior for approval, Developer for GREEN and Test Agent for independent verification.

## Contract and scope
`task.New(store *storage.Store) *task.Service` and `Create(text string, completed bool) (domain.Task, error)`. Create preserves text exactly, including empty and whitespace; allocates IDs starting at 1 via the shared Store's atomic Update; records CreatedAt in UTC. Completed false means CompletedAt nil; completed true means CompletedAt equals the exact CreatedAt instant. Deleted false and DeletedAt nil. `NextID` is persisted and advances. See `docs/architecture.md`. No REST/MCP or list/edit/status implementation in this cycle.

## Scenario
`TestCreatePersistsTaskWithSequentialIDs`: with a real temp JSON Store, create one false task with whitespace text and one true task with empty text; assert exact text, sequential IDs, flags and timestamps. Bound creation timestamps by before/after UTC times without sleeps; verify completed timestamp equals creation time when true. Read storage and reopen a fresh store and verify both tasks and next ID are persisted. Avoid testing implementation details or unapproved constraints.

## Current state
Senior used verified TestGen v0.1.0 to create the placeholder; it was not RED. Test Agent completed the specified assertions and helpers in `internal/task/service_test.go` without changing product code. Developer implemented the approved Create behavior using the shared Store update; tests were not changed during implementation.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## TDD sequence
The compile-only surface preceded Test Agent assertions. Senior then reviewed the behavioral RED, after which Developer implemented the approved behavior. Test Agent independent verification is recorded below.

## Test Agent RED evidence
Test Agent ran `go test -count=1 -run '^TestCreatePersistsTaskWithSequentialIDs$' -v ./internal/task`: the test was discovered and the command exited 1 at `service_test.go:28` with `create first task: task create not implemented`. This was a behavioral RED from the explicit unimplemented product API, not a compile or placeholder failure. The first Create call failed; the second task creation, timestamp/field assertions, store read, and reopen persistence assertions were not reached.

## Senior review correction and RED rerun
Senior review found the second task's expected record left `CompletedAt` nil while the test separately required it to equal `CreatedAt`, making GREEN impossible. Test Agent corrected only the test expectation: the completed task now expects `CompletedAt` at its `CreatedAt`, while the incomplete task still expects nil; the separate equality check remains. The focused command was rerun and again discovered the test and exited 1 at `service_test.go:28` with `task create not implemented`. This was behavioral RED; later creation, field, storage-read and reopen assertions were not reached.

## Developer GREEN evidence
Developer ran `go test -count=1 -run '^TestCreatePersistsTaskWithSequentialIDs$' -v ./internal/task`: exit 0; `TestCreatePersistsTaskWithSequentialIDs` passed. Developer also ran `go test -race -count=1 ./...`: exit 0; all package tests passed under the race detector. The scenario verified exact whitespace/empty text preservation, sequential IDs, UTC creation times, completion timestamp behavior, persisted snapshot and reopen. Test source was not modified.

## Next action
Senior reviews the independent GREEN evidence below. The cycle remains limited to task creation.

## Independent Test Agent GREEN verification
At implementation commit `349746d`, Test Agent independently ran `go test -count=1 -run '^TestCreatePersistsTaskWithSequentialIDs$' -v ./internal/task`: exit 0; `TestCreatePersistsTaskWithSequentialIDs` passed. Test Agent also ran `go test -race -count=1 ./...`: exit 0; `internal/domain` compiled with no test files, and `internal/storage` and `internal/task` tests passed under the race detector. No test or product files were modified during independent verification. This independently confirms the approved creation scenario and current Go regression/race suite.
