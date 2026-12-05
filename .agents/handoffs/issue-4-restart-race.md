# Issue 4: deletion restart and concurrent reads

## From / To
Senior to Test Agent, then Senior review; Developer only if actual behavior fails; independent Test Agent verification after a fix.

## Scenarios
`TestSoftDeleteSurvivesProcessRestart`: actual sequential helper processes using test binary and separate temp store path; writer creates and deletes a task and exits. Reader in a fresh process checks Get returns ErrNotFound, List excludes it/count zero, and underlying Store.Read retains deleted record with nonnil UTC deletion timestamp. Preserve helper output/errors and prevent recursive process launch. This tests normal process restart, not power-loss or concurrent processes.

`TestConcurrentListAndDeleteRemainConsistent`: real shared Store/Service and a bounded number of initially live tasks; launch concurrent delete operations on distinct IDs and concurrent List calls. For every successful List snapshot verify no deleted entries, ascending unique IDs, Count matches returned page when size accommodates all tasks, and metadata consistent; after all complete verify no live tasks, all tombstones persisted and no error. Run focused with `-race`. No shared-state data races in test itself; report errors through channels and inspect after workers complete. This covers one shared store, not separate processes/instances.

## State and next action
Senior generated two placeholders using verified TestGen v0.1.0; this is not RED. Test Agent implements scenarios, runs focused tests with race, records actual results and commits; if behavior already passes do not claim RED. Senior independently reviews before any necessary correction; do not modify product or existing tests. Independent GREEN after a fix is required.
