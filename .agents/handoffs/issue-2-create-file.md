# Issue 2: create an absent storage file

## From / To
Senior to Test Agent, then Senior review, Developer and independent Test Agent verification.

## Scope and contract
On a missing file in an existing writable directory, `storage.Open(path)` creates a valid JSON snapshot containing `tasks: []` and `nextId: 1`; `Read` and a new `Open`/`Read` return that empty snapshot. Existing files are preserved. Do not define behavior for missing parent directories or concurrent opening in this cycle. See `docs/architecture.md` and issue #2.

## Scenario
`TestOpenCreatesMissingSnapshot` in `internal/storage/store_test.go`: create a temporary directory, choose a nonexistent child, Open it, verify the file exists and decodes as the specified JSON with empty tasks and next ID 1, check Read and then reopen and Read. Tests must use observable behavior and preserve existing tests.

## Current state and evidence
Senior generated the named placeholder with TestGen v0.1.0; it was not behavioral RED. Test Agent completed the scenario in `internal/storage/store_test.go` without changing product code or other tests. Developer implemented creation of a missing snapshot in `storage.Open`; existing paths are left untouched. Previous valid-file read GREEN was independently verified at `292ceff`.

Focused command: `go test -count=1 -run '^TestOpenCreatesMissingSnapshot$' -v ./internal/storage`. It discovered and ran `TestOpenCreatesMissingSnapshot`, exited 1, and failed at `store_test.go:91`: `snapshot file does not exist after Open: stat .../snapshot.json: no such file or directory`. `Open` returned nil error, but the expected file was absent. This is behavioral RED for the approved create-file behavior, not a compile or placeholder failure. The later JSON-content, `Read`, and reopen assertions were not reached because the test stops at the initial missing-file assertion.

## Next action
Test Agent independently reruns the approved creation test without modifying it; Senior reviews that evidence. No tests were weakened or skipped. Missing parent directories and concurrent opening remain outside this cycle.

## Developer implementation and GREEN evidence
`storage.Open` checks whether the path exists. For a missing path it writes a JSON snapshot with a non-nil empty task slice and `nextId` 1; for an existing path it leaves the file unchanged. Errors from path inspection, JSON encoding or file writing are returned.

Developer ran `go test -count=1 -run '^TestOpenCreatesMissingSnapshot$' -v ./internal/storage`: exit 0; `TestOpenCreatesMissingSnapshot` passed, including file existence, persisted JSON content, `Read`, and reopen/Read checks. Developer also ran `go test -count=1 ./...`: exit 0; `internal/domain` compiled and `internal/storage` tests passed. `internal/storage/store_test.go` was not modified. These checks cover only the approved missing-file behavior alongside current package tests; they do not validate missing parent directories, concurrent opening, or write failures.

## Acceptance
Discovered and failing for absent-file behavior before implementation, then focused test and existing storage tests pass independently. Other storage behavior remains separate cycles.

## Senior RED review and Developer handoff
Senior independently ran `go test -count=1 -run '^TestOpenCreatesMissingSnapshot$' -v ./internal/storage` at test commit `67e4e7d`: discovered test, exit 1, missing `snapshot.json` after Open. This confirms the requested file creation is absent; the subsequent JSON and reopen assertions have not yet executed. RED approved.

Developer: implement only missing-file creation under this contract, preserve existing valid files and approved tests, run the focused test and `go test -count=1 ./...`, record results here and commit. Then Test Agent independently reruns without altering tests.

## Independent Test Agent GREEN verification
At implementation commit `eae791d`, Test Agent independently ran `go test -count=1 -run '^TestOpenCreatesMissingSnapshot$' -v ./internal/storage`: exit 0; `TestOpenCreatesMissingSnapshot` passed. Test Agent also ran `go test -count=1 ./...`: exit 0; `internal/domain` compiled with no test files and `internal/storage` tests passed. No test or product files were modified during independent verification. This independently confirms the approved missing-file scenario and the current full Go test suite; it does not expand the scenario's stated coverage.
