# Issue 2: storage error handling

## From / To
Senior to Test Agent, then Senior review; Developer only if a real failure is observed; Test Agent independently verifies any fix.

## Scenarios and constraints
Use existing scaffolds in `internal/storage/store_test.go` and temporary files. `TestCorruptSnapshotReturnsErrorsWithoutResetting`: start with malformed JSON in an existing file; `Read` and `Update` return errors; callback must not run; bytes remain unchanged. `TestOpenReturnsErrorForMissingParent`: `Open` for a file inside a non-existing parent returns an error and does not create the file. `TestUpdateWriteFailurePreservesPreviousSnapshot`: open valid existing snapshot in a temporary child directory, then inside Update callback rename the directory to a sibling (same parent) and change snapshot; the original path's parent is absent when the implementation attempts to create its temp file. Assert Update reports error, restore the directory, and assert original bytes and parsed snapshot are unchanged. Restore using cleanup even if assertions fail. This injects an actual failure before replacement without chmod assumptions; it does not simulate failure after rename or power loss.

## Current state
Senior generated the named placeholders with verified TestGen v0.1.0; placeholders are not RED. Earlier same-instance concurrency and race checks passed independently at `76ff850`.

## Next actions
Test Agent implements the three assertions, runs `go test -count=1 -run '^Test(CorruptSnapshotReturnsErrorsWithoutResetting|UpdateWriteFailurePreservesPreviousSnapshot|OpenReturnsErrorForMissingParent)$' -v ./internal/storage` and records results. If any behavior is already correct, report it as passing; do not manufacture a failure. Senior reviews tests and actual outcomes. If any fail, Senior independently verifies RED before Developer implements the minimal fix; afterwards Test Agent independently reruns unchanged tests. All tests must preserve the previous approved tests and product scope.
