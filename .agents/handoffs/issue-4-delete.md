# Issue 4: soft deletion and storage errors

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^Test(DeleteRetainsTaskAndHidesItPersistently|ListAndDeletePropagateStorageErrors)$' -v ./internal/task` at `2c180d3`: Delete failed on its unimplemented error and did not propagate the JSON error; List's JSON error handling passed. Later deletion assertions did not run. RED approved. Developer implements only the approved Delete contract without changing tests; run focused tests and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Developer for compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenarios
See `docs/architecture.md` Issue #4. `Delete(id int64) (domain.Task,error)` atomically marks a live task deleted with UTC DeletedAt, preserves other fields, returns the deleted task, and returns `ErrNotFound` on missing/nonpositive/already-deleted IDs. Deleted records remain in storage but Get and List hide them. Storage errors are returned.

`TestDeleteRetainsTaskAndHidesItPersistently`: create two tasks in actual temp Store, delete one, assert all returned fields preserved except Deleted/DeletedAt and timestamp lies between before/after UTC; Get returns ErrNotFound, List excludes it and counts correctly; inspect Store snapshot and reopen, verify deleted record remains and unchanged other record; deleting again, missing, zero, negative IDs returns ErrNotFound and does not change file bytes. Test first and subsequent deletions separately.

`TestListAndDeletePropagateStorageErrors`: replace file with syntactically corrupt JSON; verify List with valid args and Delete return actual storage JSON error (not ErrNotFound), and corrupt bytes unchanged. This tests one concrete failure, not all IO errors.

## Current state
Senior generated two placeholders with verified TestGen v0.1.0; they were not RED. Developer added only the compile-ready `Delete` method with an explicit unimplemented error and no deletion behavior. Test Agent has now filled the two scaffolds in `internal/task/service_test.go` without changing product code.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Test Agent RED evidence
Focused command: `go test -count=1 -run '^Test(DeleteRetainsTaskAndHidesItPersistently|ListAndDeletePropagateStorageErrors)$' -v ./internal/task`. It exited 1 with behavioral failures, not compile or placeholder failures.

`TestDeleteRetainsTaskAndHidesItPersistently` stopped at its first Delete call with `task delete not implemented`; therefore the assertions for returned fields/timestamp, Get/List hiding, persisted snapshot and reopen, repeated deletion, invalid IDs and unchanged bytes were not reached in this RED run. They remain in the test for the implementation/GREEN run.

In `TestListAndDeletePropagateStorageErrors`, List correctly returned a `*json.SyntaxError` and the corrupt bytes remained unchanged, so those assertions passed. Delete returned the actual implementation stub error `task delete not implemented` instead of propagating the JSON syntax error, causing the behavioral failure. No product files were changed.

## Next action
Senior independently reviews this RED before Developer implements minimum Delete behavior. Preserve tests; Test Agent will independently run focused and race regression tests after implementation.
