# Issue 2: atomic update and persistence

## From / To
Senior to Developer for compile-ready API, Test Agent for assertions and RED, Senior for approval, Developer for GREEN, then independent Test Agent verification.

## Contract and scope
`Update(func(*domain.Snapshot) error) error` applies a callback to an independent snapshot and, on success, commits the resulting JSON for subsequent reads and reopening. A callback error is propagated and must leave the preexisting file bytes and snapshot unchanged. Persist with a temporary file in the same directory and atomic rename. Failure before rename preserves the original file; post-rename failure may have an uncertain outcome. Same-instance concurrency is a subsequent cycle.

## Scenarios
`TestUpdatePersistsSnapshotAcrossReopen`: create store, update to a snapshot with a task and increased NextID, read it and reopen a new store to verify the persisted fields; inspect the JSON file as valid committed data. `TestUpdateCallbackErrorPreservesSnapshot`: start with a nonempty committed fixture; callback mutates it then returns a sentinel error; verify `errors.Is`, original file bytes, current and reopened reads remain unchanged. Both tests are in `internal/storage/store_test.go`.

## Current state
Senior generated two placeholders with verified TestGen v0.1.0; neither is behavioral RED. The storage API currently lacks Update; tests calling it will not compile. Developer must first add only its public signature and a deliberately unimplemented error return as a separate commit. No working update behavior in this surface commit.

## Next actions
After compile-ready surface, Test Agent fills assertions, runs `go test -count=1 -run '^TestUpdate(PersistsSnapshotAcrossReopen|CallbackErrorPreservesSnapshot)$' -v ./internal/storage`, records actual outcome and commits. An unimplemented product API error can demonstrate the missing requested behavior; compile errors or TestGen placeholders cannot. Senior independently reviews before Developer makes the approved behavior GREEN. Do not edit approved tests to pass. Test Agent independently reruns focused and full tests.
