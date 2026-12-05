# Issue 2: create an absent storage file

## From / To
Senior to Test Agent, then Senior review, Developer and independent Test Agent verification.

## Scope and contract
On a missing file in an existing writable directory, `storage.Open(path)` creates a valid JSON snapshot containing `tasks: []` and `nextId: 1`; `Read` and a new `Open`/`Read` return that empty snapshot. Existing files are preserved. Do not define behavior for missing parent directories or concurrent opening in this cycle. See `docs/architecture.md` and issue #2.

## Scenario
`TestOpenCreatesMissingSnapshot` in `internal/storage/store_test.go`: create a temporary directory, choose a nonexistent child, Open it, verify the file exists and decodes as the specified JSON with empty tasks and next ID 1, check Read and then reopen and Read. Tests must use observable behavior and preserve existing tests.

## Current state and evidence
Senior generated the named placeholder with TestGen v0.1.0; it is not behavioral RED. Existing Open only retains a path; it does not create a file. Previous valid-file read GREEN independently verified at `292ceff`.

## Next action
Test Agent replaces this placeholder with assertions, runs `go test -count=1 -run '^TestOpenCreatesMissingSnapshot$' -v ./internal/storage`, verifies actual intended failure and commits the test and updated handoff. Senior independently verifies RED before Developer implements minimum behavior. No tests may be weakened or skipped. Independent GREEN is required after implementation.

## Acceptance
Discovered and failing for absent-file behavior before implementation, then focused test and existing storage tests pass independently. Other storage behavior remains separate cycles.
