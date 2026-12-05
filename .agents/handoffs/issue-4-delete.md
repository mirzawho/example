# Issue 4: soft deletion and storage errors

## From / To
Senior to Developer for compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenarios
See `docs/architecture.md` Issue #4. `Delete(id int64) (domain.Task,error)` atomically marks a live task deleted with UTC DeletedAt, preserves other fields, returns the deleted task, and returns `ErrNotFound` on missing/nonpositive/already-deleted IDs. Deleted records remain in storage but Get and List hide them. Storage errors are returned.

`TestDeleteRetainsTaskAndHidesItPersistently`: create two tasks in actual temp Store, delete one, assert all returned fields preserved except Deleted/DeletedAt and timestamp lies between before/after UTC; Get returns ErrNotFound, List excludes it and counts correctly; inspect Store snapshot and reopen, verify deleted record remains and unchanged other record; deleting again, missing, zero, negative IDs returns ErrNotFound and does not change file bytes. Test first and subsequent deletions separately.

`TestListAndDeletePropagateStorageErrors`: replace file with syntactically corrupt JSON; verify List with valid args and Delete return actual storage JSON error (not ErrNotFound), and corrupt bytes unchanged. This tests one concrete failure, not all IO errors.

## Current state
Senior generated two placeholders with verified TestGen v0.1.0; they are not RED. Developer added only the compile-ready `Delete` method with an explicit unimplemented error and no deletion behavior. `internal/task/service_test.go` was not changed.

## Compile-ready API evidence
Developer ran `go test -run '^$' ./...`: exit 0. `internal/domain` compiled with no test files; `internal/storage` and `internal/task` test packages compiled with no tests run. This confirms compile readiness only; it is neither behavioral RED nor GREEN.

## Next action
Test Agent implements assertions and reports actual RED/pass; Senior independently verifies any RED before Developer implements minimum behavior. No weakening tests; independent GREEN and race suite follow.
