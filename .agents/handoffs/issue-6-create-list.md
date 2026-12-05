# Issue 6: REST create and list

## From / To
Senior to Developer for compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`api.New(service *task.Service) http.Handler` consumes only the Task SDK. See `docs/product.md` HTTP contract: POST `/api/v1/tasks` returns 201 `{"data":task}`; GET returns 200 `{"data":[...],"pagination":{"page":...,"perpage":...,"has_next":...,"count":...}}`, filtering, pagination defaults/limits and inclusive date bounds. No direct storage access inside API. PATCH/DELETE and invalid input are later cycles.

## Scenario
`TestCreateAndListTasksWithPagination`: use a real temporary Store and Task Service, real httptest HTTP server. POST multiple tasks with preserved whitespace/empty text and both completion states, including omitted completed=false; assert status, content type, full returned fields and ID/UTC timestamps. GET default, completion true/false/null and combined createdFrom/createdTo filter, pagination with total count and has_next, exclusion of a preexisting soft-deleted record, and response ordering. Verify same data after reopening Store/new handler. Choose deterministic timestamps through a preloaded valid snapshot when testing boundaries. No fake product capability.

## State and next action
Senior generated placeholder with verified TestGen v0.1.0; it is not RED. Developer creates compile-ready `api.New(*task.Service) http.Handler` stub with explicit 501 only, no product behavior. Test Agent adds assertions and reports actual RED, then Senior verifies; Developer implements minimal approved behavior without altering tests, and Test Agent independently reruns focused and race suite. CLI wiring and OpenAPI are separate cycles.
