# Issue 2: atomic initial snapshot creation

## From / To
Senior to Test Agent, then Senior review, Developer GREEN and independent Test Agent verification.

## Contract and scope
`Open` on a missing file prepares the empty snapshot completely before publishing it. A write or close failure before publication must return an error and leave no partial destination; retry with normal filesystem behavior must create a valid snapshot. Existing files must not be overwritten. No cross-process synchronization or power-loss durability is promised. See `docs/architecture.md`.

## Scenario
`TestInitialWriteFailureLeavesNoDestination` in `internal/storage/initial_failure_test.go`: exercise a real write failure after file creation begins, verify `Open` reports error and destination does not exist, then retry normally and check valid empty snapshot. On darwin/linux, one deterministic approach is a helper subprocess using `syscall.Setrlimit(RLIMIT_FSIZE)` with a limit less than initial JSON length and ignored `SIGXFSZ`, isolated from parent; it must prove the intended write failure occurred rather than an unrelated setup error. Use appropriate build constraints if platform-specific and state platform limitations. If that technique is unavailable, report the exact blocker rather than substitute a synthetic success or weaken proof. Preserve existing tests, and check cleanup of temporary artifacts as appropriate.

## Current state / next action
Senior created the placeholder with verified TestGen v0.1.0; it was not RED. Test Agent implemented a Darwin/Linux-specific child-process scenario in `internal/storage/initial_failure_test.go`; no product code or existing tests were changed.

## Test Agent RED evidence
On Darwin arm64, Test Agent ran `go test -count=1 -run '^TestInitialWriteFailureLeavesNoDestination$' -v ./internal/storage`. The test discovered the scenario and exited 1. Its isolated helper ignored `SIGXFSZ`, set `RLIMIT_FSIZE` to 1 byte, and only exited successfully after verifying that the error returned by `storage.Open(path)` satisfied `errors.Is(err, syscall.EFBIG)`. Thus the injected failure was the actual write-size error, not setup failure. In the parent, the destination existed after the failed initial write (`os.Stat` returned nil), and the directory contained the partial `snapshot.json`. A normal retry returned from `Open` but `Read` failed with `unexpected end of JSON input`. The expected state comparison after retry was not reached because the read failure is fatal; the destination, artifact, and retry assertions all ran. This is behavioral RED for atomic initial creation. No platform blocker occurred on the current Darwin arm64 environment. The build-tagged test applies only to Darwin/Linux; this cycle does not demonstrate power-loss durability or simultaneous cross-process access.

## Next action
Senior independently verifies this behavioral RED before Developer implements minimum atomic initial creation. Preserve the test; after implementation Test Agent must independently rerun it and appropriate regression/race checks.

## Senior review and Developer handoff
Senior independently ran the focused command at `d12b3ca`: the EFBIG helper succeeded, and the parent observed a partial destination, directory artifact and failed normal retry with unexpected EOF. RED approved. Developer: implement initial creation using a same-directory temporary file, complete write and close before publishing, clean up on error, and never overwrite an existing destination; retain current one-process scope. Preserve tests, run focused test and full race suite, record results and commit. Then Test Agent independently reruns unchanged tests.
