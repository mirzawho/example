# Issue 5: executable startup and configuration

## From / To
Senior to Developer compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`cmd/example` executable accepts `-addr` (default `127.0.0.1:8080`) and `-data` (default `tasks.json`), builds the shared server with nil future-interface factories, serves HTTP and reports errors with nonzero exit. Existing invalid JSON is preserved; startup must fail for empty data, invalid listen address and inaccessible data. Nil routes respond 501, unknown 404. This is not a real REST/MCP implementation.

## Scenario
`TestCommandStartsServerAndReportsConfigurationErrors` builds actual command binary to a temporary directory, starts it with explicit local ephemeral port and temp `-data`, waits with a bounded timeout for readiness while detecting premature exit, sends HTTP requests and checks `/api/v1/tasks` and `/mcp` are 501, unknown 404, and valid storage file exists. Always terminate and reap the child. Separately execute command with empty data path, malformed `-addr`, and malformed existing JSON; each must exit nonzero with diagnostic output and preserve corrupt bytes. Avoid fixed ports; if reserving then releasing a port explain the small bind race. Never assert fake endpoints are working product protocols.

## State and next action
Senior generated placeholder with verified TestGen v0.1.0; this is not RED. Developer added only `cmd/example/main.go`: it registers the documented `-addr` and `-data` defaults, then prints an explicit unimplemented startup error and exits nonzero. It does not initialize storage, build the server, or listen, and no tests were changed.

Compile command: `go test -run '^$' ./...`. Exit 0; `cmd/example` compiled with no test files, and the existing packages compiled with tests not run (or cached compile-only results). This establishes compile readiness only, not behavioral RED or GREEN.

Next: Test Agent adds the approved command assertions and reports actual RED, including checks unreachable due to this explicit stub; Senior independently verifies before minimum GREEN. Preserve tests; Test Agent independently reruns focused and race suite after GREEN.
