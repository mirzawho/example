# Handoff: Issue 2, read existing snapshot

## Issue
[Issue #2](https://github.com/mirzawho/example/issues/2), branch `codex/issue-2-storage`.
## From Agent
Senior Agent.
## To Agent
Test Agent; coordinator to arrange the minimal compile-ready contract surface with Developer when needed.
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
TestGen reported `Created TestReadExistingSnapshot` in the previous handoff. The earlier command `GO111MODULE=off go test -count=1 -run '^TestReadExistingSnapshot$' ./internal/storage` is stale now that `go.mod` exists: rerunning it exits during package setup because module imports cannot be resolved in GOPATH mode, so it does not discover or exercise the test. In module mode, `go test -list '^TestReadExistingSnapshot$' ./internal/storage` prints `TestReadExistingSnapshot` and exits 0. Focused RED command: `go test -count=1 -run '^TestReadExistingSnapshot$' ./internal/storage`; it exits 1 with `store_test.go:35: read existing snapshot: storage read not implemented`. This is a behavioral RED: the test compiled, was discovered, opened the existing fixture, and failed at the expected `Read` behavior, not at compilation or a placeholder. The fixture assertions cover `NextID`, all task fields including null timestamps, and byte-for-byte unchanged file contents; execution currently reaches the `Read` error before later assertions.
## Decisions
One shared store instance per process; no inter-process locking guarantee. Defaults and further edge cases are outside this first cycle. See architecture for remaining contracts and decisions.
## Blockers
None for this cycle. The test/API compile-ready surface is available and the test discovery plus expected behavioral RED are verified in module mode. Do not use the historical `GO111MODULE=off` command for this module.
## Git Commit
See the commit containing this handoff; avoid embedding a self-referential hash.
## Next Action
Senior reviews the resulting behavioral RED before Developer implements behavior.
## Acceptance Criteria
The test exercises actual `Open` and `Read`, checks every field and the unchanged file, is discovered and fails for the intended missing behavior rather than compilation or placeholder failure. No unrelated scenarios or product functionality are included in this cycle.
