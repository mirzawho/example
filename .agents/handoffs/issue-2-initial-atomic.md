# Issue 2: atomic initial snapshot creation

## From / To
Senior to Test Agent, then Senior review, Developer GREEN and independent Test Agent verification.

## Contract and scope
`Open` on a missing file prepares the empty snapshot completely before publishing it. A write or close failure before publication must return an error and leave no partial destination; retry with normal filesystem behavior must create a valid snapshot. Existing files must not be overwritten. No cross-process synchronization or power-loss durability is promised. See `docs/architecture.md`.

## Scenario
`TestInitialWriteFailureLeavesNoDestination` in `internal/storage/initial_failure_test.go`: exercise a real write failure after file creation begins, verify `Open` reports error and destination does not exist, then retry normally and check valid empty snapshot. On darwin/linux, one deterministic approach is a helper subprocess using `syscall.Setrlimit(RLIMIT_FSIZE)` with a limit less than initial JSON length and ignored `SIGXFSZ`, isolated from parent; it must prove the intended write failure occurred rather than an unrelated setup error. Use appropriate build constraints if platform-specific and state platform limitations. If that technique is unavailable, report the exact blocker rather than substitute a synthetic success or weaken proof. Preserve existing tests, and check cleanup of temporary artifacts as appropriate.

## Current state / next action
Senior created the placeholder with verified TestGen v0.1.0; it is not RED. Current Open directly writes the destination. Test Agent implements the scenario and records actual results. Senior independently verifies behavioral RED before Developer implements minimal atomic creation; Test Agent independently reruns unchanged tests and full regression/race checks after the fix.
