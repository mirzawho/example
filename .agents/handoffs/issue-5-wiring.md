# Issue 5: shared server wiring

## From / To
Senior to Developer compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`server.New(dataPath string, apiFactory, mcpFactory func(*task.Service) http.Handler) (http.Handler,error)` creates and validates one actual storage and injects the same Task Service into both factories. See `docs/architecture.md` Issue #5 for exact routing, nil factory 501, startup errors, and limitations. No real REST/MCP implementation or fake marked as product capability.

## Scenarios
`TestHandlersShareOneTaskServiceAndRouteCorrectly`: use factories capturing service pointers and fake handlers. Start actual httptest server. Assert same nonnil service pointer; via API fake create a task and via MCP fake fetch it through same service, and vice versa as appropriate; verify `/api/v1`, `/api/v1/tasks` and `/mcp` route with original paths, unknown paths 404, and nil factories produce 501. Fakes are only test scaffolding and not protocol implementations.

`TestServerInitializationRejectsInvalidStorage`: empty data path, missing parent, corrupt existing file each return error; corrupt file bytes remain unchanged and no fake factory is called on failure. Verify valid missing file creates usable initialized storage. Avoid assumptions about process privileges.

## State and next action
Senior generated placeholders with verified TestGen v0.1.0; this is not RED. Developer creates only compile-ready `New` signature with explicit unimplemented error. Test Agent implements assertions and records behavioral RED; Senior independently verifies before minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite. CLI startup is a separate cycle.
