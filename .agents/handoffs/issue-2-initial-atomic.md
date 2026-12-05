# Issue 2: atomic initial snapshot creation

## From / To
Senior to Test Agent, then Senior review, Developer GREEN and independent Test Agent verification.

## Contract and scope
`Open` on a missing file prepares the empty snapshot completely before publishing it. A write or close failure before publication must return an error and leave no partial destination; retry with normal filesystem behavior must create a valid snapshot. Existing files must not be overwritten. No cross-process synchronization or power-loss durability is promised. See `docs/architecture.md`.

## Scenario
`TestInitialWriteFailureLeavesNoDestination` in `internal/storage/initial_failure_test.go`: exercise a real write failure after file creation begins, verify `Open` reports error and destination does not exist, then retry normally and check valid empty snapshot. On darwin/linux, one deterministic approach is a helper subprocess using `syscall.Setrlimit(RLIMIT_FSIZE)` with a limit less than initial JSON length and ignored `SIGXFSZ`, isolated from parent; it must prove the intended write failure occurred rather than an unrelated setup error. Use appropriate build constraints if platform-specific and state platform limitations. If that technique is unavailable, report the exact blocker rather than substitute a synthetic success or weaken proof. Preserve existing tests, and check cleanup of temporary artifacts as appropriate.

## Current state
Senior created the placeholder with verified TestGen v0.1.0; it was not RED. Test Agent implemented a Darwin/Linux-specific child-process scenario in `internal/storage/initial_failure_test.go`; no product code or existing tests were changed. Developer implemented initial snapshot creation through a fully written same-directory temporary file, followed by atomic hard-link publication that does not replace an existing destination.

## Test Agent RED evidence
On Darwin arm64, Test Agent ran `go test -count=1 -run '^TestInitialWriteFailureLeavesNoDestination$' -v ./internal/storage`. The test discovered the scenario and exited 1. Its isolated helper ignored `SIGXFSZ`, set `RLIMIT_FSIZE` to 1 byte, and only exited successfully after verifying that the error returned by `storage.Open(path)` satisfied `errors.Is(err, syscall.EFBIG)`. Thus the injected failure was the actual write-size error, not setup failure. In the parent, the destination existed after the failed initial write (`os.Stat` returned nil), and the directory contained the partial `snapshot.json`. A normal retry returned from `Open` but `Read` failed with `unexpected end of JSON input`. The expected state comparison after retry was not reached because the read failure is fatal; the destination, artifact, and retry assertions all ran. This is behavioral RED for atomic initial creation. No platform blocker occurred on the current Darwin arm64 environment. The build-tagged test applies only to Darwin/Linux; this cycle does not demonstrate power-loss durability or simultaneous cross-process access.

## Senior review and Developer handoff
Senior independently ran the focused command at `d12b3ca`: the EFBIG helper succeeded, and the parent observed a partial destination, directory artifact and failed normal retry with unexpected EOF. RED was approved before implementation.

## Developer GREEN evidence
Developer ran `go test -race -count=1 -run '^TestInitialWriteFailureLeavesNoDestination$' -v ./internal/storage`: exit 0. The subprocess verified the injected EFBIG write failure; the parent verified no destination or temporary artifacts remained, then a normal retry read the valid empty snapshot. Developer also ran `go test -race -count=1 ./...`: exit 0; all package tests passed under the race detector. No tests were modified.

The focused failure-injection test is build-tagged for Darwin/Linux. This cycle does not promise power-loss durability or synchronization of independent stores/processes. The initial publication uses a same-directory hard link so it is atomic and cannot replace a destination that appeared after the initial existence check.

## Next action
Senior reviews the independent GREEN evidence below. The cycle does not expand beyond atomic initial creation before publication.

## Independent Test Agent GREEN verification
At implementation commit `5a0e1db`, Test Agent independently ran `go test -race -count=1 -run '^TestInitialWriteFailureLeavesNoDestination$' -v ./internal/storage`: exit 0; `TestInitialWriteFailureLeavesNoDestination` passed. The child again verified the real `EFBIG` write failure under the resource limit; the parent verified no destination or temporary artifacts remained and that a normal retry produced a readable empty snapshot. Test Agent also ran `go test -race -count=1 ./...`: exit 0; `internal/domain` compiled with no test files and `internal/storage` tests passed under the race detector. No test or product files were modified during independent verification. Platform and durability limitations remain as stated above.
