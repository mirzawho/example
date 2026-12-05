# Issue 6: completed query and OpenAPI consistency

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`completed` query when present accepts exactly serialized `true`, `false`, or `null`; omitted and literal null mean no filter. Empty, `1`, `0`, `T`, `FALSE` and other spellings are invalid (400 JSON). Existing `strconv.ParseBool` currently accepts more than the documented contract, and OpenAPI currently declares only boolean even though literal `null` is accepted.

`TestCompletionFilterAcceptsOnlyDocumentedValues`: exercise valid and invalid query values over HTTP on actual SDK, verify status, response and no mutation; parse OpenAPI and assert query schema is string with enum `true`, `false`, `null` (wire values) and optional. Senior authorizes Test Agent to replace the old `TestOpenAPIDocumentsRESTContract` assertion that says boolean with assertion for this string enum, since a boolean-only schema incorrectly excludes required literal `null`; preserve other assertions. This fixes a contract error, not weakening the test.

## State and next action
Senior generated scaffold using verified TestGen v0.1.0; not RED. Test Agent implements assertions and specifically authorized OpenAPI test correction, records actual RED; Senior verifies before Developer fixes code and spec. Developer must not modify tests; independent GREEN and race suite follow.
