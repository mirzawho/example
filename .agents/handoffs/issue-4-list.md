# Issue 4: list filters and pagination

## From / To
Senior to Developer for compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract
See `docs/architecture.md` Issue #4 for `Filter`, `Page`, `List`, `ErrInvalidArgument`, inclusive bounds, defaults, sorting, filters, count, deleted exclusion and safe large-page behavior. Scope is List only; Delete is separate.

## Scenarios
`TestListFiltersLiveTasksInclusivelyInIDOrder`: use real temp Store with valid non-ID-sorted snapshot and varied timestamps/status including deleted tasks; verify no-filter returns all live tasks ordered ascending, completed true/false and optional from/to applied individually and combined, exact date boundary inclusivity, deleted excluded, and count/metadata reflect filtered live results. Use deterministic fixture times and fields.

`TestListPaginatesFilteredResults`: fixture >25 live items and deleted or nonmatching items; zero defaults return page 1/perPage 25; explicit small pages cover first/middle/last/out-of-range, correct total count before pagination, hasNext, no duplicates, and empty nonnil slice; verify perPage 100 allowed, negative page/perPage and perPage>100 and reversed dates yield `errors.Is(err, task.ErrInvalidArgument)`; max-int page returns empty without overflow or panic. Test valid equal date bounds separately. Verify storage errors in a later cycle.

## Current state
Senior generated two placeholders using verified TestGen v0.1.0; they are not RED. Developer added compile-ready `Filter`, `Page`, `ErrInvalidArgument`, and `List` with an explicit unimplemented error and no list behavior. `internal/task/service_test.go` was not changed.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Next action
Test Agent implements assertions, reports actual behavioral RED (or honest pass), updates handoff and commits. Senior independently verifies any RED before Developer implements minimal behavior; preserve tests. Then Test Agent independently reruns focused and race regression tests.
