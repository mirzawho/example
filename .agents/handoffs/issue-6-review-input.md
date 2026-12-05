# Issue 6: malformed query and exact body keys

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^Test(RejectMalformedAndDuplicateRESTQueries|RejectCaseVariantRESTBodyKeys)$' ./internal/api` at `a6518f7`: invalid percent encoding and duplicate query names were accepted, including mutations, and case-variant body keys were accepted. Some tests show changed stored bytes. RED approved. Developer implements approved query and exact-key checks and documents duplicate policy in OpenAPI without changing tests; run focused tests and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests.

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenarios
`docs/product.md` requires strict case-sensitive known JSON body keys and rejects malformed percent-encoding or any duplicated query name across all REST routes, including unknown duplicate names, with 400 JSON and no data mutation. `TestRejectMalformedAndDuplicateRESTQueries`: real Task Service/Store and HTTP; malformed percent escapes in completed, createdFrom and query key, and duplicates of each of createdFrom/createdTo/completed/page/perpage plus unknown query name; include GET collection and mutating POST/PATCH/DELETE paths. Validate 400 JSON error and byte-for-byte unchanged snapshot per case. Valid ordinary queries must remain accepted. Do not rely on a client that rejects malformed URL before sending; prove requests reach handler (set RawQuery where needed).

`TestRejectCaseVariantRESTBodyKeys`: real HTTP POST, PATCH item and PATCH completion with case variants `TEXT`, `Text`, `COMPLETED`, `Completed` including bodies containing otherwise valid keys; assert 400 JSON and unchanged snapshot; proper lowercase keys still work in control cases. No task assertions or product implementation by Senior.

## State and next action
Senior created scaffolds with verified TestGen v0.1.0; this was not RED. Test Agent then added assertions and reported the concrete RED shown below; Senior approved the behavior. Developer implemented strict parsing and documentation without changing tests.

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

## Developer GREEN evidence
Developer now parses every REST request's raw query with `url.ParseQuery` before route/method handling and rejects parse errors or any decoded query name with multiple values. This covers collection and mutation routes, including repeated unknown names, without mutating storage. JSON bodies are first decoded into a raw object map and checked against the exact allowed lowercase keys for that route before typed decoding; unknown and case-variant names return JSON 400. `docs/openapi.json` documents case-sensitive body property names and the query parse/uniqueness policy. No tests were changed.

Focused command: `go test -count=1 -run '^(TestRejectMalformedAndDuplicateRESTQueries|TestRejectCaseVariantRESTBodyKeys)$' -v ./internal/api`. Exit 0; malformed percent encoding, duplicate known/unknown query names across routes, case-variant body keys, JSON errors and nonmutation checks passed. Ordinary unique query parameters and lowercase body keys remained accepted.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/api`, `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

Next: Test Agent independently reruns the unchanged focused tests and full race suite. Senior's independent OpenAPI validator, vet and full suite remain separately tracked checks.

## Independent Test Agent GREEN verification
At `e12e497` (`Reject malformed and ambiguous REST inputs`), I made no test or product changes. Both commands passed.

Focused command: `go test -count=1 -run '^(TestRejectMalformedAndDuplicateRESTQueries|TestRejectCaseVariantRESTBodyKeys)$' -v ./internal/api`

```text
TestRejectMalformedAndDuplicateRESTQueries: PASS
  malformed completed value, malformed createdFrom value, malformed query key: PASS
  duplicate createdFrom, createdTo, completed, page, perpage, unknown, and duplicates on POST/PATCH/DELETE: PASS
  ordinary GET/POST/PATCH/DELETE query controls: PASS
TestRejectCaseVariantRESTBodyKeys: PASS
  all TEXT/Text/COMPLETED/Completed variants on POST/PATCH/completion: PASS
  ordinary lowercase POST/PATCH/completion controls: PASS
ok  github.com/mirzawho/example/internal/api  0.420s
```

Full command: `go test -race -count=1 ./...`

```text
?    github.com/mirzawho/example/cmd/example       [no test files]
ok   github.com/mirzawho/example/internal/api      1.593s
?    github.com/mirzawho/example/internal/domain   [no test files]
ok   github.com/mirzawho/example/internal/server   3.150s
ok   github.com/mirzawho/example/internal/storage  4.496s
ok   github.com/mirzawho/example/internal/task     5.856s
```

The focused strict-input tests and full race-enabled Go suite passed. The handoff's OpenAPI validator, vet and any separately requested full-project checks remain distinct validations.
