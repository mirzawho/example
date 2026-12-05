# Issue 2: process restart persistence

## From / To
Senior to Test Agent, then Senior review; Developer only if a real failure is observed.

## Scenario
`TestSnapshotSurvivesProcessRestart`: run isolated helper subprocesses using the test binary, a temporary snapshot path and an explicit helper selector/environment. First helper opens and updates snapshot to a known nonempty task and NextID, exits successfully; a second fresh helper opens and reads the file and verifies the known values. The test process waits for first process exit before starting second. Capture subprocess output/errors and avoid recursive execution of the parent test. This demonstrates cross-process restart, not simultaneous multi-process access or power-loss durability.

## Current state
Senior generated the named placeholder with verified TestGen v0.1.0; it is not RED. Reopening in one process passed earlier. Malformed JSON and representative failure before replacement already passed on `f7da960` without a manufactured RED; Senior independently ran `go test -race -count=1 ./...` successfully.

## Next actions
Test Agent adds assertions and helper process code only for this scenario; runs `go test -count=1 -run '^TestSnapshotSurvivesProcessRestart$' -v ./internal/storage`; records actual evidence and commits. If it passes, report as passing without claiming RED. If it fails, explain observed failure and Senior will independently review before any fix. No existing tests or product code should be altered.
