package mcpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/mcpapi"
	"github.com/mirzawho/example/internal/storage"
	"github.com/mirzawho/example/internal/task"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestMCPClientDiscoversCatalogOverHTTP describes: MCP client discovers catalog over HTTP
//
// The official MCP client initializes over streamable HTTP, discovers and calls catalog with useful tool descriptions.
func TestMCPClientDiscoversCatalogOverHTTP(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "tasks.json"))
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpapi.New(task.New(store)))
	httpServer := httptest.NewServer(mux)
	defer httpServer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v1.0.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint:             httpServer.URL + "/mcp",
		HTTPClient:           httpServer.Client(),
		DisableStandaloneSSE: true,
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("connect official MCP client over Streamable HTTP: %v", err)
	}
	defer func() {
		if err := session.Close(); err != nil {
			t.Errorf("close MCP client session: %v", err)
		}
	}()

	listed, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list MCP tools: %v", err)
	}
	var catalog *mcp.Tool
	for _, candidate := range listed.Tools {
		if candidate.Name == "catalog" {
			catalog = candidate
			break
		}
	}
	if catalog == nil {
		t.Fatalf("tools/list did not advertise catalog; got %d tools", len(listed.Tools))
	}
	if strings.TrimSpace(catalog.Description) == "" {
		t.Error("catalog tool has an empty description")
	}
	schema, ok := catalog.InputSchema.(map[string]any)
	if !ok {
		t.Fatalf("catalog input schema has type %T, want object", catalog.InputSchema)
	}
	if schema["type"] != "object" {
		t.Errorf("catalog input schema type = %v, want object", schema["type"])
	}

	called, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "catalog", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call catalog tool: %v", err)
	}
	if called == nil {
		t.Fatal("catalog call returned nil result")
	}
	if called.IsError {
		t.Fatalf("catalog call returned MCP tool error: %#v", called.Content)
	}
	var output strings.Builder
	for _, item := range called.Content {
		if text, ok := item.(*mcp.TextContent); ok {
			output.WriteString(text.Text)
		}
	}
	resultText := output.String()
	if strings.TrimSpace(resultText) == "" {
		t.Fatal("catalog call returned no useful text content")
	}
	if !strings.Contains(strings.ToLower(resultText), "catalog") || !strings.Contains(resultText, catalog.Description) {
		t.Errorf("catalog result %q does not include its name and advertised description %q", resultText, catalog.Description)
	}
}

// TestMCPCreateAndListTasksWithFilters describes: MCP create and list tasks with filters
//
// The official MCP client calls create_task and list_tasks against the shared task service and persistent storage.
func TestMCPCreateAndListTasksWithFilters(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
