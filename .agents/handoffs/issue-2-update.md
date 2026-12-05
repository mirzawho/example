# Issue 2: atomic update and persistence

## From / To
Senior to Developer for compile-ready API, Test Agent for assertions and RED, Senior for approval, Developer for GREEN, then independent Test Agent verification.

## Contract and scope
`Update(func(*domain.Snapshot) error) error` applies a callback to an independent snapshot and, on success, commits the resulting JSON for subsequent reads and reopening. A callback error is propagated and must leave the preexisting file bytes and snapshot unchanged. Persist with a temporary file in the same directory and atomic rename. Failure before rename preserves the original file; post-rename failure may have an uncertain outcome. Same-instance concurrency is a subsequent cycle.

## Scenarios
`TestUpdatePersistsSnapshotAcrossReopen`: create store, update to a snapshot with a task and increased NextID, read it and reopen a new store to verify the persisted fields; inspect the JSON file as valid committed data. `TestUpdateCallbackErrorPreservesSnapshot`: start with a nonempty committed fixture; callback mutates it then returns a sentinel error; verify `errors.Is`, original file bytes, current and reopened reads remain unchanged. Both tests are in `internal/storage/store_test.go`.

## Current state
Senior generated two placeholders with verified TestGen v0.1.0. Test Agent filled both approved scenarios in `internal/storage/store_test.go` without changing product code or previous tests. Developer added the public `Update(func(*domain.Snapshot) error) error` signature with a deliberate `storage update not implemented` error; no working update behavior is present.

## Compile-ready API surface
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files, and `internal/storage` test files compiled with no tests run. This confirms compile readiness only; it is not behavioral RED or GREEN.

## Next actions
Senior independently reviews the behavioral RED evidence below before Developer makes the approved behavior GREEN. Do not edit approved tests to pass. Test Agent independently reruns focused and full tests after implementation.

## Test Agent RED evidence
Test Agent ran `go test -count=1 -run '^TestUpdate(PersistsSnapshotAcrossReopen|CallbackErrorPreservesSnapshot)$' -v ./internal/storage`: both named tests were discovered and the command exited 1. `TestUpdatePersistsSnapshotAcrossReopen` failed at `store_test.go:170` with `update snapshot: storage update not implemented`. `TestUpdateCallbackErrorPreservesSnapshot` failed at `store_test.go:235` because the returned error was `storage update not implemented`, not the callback sentinel `reject update`. These are behavioral failures from the deliberate unimplemented product API, not compile errors or test placeholders. The first test did not reach persisted JSON, `Read`, or reopen assertions; the second did not reach file-byte preservation, current `Read`, or reopen assertions. The current `Update` implementation returns its explicit unimplemented error directly, so the callback and subsequent preservation checks were not exercised.

## Senior review and GREEN handoff
Senior independently ran the focused command at `917e51f` and observed both failures as described above; RED is approved. Developer: implement the minimum Update behavior and same-directory atomic replacement described above without changing approved tests. Preserve the file on callback errors and errors before rename, propagate errors, and avoid unrelated scenarios. Execute focused and `go test -count=1 ./...`, record results, commit and return for independent Test Agent verification.
