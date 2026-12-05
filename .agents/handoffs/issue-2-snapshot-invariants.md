# Issue 2: snapshot identifier invariants

## From / To
Senior to Test Agent, then Senior review, Developer for GREEN and independent Test Agent verification.

## Contract and scope
`docs/architecture.md` specifies required non-null `tasks` array and positive integer `nextId`, positive unique IDs across all records including deleted ones, and `nextId` strictly greater than every ID. `Read` and `Update` reject invalid stored snapshots without modifying bytes or executing callback; Update also rejects invalid results after callback and preserves previous bytes. Syntax errors remain errors. No extra business validation of text or timestamps and no full JSON schema are introduced here.

## Scenarios
`TestRejectInvalidStoredSnapshotsWithoutMutation`: table of `{}`, `null`, missing/null tasks, missing/zero/negative nextId, zero or negative ID, duplicate ID (including deleted record), and nextId equal to or less than a stored ID. Use syntactically valid fixtures. For each, `Open` if it succeeds followed by `Read` and `Update` must return errors; callback must not execute and bytes must remain unchanged. The current contract allows `Open` to defer validation to Read/Update; do not require Open itself to validate. Include a valid empty snapshot and a valid noncontiguous/deleted-record snapshot in existing or new subtests to avoid rejecting legitimate states.

`TestRejectInvalidSnapshotUpdatesWithoutMutation`: start valid; callbacks separately create nil tasks, duplicate/zero IDs, or nextId at/below max; each Update returns error and leaves file bytes and a subsequent Read unchanged. Construct independent fixtures per case. Avoid weakening existing tests.

## Current state
Senior generated the two placeholders with verified TestGen v0.1.0; the placeholders were not RED. Test Agent completed the scenarios and byte-comparison helper in `internal/storage/store_test.go` without changing product code or previous tests. Developer implemented the approved stored-snapshot and callback-result checks in `internal/storage/store.go`; test source was not modified.

## Test Agent RED evidence
Test Agent ran `go test -count=1 -run '^Test(RejectInvalidStoredSnapshotsWithoutMutation|RejectInvalidSnapshotUpdatesWithoutMutation)$' -v ./internal/storage`: both named tests were discovered and the command exited 1. For stored snapshots, the empty object, `null`, missing/null `tasks`, missing/zero/negative `nextId`, zero/negative deleted IDs, duplicate IDs including a deleted record, and `nextId` equal to or below a deleted task ID were accepted by `Read` and `Update`: both returned nil errors, the callback ran, and `Update` rewrote the original bytes. The fractional `nextId` case correctly produced a JSON decode error; the valid empty and valid noncontiguous/deleted-record controls passed. For invalid callback results, all five cases (nil tasks, zero ID, duplicate ID, nextId equal to max, nextId below max) returned nil from `Update`, changed the file bytes, and left the invalid snapshot visible to subsequent `Read`.

The focused command's failures were behavioral, not compilation or placeholder failures. All relevant assertions ran; no downstream assertions were skipped. At the RED commit `Open` succeeded and left fixture bytes unchanged, so validation was exercised in `Read`/`Update`, as allowed by contract. RED showed stored snapshot and callback-result validation were absent. No extra text/time schema validation is requested.

## Senior review and Developer handoff
Senior independently ran `go test -count=1 -run '^TestRejectInvalid(StoredSnapshots|SnapshotUpdates)WithoutMutation$' ./internal/storage` at `a1ba5d3`; it exited 1, demonstrating missing validation and unwanted rewrite, while valid controls and fractional number rejection were reviewed in the test. RED was approved before implementation.

## Developer GREEN evidence
Developer ran `go test -race -count=1 -run '^Test(RejectInvalidStoredSnapshotsWithoutMutation|RejectInvalidSnapshotUpdatesWithoutMutation)$' -v ./internal/storage`: exit 0; all stored-snapshot invalid/valid controls and callback-result cases passed. Developer also ran `go test -race -count=1 ./...`: exit 0; all package tests passed under the race detector. The scenarios verify invalid persisted data returns errors without byte changes or callback execution, invalid callback results preserve the prior file and readable snapshot, and valid empty/noncontiguous snapshots including deleted tasks remain accepted. Test source was not modified.

Validation is limited to the specified array, next ID and task ID invariants. Text/timestamp rules, full JSON schema validation, independent Store instances and cross-process synchronization are outside this cycle.

## Next action
Senior reviews the independent GREEN evidence below. The cycle remains limited to the specified snapshot invariants.

## Independent Test Agent GREEN verification
At implementation commit `6189c37`, Test Agent independently ran `go test -race -count=1 -run '^Test(RejectInvalidStoredSnapshotsWithoutMutation|RejectInvalidSnapshotUpdatesWithoutMutation)$' -v ./internal/storage`: exit 0; both approved tests and every subtest passed. Test Agent also ran `go test -race -count=1 ./...`: exit 0; `internal/domain` compiled with no test files and `internal/storage` tests passed under the race detector. No test or product files were modified during independent verification. This independently confirms the specified persisted and callback-result invariant cases, preserved file contents on rejection, and the valid snapshot controls.
