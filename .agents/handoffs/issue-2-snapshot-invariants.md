# Issue 2: snapshot identifier invariants

## From / To
Senior to Test Agent, then Senior review, Developer for GREEN and independent Test Agent verification.

## Contract and scope
`docs/architecture.md` specifies required non-null `tasks` array and positive integer `nextId`, positive unique IDs across all records including deleted ones, and `nextId` strictly greater than every ID. `Read` and `Update` reject invalid stored snapshots without modifying bytes or executing callback; Update also rejects invalid results after callback and preserves previous bytes. Syntax errors remain errors. No extra business validation of text or timestamps and no full JSON schema are introduced here.

## Scenarios
`TestRejectInvalidStoredSnapshotsWithoutMutation`: table of `{}`, `null`, missing/null tasks, missing/zero/negative nextId, zero or negative ID, duplicate ID (including deleted record), and nextId equal to or less than a stored ID. Use syntactically valid fixtures. For each, `Open` if it succeeds followed by `Read` and `Update` must return errors; callback must not execute and bytes must remain unchanged. The current contract allows `Open` to defer validation to Read/Update; do not require Open itself to validate. Include a valid empty snapshot and a valid noncontiguous/deleted-record snapshot in existing or new subtests to avoid rejecting legitimate states.

`TestRejectInvalidSnapshotUpdatesWithoutMutation`: start valid; callbacks separately create nil tasks, duplicate/zero IDs, or nextId at/below max; each Update returns error and leaves file bytes and a subsequent Read unchanged. Construct independent fixtures per case. Avoid weakening existing tests.

## State and next action
Senior generated the two placeholders with verified TestGen v0.1.0; this is not RED. Test Agent completes these two tests, runs focused tests, records observed results and commits. Senior independently checks any behavioral RED before Developer implements minimal validation. Do not invent RED if the behavior already passes. Developer must leave rejected bytes untouched and avoid full schema expansion; then independent Test Agent verifies focused tests and regression/race suite unchanged.
