# Issue 4: list filters and pagination

## Senior review and GREEN handoff
Senior found and approved correction of two inconsistent pagination test expectations at `2c42de4`: compare disjoint pages of the same size, and expect only the first 25 of 30 equal-bound results on the default page. Senior independently reran the focused tests; the List stub causes behavioral failures in all filter subtests and the first pagination call, while later pagination checks were not reached. RED approved. Developer implements only the approved List contract without changing tests; run focused tests and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Developer for compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract
See `docs/architecture.md` Issue #4 for `Filter`, `Page`, `List`, `ErrInvalidArgument`, inclusive bounds, defaults, sorting, filters, count, deleted exclusion and safe large-page behavior. Scope is List only; Delete is separate.

## Scenarios
`TestListFiltersLiveTasksInclusivelyInIDOrder`: use real temp Store with valid non-ID-sorted snapshot and varied timestamps/status including deleted tasks; verify no-filter returns all live tasks ordered ascending, completed true/false and optional from/to applied individually and combined, exact date boundary inclusivity, deleted excluded, and count/metadata reflect filtered live results. Use deterministic fixture times and fields.

`TestListPaginatesFilteredResults`: fixture >25 live items and deleted or nonmatching items; zero defaults return page 1/perPage 25; explicit small pages cover first/middle/last/out-of-range, correct total count before pagination, hasNext, no duplicates, and empty nonnil slice; verify perPage 100 allowed, negative page/perPage and perPage>100 and reversed dates yield `errors.Is(err, task.ErrInvalidArgument)`; max-int page returns empty without overflow or panic. Test valid equal date bounds separately. Verify storage errors in a later cycle.

## Current state
Senior generated two placeholders using verified TestGen v0.1.0; they were not RED. Developer added compile-ready `Filter`, `Page`, `ErrInvalidArgument`, and `List` with an explicit unimplemented error and no list behavior. At that point, `internal/task/service_test.go` had not been changed; Test Agent has now replaced the scaffolds below.

Test Agent replaced both scaffolds with real fixtures and assertions in `internal/task/service_test.go`. The filtering fixture is JSON-marshaled from a valid snapshot whose tasks are intentionally out of ID order, with deterministic timestamps, completed/incomplete states, and a deleted task. The pagination fixture includes 30 matching live tasks, a matching deleted task, and a live nonmatching task.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Next action
Focused command: `go test -count=1 -run '^Test(ListFiltersLiveTasksInclusivelyInIDOrder|ListPaginatesFilteredResults)$' -v ./internal/task`. It exited 1. All seven filtering subtests failed on their first `List` call with `task list not implemented`; the pagination test failed on its default-page call with the same error. These are behavioral failures from the deliberate implementation stub, not compilation errors or placeholder failures.

Senior review found two expectation contradictions in the initial test commit. The no-argument default page covers IDs 1–25, so it overlaps the middle (page 2, size 12) and last (page 3, size 12) pages; duplicate detection now uses an additional first (page 1, size 12) result with the same size as the middle and last pages. Equal date bounds retain `Count=30` and `HasNext=true`, while their default page expects IDs 1–25 rather than all 30. These corrections preserve the contract and strengthen the pagination assertions.

After those corrections, the same focused command was rerun and exited 1 with the same behavioral stub error: all seven filtering subtests fail at their first `List` call, and pagination fails at its default-page call. The reviewed assertion paths remain beyond the stub's early return and require GREEN verification once List is implemented.

The first pagination call fails fast, so explicit page slices and metadata, out-of-range empty slice, duplicate detection, `perPage=100`, equal-bound pagination, max-int overflow handling, and invalid-argument assertions did not run. Those remain assertions to verify after the Developer implements List. No product files were changed.

Next: Senior independently reviews this RED before Developer implements the minimal List behavior; preserve tests. Then Test Agent independently reruns focused and race regression tests.
