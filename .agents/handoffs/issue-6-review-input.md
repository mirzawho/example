# Issue 6: malformed query and exact body keys

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenarios
`docs/product.md` requires strict case-sensitive known JSON body keys and rejects malformed percent-encoding or any duplicated query name across all REST routes, including unknown duplicate names, with 400 JSON and no data mutation. `TestRejectMalformedAndDuplicateRESTQueries`: real Task Service/Store and HTTP; malformed percent escapes in completed, createdFrom and query key, and duplicates of each of createdFrom/createdTo/completed/page/perpage plus unknown query name; include GET collection and mutating POST/PATCH/DELETE paths. Validate 400 JSON error and byte-for-byte unchanged snapshot per case. Valid ordinary queries must remain accepted. Do not rely on a client that rejects malformed URL before sending; prove requests reach handler (set RawQuery where needed).

`TestRejectCaseVariantRESTBodyKeys`: real HTTP POST, PATCH item and PATCH completion with case variants `TEXT`, `Text`, `COMPLETED`, `Completed` including bodies containing otherwise valid keys; assert 400 JSON and unchanged snapshot; proper lowercase keys still work in control cases. No task assertions or product implementation by Senior.

## State and next action
Senior created scaffolds with verified TestGen v0.1.0; not RED. Test Agent adds assertions and reports actual failures; Senior independently verifies before Developer fixes parsing via `url.ParseQuery`, rejects duplicates consistently, enforces exact allowed JSON keys, and updates `docs/openapi.json` descriptions to specify policy. Preserve tests. Test Agent independently reruns focused and race suite. Senior runs independent OpenAPI validator, vet and full suite.
