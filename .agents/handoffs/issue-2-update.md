# Issue 2: atomic update and persistence

## From / To
Senior to Developer for compile-ready API, Test Agent for assertions and RED, Senior for approval, Developer for GREEN, then independent Test Agent verification.

## Contract and scope
`Update(func(*domain.Snapshot) error) error` applies a callback to an independent snapshot and, on success, commits the resulting JSON for subsequent reads and reopening. A callback error is propagated and must leave the preexisting file bytes and snapshot unchanged. Persist with a temporary file in the same directory and atomic rename. Failure before rename preserves the original file; post-rename failure may have an uncertain outcome. Same-instance concurrency is a subsequent cycle.

## Scenarios
`TestUpdatePersistsSnapshotAcrossReopen`: create store, update to a snapshot with a task and increased NextID, read it and reopen a new store to verify the persisted fields; inspect the JSON file as valid committed data. `TestUpdateCallbackErrorPreservesSnapshot`: start with a nonempty committed fixture; callback mutates it then returns a sentinel error; verify `errors.Is`, original file bytes, current and reopened reads remain unchanged. Both tests are in `internal/storage/store_test.go`.

## Current state
Senior generated two placeholders with verified TestGen v0.1.0. Test Agent filled both approved scenarios in `internal/storage/store_test.go` without changing product code or previous tests. Developer implemented `Update(func(*domain.Snapshot) error) error` with same-directory temporary-file writing and atomic rename. Test source was not changed during implementation.

## Compile-ready API surface
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files, and `internal/storage` test files compiled with no tests run. This confirms compile readiness only; it is not behavioral RED or GREEN.

## TDD sequence
The compile-only surface preceded Test Agent assertions. Senior then reviewed the behavioral RED, after which Developer implemented the approved behavior. Test Agent independent verification is recorded below.

## Test Agent RED evidence
Test Agent ran `go test -count=1 -run '^TestUpdate(PersistsSnapshotAcrossReopen|CallbackErrorPreservesSnapshot)$' -v ./internal/storage`: both named tests were discovered and the command exited 1. `TestUpdatePersistsSnapshotAcrossReopen` failed at `store_test.go:170` with `update snapshot: storage update not implemented`. `TestUpdateCallbackErrorPreservesSnapshot` failed at `store_test.go:235` because the returned error was `storage update not implemented`, not the callback sentinel `reject update`. These are behavioral failures from the deliberate unimplemented product API, not compile errors or test placeholders. The first test did not reach persisted JSON, `Read`, or reopen assertions; the second did not reach file-byte preservation, current `Read`, or reopen assertions. At that RED commit, the `Update` stub returned its explicit unimplemented error directly, so the callback and subsequent preservation checks were not exercised.

## Senior review of RED
Senior independently ran the focused command at `917e51f` and observed both failures as described above; RED was approved before implementation.

## Developer GREEN evidence
Developer ran `go test -count=1 -run '^TestUpdate(PersistsSnapshotAcrossReopen|CallbackErrorPreservesSnapshot)$' -v ./internal/storage`: exit 0; both approved update tests passed. Developer also ran `go test -count=1 ./...`: exit 0; `internal/domain` compiled and `internal/storage` tests passed. The focused tests exercised persistence across reopen, full snapshot JSON, callback error propagation, and unchanged file bytes/current/reopened snapshot on callback failure. Test source was not modified.

The implementation does not add same-instance concurrency guarantees. Errors before rename leave the previous file untouched; a rename error is returned, and behavior after a successful rename follows the architecture contract's possible uncertain outcome. Same-instance concurrency, injected filesystem failures, and durability beyond syncing the temporary file remain outside this cycle.

## Next action
Senior reviews the independent GREEN evidence below. Same-instance concurrency and the other stated exclusions remain separate work.

## Independent Test Agent GREEN verification
At implementation commit `eb8282c`, Test Agent independently ran `go test -count=1 -run '^TestUpdate(PersistsSnapshotAcrossReopen|CallbackErrorPreservesSnapshot)$' -v ./internal/storage`: exit 0; both approved tests passed. Test Agent also ran `go test -count=1 ./...`: exit 0; `internal/domain` compiled with no test files and `internal/storage` tests passed. No test or product files were modified during independent verification. This independently confirms the approved update scenarios and current Go test suite; it does not add same-instance concurrency or injected filesystem failure coverage.
