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
Public SDK contracts and decisions are recorded in `docs/architecture.md`. The compile-ready module and API surface were added in commit `c34c4de`; the approved read behavior is now implemented in `internal/storage/store.go`. The TestGen placeholder was completed with a fixture and behavior assertions in `internal/storage/store_test.go` and was not changed during implementation.
## Relevant Files
`docs/architecture.md`, `docs/product.md`, `docs/testing.md`, `internal/storage/store_test.go`, `.agents/protocols/tdd.md` and this handoff. Planned API packages: `internal/domain`, `internal/storage`.
## Approved Requirements
JSON storage must read the task fields and preserve the incremental next ID. The approved technical contract uses `storage.Open(path)` and `Store.Read()` with `domain.Snapshot` (`Tasks`, `NextID`). The first read must not rewrite the existing file.
## Test Scenarios
`TestReadExistingSnapshot`: create a temporary existing valid JSON file with `nextId` 2 and one task (ID 1, nonempty text, false completed/deleted, valid `createdAt`, null `completedAt` and `deletedAt`). Open it and read the snapshot. Verify the returned next ID and every task field against the fixture, and compare the file bytes before and after the operation. Use the approved JSON keys from `docs/architecture.md`. Keep this cycle limited to the valid existing-file case.
## Completed Work
Senior documented both SDK contracts and generated the named placeholder with official TestGen v0.1.0; Test Agent added the fixture and assertions and Senior approved the behavioral RED. Developer implemented reading and unmarshalling an existing snapshot without writing to the file.
## Test Evidence
Before implementation, Senior independently ran `go test -count=1 -run '^TestReadExistingSnapshot$' -v ./internal/storage`: exit 1 at `store_test.go:35` with `storage read not implemented`. This confirmed behavioral RED; later field and unchanged-file assertions had not yet been reached.

After implementation, Developer ran `go test -count=1 -run '^TestReadExistingSnapshot$' -v ./internal/storage`: exit 0, `TestReadExistingSnapshot` passed. Developer also ran `go test ./...`: exit 0; `internal/domain` compiled with no test files and `internal/storage` passed. The approved test checked `NextID`, all task fields, and unchanged file bytes. Test source was not modified. These results validate only the existing valid snapshot read scenario; missing files, malformed JSON, writes, concurrency, restart and interfaces remain untested.

Test Agent independently reran the approved test on commit `7743ef1` without modifying tests or product code: `go test -count=1 -run '^TestReadExistingSnapshot$' -v ./internal/storage` exited 0 and printed `--- PASS: TestReadExistingSnapshot`. Test Agent also ran `go test ./...`, which exited 0 (`internal/domain` has no test files; `internal/storage` passed from cache). These are independent GREEN results for this approved test set.
## Decisions
One shared store instance per process; no inter-process locking guarantee. Defaults and further edge cases are outside this first cycle. See architecture for remaining contracts and decisions.
## Blockers
None for this cycle. The test/API compile-ready surface is available and the test discovery plus expected behavioral RED are verified in module mode. Do not use the historical `GO111MODULE=off` command for this module.
## Git Commit
See the commit containing this handoff; avoid embedding a self-referential hash.
## Next Action
Senior reviews the independent GREEN evidence. Missing-file creation, write behavior and other scenarios remain separate cycles.
## Acceptance Criteria
GREEN requires the approved test to be discovered and pass, including every field and the unchanged-file checks. No unrelated scenarios or product functionality are included in this cycle; this cycle alone does not establish persistence writes, concurrency or complete storage.
