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
Public SDK contracts and decisions are recorded in `docs/architecture.md`. A TestGen placeholder exists in `internal/storage/store_test.go`. No product API or Go module has yet been created; neither placeholder failure nor a compile failure is behavioral RED.
## Relevant Files
`docs/architecture.md`, `docs/product.md`, `docs/testing.md`, `internal/storage/store_test.go`, `.agents/protocols/tdd.md` and this handoff. Planned API packages: `internal/domain`, `internal/storage`.
## Approved Requirements
JSON storage must read the task fields and preserve the incremental next ID. The approved technical contract uses `storage.Open(path)` and `Store.Read()` with `domain.Snapshot` (`Tasks`, `NextID`). The first read must not rewrite the existing file.
## Test Scenarios
`TestReadExistingSnapshot`: create a temporary existing valid JSON file with `nextId` 2 and one task (ID 1, nonempty text, false completed/deleted, valid `createdAt`, null `completedAt` and `deletedAt`). Open it and read the snapshot. Verify the returned next ID and every task field against the fixture, and compare the file bytes before and after the operation. Use the approved JSON keys from `docs/architecture.md`. Keep this cycle limited to the valid existing-file case.
## Completed Work
Senior documented both SDK contracts and generated the named placeholder with official TestGen v0.1.0; no assertion or product code was written.
## Test Evidence
TestGen reported `Created TestReadExistingSnapshot`. `GO111MODULE=off go test -count=1 -run '^TestReadExistingSnapshot$' ./internal/storage` discovered the test and exited 1 at the intentional `t.Fatal("test not implemented")`; it is not behavioral RED. No behavioral product test has been executed in this step; no module or product API currently exists.
## Decisions
One shared store instance per process; no inter-process locking guarantee. Defaults and further edge cases are outside this first cycle. See architecture for remaining contracts and decisions.
## Blockers
A valid behavioral RED requires the test and its API surface to compile. If the absent module/types prevent compilation, report that honestly and coordinate a separate minimal compile-ready API surface from Developer without implementing the behavior. Then run the real assertion and confirm the test is discovered and fails for the expected observable behavior. Do not claim a compiler error or intentional placeholder as RED.
## Git Commit
See the commit containing this handoff; avoid embedding a self-referential hash.
## Next Action
Test Agent replaces the placeholder with fixture and assertions, runs the focused test, records command and actual outcome, updates this handoff and commits. Senior reviews the resulting behavioral RED before Developer implements behavior.
## Acceptance Criteria
The test exercises actual `Open` and `Read`, checks every field and the unchanged file, is discovered and fails for the intended missing behavior rather than compilation or placeholder failure. No unrelated scenarios or product functionality are included in this cycle.
