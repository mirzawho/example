# Issue 6: REST invalid input and error mapping

## From / To
Senior to Test Agent, Senior RED review, Developer if needed, Test Agent independent GREEN.

## Scenario
`TestRejectInvalidRESTInputAndMapErrors` uses real Store, Task SDK and HTTP handler. Table-drive POST/PATCH bodies: malformed JSON, null/object mismatch, missing required text/completed, null fields, wrong types, unknown fields, trailing JSON; invalid path ID (nonnumeric, zero, negative, overflow); invalid query boolean/date/page/perpage, perpage >100 and reversed dates. Expect 400 JSON error. For valid but missing ID, PATCH/DELETE must return 404 JSON error; disallowed methods on known routes 405 JSON error. Ensure invalid requests do not change stored file bytes. Then corrupt snapshot and request valid GET/POST/PATCH/DELETE: 500 JSON error, no sensitive internal error details and file unchanged. Check response content type and valid error object. Route 404 for unrelated paths is separate from known-route method behavior. Limit cases to documented contract and report actual pass/failure, no artificial RED.

## State and next action
Senior generated scaffold with verified TestGen v0.1.0; this is not RED. Test Agent adds assertions and reports actual outcomes; Senior independently verifies failures before any fix. Developer fixes only confirmed issues without modifying tests; independent GREEN and race suite follow.
