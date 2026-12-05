# Issue 3: edit and completion transitions

## Senior RED review
Senior independently ran `go test -count=1 -run '^Test(EditTaskPreservesOptionalCompletion|CompletionTransitionsPreserveTimestamps)$' -v ./internal/task` at `751437a`: both tests were discovered and failed on the explicit unimplemented Edit and SetCompleted product errors. Later transition assertions did not run. RED was approved before implementation.

## From / To
Senior to Developer for compile-ready surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`Edit(id int64, text string, completed *bool) (domain.Task,error)` changes text exactly as given and changes completion only when nonnil; `SetCompleted(id int64, completed bool) (domain.Task,error)` changes completion only. Both act atomically through the shared store. False→true sets UTC CompletedAt at transition, true→false sets nil, repeating a state preserves existing timestamp. ID, CreatedAt and unrelated fields remain unchanged; persisted values match returned state. Invalid/deleted ID and storage-error cases are separate cycles.

## Scenarios
`TestEditTaskPreservesOptionalCompletion`: create a task, edit whitespace/empty text with nil completed and ensure completion and time unchanged; edit with explicit true and false, verify both status transitions, returned fields, untouched CreatedAt and persistence across reopen. `TestCompletionTransitionsPreserveTimestamps`: on one task, call SetCompleted(true), repeat true, call false, repeat false; verify correct timestamp within before/after UTC interval, exact preservation on repetition, nil on reset, and unchanged text/ID/CreatedAt and persisted state. Tests use actual storage; no sleeps required.

## Current state
Senior created two placeholders with verified TestGen v0.1.0; they were not RED. Test Agent completed the specified assertions and helpers in `internal/task/service_test.go` without changing product code or previous tests. Developer implemented the approved Edit and SetCompleted behavior through the shared Store update; tests were not changed during implementation.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## TDD sequence
The compile-only surface preceded Test Agent assertions. Senior then reviewed the behavioral RED, after which Developer implemented the approved behavior. Test Agent independent verification is recorded below.

## Test Agent RED evidence
Test Agent ran `go test -count=1 -run '^Test(EditTaskPreservesOptionalCompletion|CompletionTransitionsPreserveTimestamps)$' -v ./internal/task`: both tests were discovered and the command exited 1. `TestEditTaskPreservesOptionalCompletion` failed at `service_test.go:146` on its first edit with `task edit not implemented`; `TestCompletionTransitionsPreserveTimestamps` failed at `service_test.go:218` on the first SetCompleted call with `task set completed not implemented`. Both were behavioral failures from the explicit unimplemented API methods, not compile or placeholder failures. The edit test's explicit completion changes, field/timestamp checks, persistence and reopen checks were not reached. The completion test's repeated true, false transition, repeated false, timestamp checks, persistence and reopen checks were not reached. Initial Create passed in both test cases.

## Developer GREEN evidence
Developer ran `go test -count=1 -run '^Test(EditTaskPreservesOptionalCompletion|CompletionTransitionsPreserveTimestamps)$' -v ./internal/task`: exit 0; both approved tests passed. Developer also ran `go test -race -count=1 ./...`: exit 0; all package tests passed under the race detector. The scenarios verified exact text replacement, optional completion preservation, timestamp creation/reset/repetition, unchanged IDs and CreatedAt, and persistence across reopen. Test source was not modified.

Invalid/deleted ID and storage-error cases remain separate test cycles as specified by the handoff.

## Next action
Senior reviews the independent GREEN evidence below. Invalid/deleted ID and storage-error cases remain separate cycles.

## Independent Test Agent GREEN verification
At implementation commit `792c528`, Test Agent independently ran `go test -count=1 -run '^Test(EditTaskPreservesOptionalCompletion|CompletionTransitionsPreserveTimestamps)$' -v ./internal/task`: exit 0; both approved tests passed. Test Agent also ran `go test -race -count=1 ./...`: exit 0; `internal/domain` compiled with no test files, and `internal/storage` and `internal/task` tests passed under the race detector. No test or product files were modified during independent verification. This independently confirms optional completion behavior, timestamp transitions/repetition, unchanged task identity and persistence across reopen.
