# Issue 5: executable startup and configuration

## Senior review and GREEN handoff
Senior independently ran `go test -count=1 -run '^TestCommandStartsServerAndReportsConfigurationErrors$' -v ./internal/server` at `59a079c`; binary built, test discovered, child exited before readiness with `command startup not implemented`. Subsequent HTTP/config assertions did not run. RED approved. Developer implements only the approved command startup and configuration contract without changing tests; run focused test and `go test -race -count=1 ./...`, record results and commit. Then Test Agent independently reruns unchanged tests. The test reserves and releases a local port, leaving a documented small bind race.

## From / To
Senior to Developer compile surface, Test Agent RED, Senior review, Developer GREEN, Test Agent independent GREEN.

## Contract and scope
`cmd/example` executable accepts `-addr` (default `127.0.0.1:8080`) and `-data` (default `tasks.json`), builds the shared server with nil future-interface factories, serves HTTP and reports errors with nonzero exit. Existing invalid JSON is preserved; startup must fail for empty data, invalid listen address and inaccessible data. Nil routes respond 501, unknown 404. This is not a real REST/MCP implementation.

## Scenario
`TestCommandStartsServerAndReportsConfigurationErrors` builds actual command binary to a temporary directory, starts it with explicit local ephemeral port and temp `-data`, waits with a bounded timeout for readiness while detecting premature exit, sends HTTP requests and checks `/api/v1/tasks` and `/mcp` are 501, unknown 404, and valid storage file exists. Always terminate and reap the child. Separately execute command with empty data path, malformed `-addr`, and malformed existing JSON; each must exit nonzero with diagnostic output and preserve corrupt bytes. Avoid fixed ports; if reserving then releasing a port explain the small bind race. Never assert fake endpoints are working product protocols.

## Prior state and compile evidence
Senior generated placeholder with verified TestGen v0.1.0; this is not RED. Developer added only `cmd/example/main.go`: it registers the documented `-addr` and `-data` defaults, then prints an explicit unimplemented startup error and exits nonzero. It does not initialize storage, build the server, or listen, and no tests were changed.

Compile command: `go test -run '^$' ./...`. Exit 0; `cmd/example` compiled with no test files, and the existing packages compiled with tests not run (or cached compile-only results). This establishes compile readiness only, not behavioral RED or GREEN.

## Test Agent RED evidence
Test Agent implemented `TestCommandStartsServerAndReportsConfigurationErrors` plus `buildCommandBinary` in `internal/server/command_test.go`. The helper builds the real `cmd/example` binary into `t.TempDir`; the test reserves and releases a loopback port (small bind race documented in code), starts the child, polls for readiness with a five-second bound, detects early exit, and kills/reaps the child via cleanup. It also contains checks for 501/404 routes, initialized storage, invalid CLI configuration and preservation of corrupt bytes.

The first focused attempt exposed a test-helper path issue: `go build ./cmd/example` resolved relative to `internal/server` and failed because that directory was absent. The helper now builds `../../cmd/example` from the package test working directory; this was a compile/setup issue and is not reported as RED.

Focused command after correcting the helper: `go test -count=1 -run '^TestCommandStartsServerAndReportsConfigurationErrors$' -v ./internal/server`. Exit 1; the test was discovered and built the command binary, then the valid child exited before readiness with status 1 and stderr `command startup not implemented`. This is the command's explicit unimplemented behavior, not a compile or placeholder failure.

Because startup terminated at the readiness check, route status assertions, initialized snapshot checks, the empty `-data`, malformed `-addr`, corrupt-storage diagnostics and corrupt-byte preservation checks were not reached in this RED run. They remain implemented for the GREEN run. No product files were changed.

## Developer GREEN evidence
Developer implemented the command flags with the documented defaults, initializes the shared server through `server.New` using nil API/MCP factories, then calls `http.ListenAndServe`. Initialization and listen errors are reported to stderr with nonzero exit through `log.Fatalf`. No test files were changed.

Focused command: `go test -count=1 -run '^TestCommandStartsServerAndReportsConfigurationErrors$' -v ./internal/server`. Exit 0; the command binary became ready, served the expected temporary 501/404 routes, initialized an empty snapshot, rejected empty data, rejected the malformed listen address, and rejected corrupt storage while preserving its bytes.

Full command: `go test -race -count=1 ./...`. Exit 0; `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files.

The test selects an ephemeral loopback port by reserving and releasing it before starting the child, so the documented small bind race remains. Nil factories intentionally return 501; REST and MCP implementations are outside this command startup cycle.

## Test Agent independent GREEN evidence
Test Agent independently reran `go test -count=1 -run '^TestCommandStartsServerAndReportsConfigurationErrors$' -v ./internal/server`: exit 0. The test rebuilt the command binary, observed readiness, verified the temporary 501/404 routes and initialized snapshot, then checked nonzero exits with diagnostic output for empty data, malformed address and corrupt JSON; the corrupt file remained byte-for-byte unchanged.

Test Agent independently ran `go test -race -count=1 ./...`: exit 0. `internal/server`, `internal/storage`, and `internal/task` passed under the race detector; `cmd/example` and `internal/domain` have no test files. No tests or product code were changed during this independent run.

The small bind race from reserving and releasing an ephemeral loopback port remains documented. Nil factories intentionally return 501; REST and MCP implementations remain outside this command startup cycle.
