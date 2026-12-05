# Issue 4: deletion restart and concurrent reads

## From / To
Senior to Test Agent, then Senior review; Developer only if actual behavior fails; independent Test Agent verification after a fix.

## Scenarios
`TestSoftDeleteSurvivesProcessRestart`: actual sequential helper processes using test binary and separate temp store path; writer creates and deletes a task and exits. Reader in a fresh process checks Get returns ErrNotFound, List excludes it/count zero, and underlying Store.Read retains deleted record with nonnil UTC deletion timestamp. Preserve helper output/errors and prevent recursive process launch. This tests normal process restart, not power-loss or concurrent processes.

`TestConcurrentListAndDeleteRemainConsistent`: real shared Store/Service and a bounded number of initially live tasks; launch concurrent delete operations on distinct IDs and concurrent List calls. For every successful List snapshot verify no deleted entries, ascending unique IDs, Count matches returned page when size accommodates all tasks, and metadata consistent; after all complete verify no live tasks, all tombstones persisted and no error. Run focused with `-race`. No shared-state data races in test itself; report errors through channels and inspect after workers complete. This covers one shared store, not separate processes/instances.

## State and next action
Senior generated two placeholders using verified TestGen v0.1.0; this is not RED. Test Agent implemented both scenarios in `internal/task/service_test.go` without changing product code or existing tests.

## Test Agent execution evidence
Focused command: `go test -race -count=1 -run '^Test(SoftDeleteSurvivesProcessRestart|ConcurrentListAndDeleteRemainConsistent)$' -v ./internal/task`. Exit 0; both tests passed on the first run. This is a pass, not behavioral RED.

The restart test ran separate writer and reader helper processes against one temp store path. The reader verified Get returns `ErrNotFound`, List returns zero visible tasks, and raw Store.Read contains the deleted task with UTC `DeletedAt` and expected `NextID`.

The concurrency test seeded 12 live tasks, then concurrently ran 12 distinct Delete operations and 60 List calls through the same Store/Service under the race detector. Each List result was checked for page metadata, Count equal to returned task count for `perPage=100`, no deleted entries, unique ascending IDs; after workers finished, List was empty and all 12 persisted entries were tombstones. This tests one shared store instance and normal process restart only; it does not claim multi-process concurrency or power-loss durability.

No product changes were made. Senior independently reviews the scenario and evidence; no implementation change is requested by this passing run.
