# Todo List API and MCP server

Run the server locally (Go 1.27+):

```sh
go run ./cmd/example -addr 127.0.0.1:8080 -data ./tasks.json
```

- REST API: `http://127.0.0.1:8080/api/v1/tasks`
- MCP Streamable HTTP: `http://127.0.0.1:8080/mcp`

See [docs/deploy.md](docs/deploy.md) for build, REST and MCP usage, supported versions, and limitations. The [OpenAPI contract](docs/openapi.json) describes REST endpoints.
