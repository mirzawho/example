# Issue 2: storage error handling

## From / To
Senior to Test Agent, then Senior review; Developer only if a real failure is observed; Test Agent independently verifies any fix.

## Scenarios and constraints
Use existing scaffolds in `internal/storage/store_test.go` and temporary files. `TestCorruptSnapshotReturnsErrorsWithoutResetting`: start with malformed JSON in an existing file; `Read` and `Update` return errors; callback must not run; bytes remain unchanged. `TestOpenReturnsErrorForMissingParent`: `Open` for a file inside a non-existing parent returns an error and does not create the file. `TestUpdateWriteFailurePreservesPreviousSnapshot`: open valid existing snapshot in a temporary child directory, then inside Update callback rename the directory to a sibling (same parent) and change snapshot; the original path's parent is absent when the implementation attempts to create its temp file. Assert Update reports error, restore the directory, and assert original bytes and parsed snapshot are unchanged. Restore using cleanup even if assertions fail. This injects an actual failure before replacement without chmod assumptions; it does not simulate failure after rename or power loss.

## Current state
Senior generated the named placeholders with verified TestGen v0.1.0; placeholders were not RED. Test Agent completed the three scenarios in `internal/storage/store_test.go` without changing product code or previous tests. Earlier same-instance concurrency and race checks passed independently at `76ff850`.

## Test Agent verification
Test Agent ran `go test -count=1 -run '^Test(CorruptSnapshotReturnsErrorsWithoutResetting|UpdateWriteFailurePreservesPreviousSnapshot|OpenReturnsErrorForMissingParent)$' -v ./internal/storage`: exit 0; all three named tests passed. The corrupt snapshot test confirmed both `Read` and `Update` return errors, the callback is not called, and bytes remain unchanged. The write-failure scenario moved the containing directory from within the callback; `Update` returned an error matching `os.ErrNotExist`, and after restoring the directory the original bytes and parsed snapshot remained unchanged. `Open` returned an error for a missing parent and did not create the file. No failure was observed, so this is not RED and no product fix is requested by these results. The scenario does not test failures after rename or power loss.

## Next actions
Senior reviews the assertions and passing evidence. Preserve these tests; any future behavior changes should be handled in their own approved cycle. Previous approved tests and product scope were not changed.
