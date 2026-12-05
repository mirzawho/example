# Issue 2: concurrent use of one store

## From / To
Senior to Test Agent, then Senior review, Developer and independent Test Agent verification.

## Scope and scenario
`TestConcurrentUpdatesPreserveAllChanges`: use one `Store` backed by a temporary file. Release a bounded group of goroutines together; each successful `Update` increments `NextID` exactly once and concurrent `Read` calls must return valid snapshots. Collect all errors in the test goroutine. After all workers complete, assert the final next ID is 1 plus the number of updates and reopening yields the same value. Run with `go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage`. This requires one Store shared across callers; no inter-process or independent-instance lock is promised. Do not rely solely on race detector: lost updates are logical races even if Go reports no data race.

## Current state
Senior generated the named placeholder with TestGen v0.1.0; it was not behavioral RED. Test Agent completed the scenario in `internal/storage/store_test.go` without changing product code or previous tests. Update persistence and callback-error tests passed independently at `9584356`. Store has no synchronization around read-modify-write.

## Test Agent RED evidence
Test Agent ran `go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage`: the test was discovered and the command exited 1. It failed at `store_test.go:323` because final `NextID` was 2, expected 25 after 24 updates; after reopening, `NextID` was still 2 instead of 25 (`store_test.go:338`). Concurrent `Read` calls completed without reported errors or invalid snapshots. There were no race-detector diagnostics; the observed failure is a logical lost-update race, which the final-value assertion is designed to catch. This does not claim an unsynchronized Go memory access was detected. The test verifies one Store shared by goroutines and does not cover separate Store instances or processes.

## Next actions
Senior independently verifies this behavioral RED before Developer implements minimal same-instance synchronization. The approved test must not be changed. Independent verification after GREEN is required.

## Senior RED review and Developer handoff
Senior independently ran the focused race command on `649e5fd`: exit 1; final and reopened NextID were 3 instead of 25, demonstrating lost updates. No memory race warning appeared; that does not make the logical result correct. RED approved. Developer: serialize each read-modify-write on the same Store instance, ensure Read and Update locking cannot deadlock, preserve approved tests, run the focused race command and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns without modifying tests.
