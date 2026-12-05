package mcpapi

import (
	"context"
	"net/http"

	"github.com/mirzawho/example/internal/task"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const catalogDescription = "Lists the names and descriptions of MCP tools currently available on this server."

// New creates the MCP Streamable HTTP endpoint using the official MCP SDK.
func New(_ *task.Service) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "example", Version: "0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "catalog",
		Description: catalogDescription,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ map[string]any) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{
			&mcp.TextContent{Text: "Available MCP tools:\n- catalog: " + catalogDescription},
		}}, nil, nil
	})

	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)
}
