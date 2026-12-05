# Issue 2: concurrent use of one store

## From / To
Senior to Test Agent, then Senior review, Developer and independent Test Agent verification.

## Scope and scenario
`TestConcurrentUpdatesPreserveAllChanges`: use one `Store` backed by a temporary file. Release a bounded group of goroutines together; each successful `Update` increments `NextID` exactly once and concurrent `Read` calls must return valid snapshots. Collect all errors in the test goroutine. After all workers complete, assert the final next ID is 1 plus the number of updates and reopening yields the same value. Run with `go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage`. This requires one Store shared across callers; no inter-process or independent-instance lock is promised. Do not rely solely on race detector: lost updates are logical races even if Go reports no data race.

## Current state
Senior generated the named placeholder with TestGen v0.1.0; it was not behavioral RED. Test Agent completed the scenario in `internal/storage/store_test.go` without changing product code or previous tests. Update persistence and callback-error tests passed independently at `9584356`. Developer serialized `Read` and the full read-modify-write operation in `Update` with a mutex owned by each `Store` instance. The approved test was not changed during implementation.

## Test Agent RED evidence
Test Agent ran `go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage`: the test was discovered and the command exited 1. It failed at `store_test.go:323` because final `NextID` was 2, expected 25 after 24 updates; after reopening, `NextID` was still 2 instead of 25 (`store_test.go:338`). Concurrent `Read` calls completed without reported errors or invalid snapshots. There were no race-detector diagnostics; the observed failure is a logical lost-update race, which the final-value assertion is designed to catch. This does not claim an unsynchronized Go memory access was detected. The test verifies one Store shared by goroutines and does not cover separate Store instances or processes.

## TDD sequence
Senior independently verified and approved the behavioral RED before Developer implemented same-instance synchronization. The approved test was not changed. Independent verification after GREEN is pending.

## Senior RED review and Developer handoff
Senior independently ran the focused race command on `649e5fd`: exit 1; final and reopened NextID were 3 instead of 25, demonstrating lost updates. No memory race warning appeared; that does not make the logical result correct. RED approved before implementation.

## Developer GREEN evidence
Developer ran `go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage`: exit 0; `TestConcurrentUpdatesPreserveAllChanges` passed. Developer also ran `go test -race -count=1 ./...`: exit 0; `internal/domain` compiled and `internal/storage` tests passed under the race detector. The approved scenario verified all 24 updates were preserved, concurrent reads returned valid snapshots, and reopening retained the final value. Test source was not modified.

The mutex is local to one `Store` instance and serializes its reads and updates. This does not promise synchronization across separately opened Store instances or processes, as specified by the handoff contract.

## Next action
Test Agent independently reruns the focused race test and full race suite without editing tests; Senior reviews that evidence.
