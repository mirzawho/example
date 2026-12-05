# Issue 2: process restart persistence

## From / To
Senior to Test Agent, then Senior review; Developer only if a real failure is observed.

## Scenario
`TestSnapshotSurvivesProcessRestart`: run isolated helper subprocesses using the test binary, a temporary snapshot path and an explicit helper selector/environment. First helper opens and updates snapshot to a known nonempty task and NextID, exits successfully; a second fresh helper opens and reads the file and verifies the known values. The test process waits for first process exit before starting second. Capture subprocess output/errors and avoid recursive execution of the parent test. This demonstrates cross-process restart, not simultaneous multi-process access or power-loss durability.

## Current state
Senior generated the named placeholder with verified TestGen v0.1.0; it was not RED. Test Agent completed the scenario and helper logic in `internal/storage/store_test.go` without changing product code or existing tests. Reopening in one process passed earlier. Malformed JSON and representative failure before replacement already passed on `f7da960` without a manufactured RED; Senior independently ran `go test -race -count=1 ./...` successfully.

## Test Agent verification
Test Agent ran `go test -count=1 -run '^TestSnapshotSurvivesProcessRestart$' -v ./internal/storage`: exit 0; `TestSnapshotSurvivesProcessRestart` passed. The test launched two isolated test-binary subprocesses sequentially with the same temporary snapshot path and explicit helper modes. The first helper opened and updated the snapshot to the known task and `NextID` 8, then exited; the second fresh helper opened and read it, and verified the expected snapshot fields. No failure was observed, so this is not RED. This verifies cross-process restart persistence only; it does not test simultaneous process access or power-loss durability.

## Next actions
Senior reviews the assertions and passing evidence. Existing tests and product code were not changed.
