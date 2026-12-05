# Handoff: Issue 2, read existing snapshot

## Issue
[Issue #2](https://github.com/mirzawho/example/issues/2), branch `codex/issue-2-storage`.
## From Agent
Senior Agent.
## To Agent
Developer Agent.
## Objective
Verify the first small storage behavior: open an existing valid snapshot and read its contents without changing the file.
## Scope
Only valid existing JSON and its read behavior; no product implementation or assertions in the Senior step. Missing-file creation, persistence writes, invalid data, concurrency, restart and HTTP interfaces are subsequent work.
## Current State
Public SDK contracts and decisions are recorded in `docs/architecture.md`. The compile-ready module and API surface were added in commit `c34c4de`; `storage.Read` intentionally returns `storage read not implemented`. The TestGen placeholder has been completed with a fixture and behavior assertions in `internal/storage/store_test.go`.
## Relevant Files
`docs/architecture.md`, `docs/product.md`, `docs/testing.md`, `internal/storage/store_test.go`, `.agents/protocols/tdd.md` and this handoff. Planned API packages: `internal/domain`, `internal/storage`.
## Approved Requirements
JSON storage must read the task fields and preserve the incremental next ID. The approved technical contract uses `storage.Open(path)` and `Store.Read()` with `domain.Snapshot` (`Tasks`, `NextID`). The first read must not rewrite the existing file.
## Test Scenarios
`TestReadExistingSnapshot`: create a temporary existing valid JSON file with `nextId` 2 and one task (ID 1, nonempty text, false completed/deleted, valid `createdAt`, null `completedAt` and `deletedAt`). Open it and read the snapshot. Verify the returned next ID and every task field against the fixture, and compare the file bytes before and after the operation. Use the approved JSON keys from `docs/architecture.md`. Keep this cycle limited to the valid existing-file case.
## Completed Work
Senior documented both SDK contracts and generated the named placeholder with official TestGen v0.1.0; no assertion or product code was written.
## Test Evidence
TestGen reported `Created TestReadExistingSnapshot` in the previous handoff. In module mode, Test Agent observed discovery and a failure from the unimplemented `Read` operation. Senior independently ran `go test -count=1 -run '^TestReadExistingSnapshot$' -v ./internal/storage`: exit 1, `=== RUN TestReadExistingSnapshot`, then `store_test.go:35: read existing snapshot: storage read not implemented`. The test compiled and exercised the public API against a real fixture; `Open` currently only stores the path and `Read` returns a deliberate unimplemented error without reading the file. The failure shows the required successful read is absent, not a TestGen placeholder or compilation failure. Later field and unchanged-file assertions exist but have not yet been reached. Senior accepts this behavioral RED for this narrowly scoped cycle.
## Decisions
One shared store instance per process; no inter-process locking guarantee. Defaults and further edge cases are outside this first cycle. See architecture for remaining contracts and decisions.
## Blockers
None for this cycle. The test/API compile-ready surface is available and the test discovery plus expected behavioral RED are verified in module mode. Do not use the historical `GO111MODULE=off` command for this module.
## Git Commit
See the commit containing this handoff; avoid embedding a self-referential hash.
## Next Action
Developer implements the minimum valid existing-file read behavior in `internal/storage/store.go` using the approved contract, without changing, removing, skipping or weakening the approved test. Run `go test -count=1 -run '^TestReadExistingSnapshot$' -v ./internal/storage`, record the actual result, update this handoff and commit. Then Test Agent independently reruns the approved test without modifying it; Senior reviews the evidence. Missing-file creation, write behavior and other scenarios remain separate cycles.
## Acceptance Criteria
GREEN requires the approved test to be discovered and pass, including every field and the unchanged-file checks. No unrelated scenarios or product functionality are included in this cycle; this cycle alone does not establish persistence writes, concurrency or complete storage.
