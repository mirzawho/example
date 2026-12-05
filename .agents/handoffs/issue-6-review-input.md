# Issue 6: malformed query and exact body keys

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^Test(RejectMalformedAndDuplicateRESTQueries|RejectCaseVariantRESTBodyKeys)$' ./internal/api` at `a6518f7`: invalid percent encoding and duplicate query names were accepted, including mutations, and case-variant body keys were accepted. Some tests show changed stored bytes. RED approved. Developer implements approved query and exact-key checks and documents duplicate policy in OpenAPI without changing tests; run focused tests and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenarios
`docs/product.md` requires strict case-sensitive known JSON body keys and rejects malformed percent-encoding or any duplicated query name across all REST routes, including unknown duplicate names, with 400 JSON and no data mutation. `TestRejectMalformedAndDuplicateRESTQueries`: real Task Service/Store and HTTP; malformed percent escapes in completed, createdFrom and query key, and duplicates of each of createdFrom/createdTo/completed/page/perpage plus unknown query name; include GET collection and mutating POST/PATCH/DELETE paths. Validate 400 JSON error and byte-for-byte unchanged snapshot per case. Valid ordinary queries must remain accepted. Do not rely on a client that rejects malformed URL before sending; prove requests reach handler (set RawQuery where needed).

`TestRejectCaseVariantRESTBodyKeys`: real HTTP POST, PATCH item and PATCH completion with case variants `TEXT`, `Text`, `COMPLETED`, `Completed` including bodies containing otherwise valid keys; assert 400 JSON and unchanged snapshot; proper lowercase keys still work in control cases. No task assertions or product implementation by Senior.

## State and next action
Senior created scaffolds with verified TestGen v0.1.0; not RED. Test Agent adds assertions and reports actual failures; Senior independently verifies before Developer fixes parsing via `url.ParseQuery`, rejects duplicates consistently, enforces exact allowed JSON keys, and updates `docs/openapi.json` descriptions to specify policy. Preserve tests. Test Agent independently reruns focused and race suite. Senior runs independent OpenAPI validator, vet and full suite.

## Test Agent RED evidence
Implemented the two HTTP test scenarios using a real file-backed Store and `httptest.Server`. Malformed query strings are installed directly in `URL.RawQuery` so the client sends them to the handler. Each rejected-query/body case checks for a JSON 400 and compares persisted bytes with the original fixture; ordinary query and lowercase-body controls cover GET, POST, PATCH and DELETE. No product or OpenAPI document was changed.

Focused command: `go test ./internal/api -run '^(TestRejectMalformedAndDuplicateRESTQueries|TestRejectCaseVariantRESTBodyKeys)$' -count=1 -v`

Both tests compiled and were discovered. Actual results:

```text
Malformed `completed=%ZZ`, `createdFrom=%ZZ`, and `%ZZ=value`: each returned 200, want 400.
Duplicate `createdFrom`, `createdTo`, `page`, `perpage`, and unknown `extra`: each returned 200, want 400.
Duplicate `completed=true&completed=false`: passed with 400.
Duplicate unknown query on POST, PATCH, and DELETE: returned 201, 200, and 200 respectively, want 400; each request changed the persisted snapshot.
Ordinary GET, POST, PATCH, and DELETE query controls: passed.

Case-variant body keys (`TEXT`, `Text`, `COMPLETED`, `Completed`) on POST, PATCH, and PATCH completion: all returned success (201 for POST, 200 for PATCH) instead of 400. The tests observed persisted mutations for the successful POST/PATCH requests.
Lowercase POST, PATCH, and completion body controls: passed.
FAIL github.com/mirzawho/example/internal/api
```

This is behavioral RED, not a compile or placeholder failure. Error-envelope assertions and byte-for-byte nonmutation checks ran for the invalid cases; the outputs show mutation where invalid input was accepted by POST/PATCH/DELETE. The already-implemented duplicate-completed rejection is recorded as passing rather than claimed as a failure. `gofmt` and `git diff --check` completed successfully.
