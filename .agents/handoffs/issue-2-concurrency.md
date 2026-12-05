# Issue 2: concurrent use of one store

## From / To
Senior to Test Agent, then Senior review, Developer and independent Test Agent verification.

## Scope and scenario
`TestConcurrentUpdatesPreserveAllChanges`: use one `Store` backed by a temporary file. Release a bounded group of goroutines together; each successful `Update` increments `NextID` exactly once and concurrent `Read` calls must return valid snapshots. Collect all errors in the test goroutine. After all workers complete, assert the final next ID is 1 plus the number of updates and reopening yields the same value. Run with `go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage`. This requires one Store shared across callers; no inter-process or independent-instance lock is promised. Do not rely solely on race detector: lost updates are logical races even if Go reports no data race.

## Current state
Senior generated the named placeholder with TestGen v0.1.0; it is not RED. Update persistence and callback-error tests passed independently at `9584356`. Store currently has no synchronization around read-modify-write.

## Next actions
Test Agent implements only this scenario, runs it with race detection and records observed results. If it passes, do not manufacture a failure; notify Senior for contract/code review and additional evidence. If it fails, explain precisely the observed behavior; commit the test and handoff, then Senior independently verifies RED before Developer implements minimal locking. Independent verification after GREEN is required.
