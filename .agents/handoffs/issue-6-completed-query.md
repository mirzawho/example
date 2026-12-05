# Issue 6: completed query and OpenAPI consistency

## Senior review and GREEN handoff
Senior independently ran `go test ./internal/api -run '^(TestCompletionFilterAcceptsOnlyDocumentedValues|TestOpenAPIDocumentsRESTContract)$' -count=1 -v` at `6a73550`: six undocumented values returned 200 rather than 400, while documented values passed; OpenAPI schema was boolean without the required literal-null option. The targeted earlier test correction was explicitly approved. RED approved. Developer corrects query parsing and schema to the documented exact string enum without changing tests; run focused and full race suite, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`completed` query when present accepts exactly serialized `true`, `false`, or `null`; omitted and literal null mean no filter. Empty, `1`, `0`, `T`, `FALSE` and other spellings are invalid (400 JSON). Existing `strconv.ParseBool` currently accepts more than the documented contract, and OpenAPI currently declares only boolean even though literal `null` is accepted.

`TestCompletionFilterAcceptsOnlyDocumentedValues`: exercise valid and invalid query values over HTTP on actual SDK, verify status, response and no mutation; parse OpenAPI and assert query schema is string with enum `true`, `false`, `null` (wire values) and optional. Senior authorizes Test Agent to replace the old `TestOpenAPIDocumentsRESTContract` assertion that says boolean with assertion for this string enum, since a boolean-only schema incorrectly excludes required literal `null`; preserve other assertions. This fixes a contract error, not weakening the test.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; not RED. Test Agent implements assertions and specifically authorized OpenAPI test correction, records actual RED; Senior verifies before Developer fixes code and spec. Developer must not modify tests; independent GREEN and race suite follow.

## Test Agent RED evidence
Implemented the query acceptance test with a two-task persisted fixture. It checks valid filter results, error JSON/status for invalid wire values, and compares storage snapshots before and after each request when the expected response status is received. Also applied the Senior-approved correction to the existing OpenAPI assertion: the query schema must be a string with exactly the wire enum `true`, `false`, `null`, because a boolean schema cannot describe the literal `null`. No product code or OpenAPI document was changed.

Focused command: `go test ./internal/api -run '^(TestCompletionFilterAcceptsOnlyDocumentedValues|TestOpenAPIDocumentsRESTContract)$' -count=1 -v`

The test compiled and both test names were discovered. Actual failures:

```text
TestOpenAPIDocumentsRESTContract: completed filter schema type = boolean, want string
TestOpenAPIDocumentsRESTContract: completed filter enum = <nil>, want exactly [true false null] as strings

TestCompletionFilterAcceptsOnlyDocumentedValues/true                    PASS
TestCompletionFilterAcceptsOnlyDocumentedValues/false                   PASS
TestCompletionFilterAcceptsOnlyDocumentedValues/null_disables_filter   PASS
TestCompletionFilterAcceptsOnlyDocumentedValues/omitted_disables_filter PASS
TestCompletionFilterAcceptsOnlyDocumentedValues/empty: status 200, want 400
TestCompletionFilterAcceptsOnlyDocumentedValues/one: status 200, want 400
TestCompletionFilterAcceptsOnlyDocumentedValues/zero: status 200, want 400
TestCompletionFilterAcceptsOnlyDocumentedValues/uppercase_initial: status 200, want 400
TestCompletionFilterAcceptsOnlyDocumentedValues/uppercase_false: status 200, want 400
TestCompletionFilterAcceptsOnlyDocumentedValues/uppercase_true: status 200, want 400
FAIL github.com/mirzawho/example/internal/api
```

This is behavioral RED: the current handler accepts the additional boolean spellings, and the published OpenAPI schema has the wrong type and no enum. Invalid-input subtests stop at the unexpected status, so their response envelope and post-request unchanged-snapshot assertions were not reached in this RED run; they remain part of the test for the corrected behavior. `gofmt` and `git diff --check` completed successfully.

## Developer GREEN evidence
Developer changed the query parser to accept exactly one `completed` value, matching the literal `true`, `false`, or `null`. `null` and omission disable the filter; empty values, duplicates, `1`, `0`, and case variants return JSON 400. The OpenAPI query schema now uses `type: string` and enum `["true", "false", "null"]`. No tests were changed.

Focused command: `go test ./internal/api -run '^(TestCompletionFilterAcceptsOnlyDocumentedValues|TestOpenAPIDocumentsRESTContract)$' -count=1 -v`. Exit 0; both the exact accepted/rejected wire-value cases and the OpenAPI contract assertion passed. Invalid inputs left the stored snapshot unchanged.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

Next: Test Agent independently reruns the unchanged focused tests and full race suite.

## Independent Test Agent GREEN verification
At `22e5459` (`Enforce documented completion filter values`), I made no test or product changes. Both commands passed.

Focused command: `go test ./internal/api -run '^(TestCompletionFilterAcceptsOnlyDocumentedValues|TestOpenAPIDocumentsRESTContract)$' -count=1 -v`

```text
TestOpenAPIDocumentsRESTContract: PASS
TestCompletionFilterAcceptsOnlyDocumentedValues: PASS
  true, false, null, omitted, empty, 1, 0, T, FALSE, TRUE: PASS
ok  github.com/mirzawho/example/internal/api  0.264s
```

Full command: `go test -race -count=1 ./...`

```text
?    github.com/mirzawho/example/cmd/example       [no test files]
ok   github.com/mirzawho/example/internal/api      1.545s
?    github.com/mirzawho/example/internal/domain   [no test files]
ok   github.com/mirzawho/example/internal/server   3.129s
ok   github.com/mirzawho/example/internal/storage  4.549s
ok   github.com/mirzawho/example/internal/task     5.854s
```

The focused query and OpenAPI assertions passed, including the invalid-input response and unchanged-snapshot checks. The complete race-enabled Go suite passed.
