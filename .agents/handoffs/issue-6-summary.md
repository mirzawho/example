# Issue 6: Senior review and delivery handoff

## Scope and evidence
REST implements the five documented operations through the Task SDK, JSON response/error contracts, filters and pagination. `cmd/example` connects the real REST handler; MCP remains 501 pending Issue #7. The API contract is in `docs/product.md` and `docs/openapi.json`.

Senior used verified TestGen v0.1.0 for each scaffold. Behavioral RED and independent GREEN were recorded for create/list (`df982c2`), mutations (`a6e97ba`), input validation (`05b04a7`), executable REST wiring/restart (`a6dcf4c`), OpenAPI contract (`c0bb7f4`) and exact completed query/schema consistency (`e803fff`). Existing command and OpenAPI test expectations were deliberately corrected with Senior approval for changed/clarified contracts, preserving other checks. See individual handoffs and Git history for evidence and unexecuted assertions in RED.

Senior independently ran `go test -race -count=1 ./...`, `go vet ./...`, and `go build -o /tmp/example-issue6-check ./cmd/example` at `e803fff`; all exited 0. OpenAPI 3.0.3 was independently validated after the last schema change using `/tmp/todo-openapi-bin/validate docs/openapi.json`, the separately installed `github.com/getkin/kin-openapi/cmd/validate@v0.153.0`; exit 0. Validator dependencies were not added to project go.mod. Targeted HTTP tests and structural OpenAPI validation do not prove every possible request conforms.

Independent review then found malformed query escapes ignored, duplicated query parameters inconsistently accepted, and case-variant JSON body keys accepted despite the documented schema. These were reproduced with behavioral RED, fixed in `e12e497`, and independently verified under race detection in `b51843e`. Query parse errors and duplicate decoded names now return 400 before any mutation; body keys must match the schema case exactly. Senior reran `/tmp/todo-openapi-bin/validate docs/openapi.json`, `go test -race -count=1 ./...` and `go vet ./...` on `b51843e`; all exited 0. OpenAPI descriptions and product contract record the policy.

## Limits and next action
The executable subprocess test reserves and releases a loopback port, leaving a small bind race. Storage error coverage includes malformed JSON, not every filesystem error. MCP and REST/MCP cross-interface tests remain for Issues #7/#8; concurrency is limited to one shared Store per process, not multiple processes. Independent code review and coordinator PR/check workflow remain before Issue #6 can close. Senior did not push or merge.
