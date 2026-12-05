# Issue 6: OpenAPI contract

## From / To
Senior to Test Agent, Senior RED review, Developer GREEN, Test Agent independent GREEN.

## Contract and scenario
`docs/openapi.json` is a valid OpenAPI 3.0.3 document describing the actual REST contract in `docs/product.md`: all five methods/paths, path IDs, filter/page query types and defaults, date accepted patterns, JSON request required/optional fields and strict additional-properties behavior, Task/data/pagination/error schemas and response statuses 201/200/400/404/405/500 where applicable. `completed=null` query means no filter. Do not claim GET-by-ID exists. Avoid inventing endpoints or security schemes.

`TestOpenAPIDocumentsRESTContract` parses the JSON document using standard Go tools, asserts version, paths/methods, request/response references and key pagination/schema properties and status coverage. Where feasible assert example real HTTP responses correspond to documented JSON shape and status. Missing document is genuine unmet documentation behavior; compilation or placeholder failure is not RED. No new dependency solely for test unless justified.

## State and next action
Senior generated scaffold with verified TestGen v0.1.0; this is not RED. Test Agent implements assertions and reports actual RED. Senior independently verifies before Developer authors OpenAPI document. Preserve tests; Test Agent independently reruns focused and race suite. Any validation limitation must be reported honestly; document is not automatically a proof of all runtime behavior.
