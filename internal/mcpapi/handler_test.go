package mcpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/domain"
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
	path := filepath.Join(t.TempDir(), "tasks.json")
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)
	deletedAt := end.Add(time.Hour)
	writeMCPFixture(t, path, domain.Snapshot{
		Tasks: []domain.Task{
			{ID: 1, Text: "before range", CreatedAt: start.Add(-time.Nanosecond)},
			{ID: 2, Text: "completed at lower boundary", Completed: true, CreatedAt: start, CompletedAt: timePtrMCP(start.Add(time.Hour))},
			{ID: 3, Text: "deleted at boundary", Completed: true, CreatedAt: end, CompletedAt: timePtrMCP(end.Add(-time.Hour)), Deleted: true, DeletedAt: &deletedAt},
			{ID: 4, Text: "incomplete at upper boundary", CreatedAt: end},
		},
		NextID: 5,
	})
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpapi.New(task.New(store)))
	httpServer := httptest.NewServer(mux)
	defer httpServer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	toolsByName := make(map[string]*mcp.Tool, len(listed.Tools))
	for _, tool := range listed.Tools {
		toolsByName[tool.Name] = tool
	}
	for _, name := range []string{"create_task", "list_tasks"} {
		if tool := toolsByName[name]; tool == nil {
			t.Errorf("tools/list did not advertise %q", name)
		} else {
			if strings.TrimSpace(tool.Description) == "" {
				t.Errorf("%s description is empty", name)
			}
			assertMCPObjectSchema(t, name, tool.InputSchema)
		}
	}
	if tool := toolsByName["create_task"]; tool != nil {
		assertMCPInputProperty(t, "create_task", tool.InputSchema, "text")
		assertMCPInputProperty(t, "create_task", tool.InputSchema, "completed")
		assertMCPRequiredInput(t, "create_task", tool.InputSchema, "text")
	}
	if tool := toolsByName["list_tasks"]; tool != nil {
		for _, property := range []string{"createdFrom", "createdTo", "completed", "page", "perpage"} {
			assertMCPInputProperty(t, "list_tasks", tool.InputSchema, property)
		}
	}

	created := []domain.Task{}
	for _, args := range []map[string]any{
		{"text": "  preserve whitespace  "},
		{"text": "", "completed": true},
	} {
		result := callMCPTool(t, ctx, session, "create_task", args)
		if result == nil {
			continue
		}
		var envelope struct {
			Data domain.Task `json:"data"`
		}
		if decodeMCPStructured(t, "create_task", result.StructuredContent, &envelope) {
			created = append(created, envelope.Data)
		}
	}
	if len(created) == 2 {
		assertMCPCreatedTask(t, created[0], 5, "  preserve whitespace  ", false)
		assertMCPCreatedTask(t, created[1], 6, "", true)
	} else {
		t.Errorf("successful create_task results = %d, want 2", len(created))
	}

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	persisted, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task store: %v", err)
	}
	if len(persisted.Tasks) != 6 || persisted.NextID != 7 {
		t.Errorf("reopened snapshot has %d tasks and next ID %d, want 6 tasks and next ID 7", len(persisted.Tasks), persisted.NextID)
	}
	if len(persisted.Tasks) >= 6 {
		assertMCPCreatedTask(t, persisted.Tasks[4], 5, "  preserve whitespace  ", false)
		assertMCPCreatedTask(t, persisted.Tasks[5], 6, "", true)
	}

	catalog := callMCPTool(t, ctx, session, "catalog", map[string]any{})
	if catalog != nil {
		catalogText := mcpResultText(catalog)
		for _, name := range []string{"create_task", "list_tasks"} {
			tool := toolsByName[name]
			if tool == nil {
				t.Errorf("catalog cannot describe undiscovered tool %q", name)
				continue
			}
			if !strings.Contains(catalogText, name) || !strings.Contains(catalogText, tool.Description) {
				t.Errorf("catalog result does not include %s and its advertised description: %q", name, catalogText)
			}
		}
	}

	listCases := []struct {
		name    string
		args    map[string]any
		wantIDs []int64
		page    int
		perPage int
		count   int
		hasNext bool
	}{
		{name: "true filter and inclusive date bounds", args: map[string]any{"createdFrom": "2025-01-02", "createdTo": "2025-01-03", "completed": true}, wantIDs: []int64{2}, page: 1, perPage: 25, count: 1},
		{name: "false filter", args: map[string]any{"createdFrom": "2025-01-02", "createdTo": "2025-01-03", "completed": false}, wantIDs: []int64{4}, page: 1, perPage: 25, count: 1},
		{name: "null filter disables completion filter", args: map[string]any{"createdFrom": "2025-01-02", "createdTo": "2025-01-03", "completed": nil}, wantIDs: []int64{2, 4}, page: 1, perPage: 25, count: 2},
		{name: "pagination first page", args: map[string]any{"createdFrom": "2025-01-02", "createdTo": "2025-01-03", "completed": nil, "page": 1, "perpage": 1}, wantIDs: []int64{2}, page: 1, perPage: 1, count: 2, hasNext: true},
		{name: "pagination second page", args: map[string]any{"createdFrom": "2025-01-02", "createdTo": "2025-01-03", "completed": nil, "page": 2, "perpage": 1}, wantIDs: []int64{4}, page: 2, perPage: 1, count: 2},
	}
	for _, tc := range listCases {
		t.Run(tc.name, func(t *testing.T) {
			result := callMCPTool(t, ctx, session, "list_tasks", tc.args)
			if result == nil {
				return
			}
			var envelope struct {
				Data       []domain.Task `json:"data"`
				Pagination struct {
					Page    int  `json:"page"`
					PerPage int  `json:"perpage"`
					HasNext bool `json:"has_next"`
					Count   int  `json:"count"`
				} `json:"pagination"`
			}
			if !decodeMCPStructured(t, "list_tasks", result.StructuredContent, &envelope) {
				return
			}
			gotIDs := make([]int64, 0, len(envelope.Data))
			for _, item := range envelope.Data {
				gotIDs = append(gotIDs, item.ID)
			}
			if len(gotIDs) != len(tc.wantIDs) {
				t.Errorf("list_tasks IDs = %v, want %v", gotIDs, tc.wantIDs)
			} else {
				for i := range gotIDs {
					if gotIDs[i] != tc.wantIDs[i] {
						t.Errorf("list_tasks IDs = %v, want %v", gotIDs, tc.wantIDs)
						break
					}
				}
			}
			if got := envelope.Pagination; got.Page != tc.page || got.PerPage != tc.perPage || got.Count != tc.count || got.HasNext != tc.hasNext {
				t.Errorf("list_tasks pagination = (%d, %d, %t, %d), want (%d, %d, %t, %d)", got.Page, got.PerPage, got.HasNext, got.Count, tc.page, tc.perPage, tc.hasNext, tc.count)
			}
		})
	}
}

func writeMCPFixture(t *testing.T, path string, snapshot domain.Snapshot) {
	t.Helper()
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal MCP fixture: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write MCP fixture: %v", err)
	}
}

func timePtrMCP(value time.Time) *time.Time { return &value }

func assertMCPObjectSchema(t *testing.T, name string, raw any) {
	t.Helper()
	schema, ok := raw.(map[string]any)
	if !ok {
		t.Errorf("%s input schema has type %T, want object", name, raw)
		return
	}
	if schema["type"] != "object" {
		t.Errorf("%s input schema type = %v, want object", name, schema["type"])
	}
}

func assertMCPInputProperty(t *testing.T, name string, raw any, property string) {
	t.Helper()
	schema, ok := raw.(map[string]any)
	if !ok {
		t.Errorf("%s input schema has type %T, want object", name, raw)
		return
	}
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Errorf("%s input schema properties has type %T, want object", name, schema["properties"])
		return
	}
	if _, exists := properties[property]; !exists {
		t.Errorf("%s input schema is missing property %q", name, property)
	}
}

func assertMCPRequiredInput(t *testing.T, name string, raw any, property string) {
	t.Helper()
	schema, ok := raw.(map[string]any)
	if !ok {
		t.Errorf("%s input schema has type %T, want object", name, raw)
		return
	}
	required, ok := schema["required"].([]any)
	if !ok {
		t.Errorf("%s required fields has type %T, want array", name, schema["required"])
		return
	}
	for _, value := range required {
		if value == property {
			return
		}
	}
	t.Errorf("%s required fields %v do not include %q", name, required, property)
}

func callMCPTool(t *testing.T, ctx context.Context, session *mcp.ClientSession, name string, arguments map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Errorf("call %s: %v", name, err)
		return nil
	}
	if result == nil {
		t.Errorf("call %s returned nil result", name)
		return nil
	}
	if result.IsError {
		t.Errorf("call %s returned MCP tool error: %s", name, mcpResultText(result))
		return nil
	}
	return result
}

func mcpResultText(result *mcp.CallToolResult) string {
	var output strings.Builder
	for _, item := range result.Content {
		if text, ok := item.(*mcp.TextContent); ok {
			output.WriteString(text.Text)
		}
	}
	return output.String()
}

func decodeMCPStructured(t *testing.T, name string, raw any, target any) bool {
	t.Helper()
	if raw == nil {
		t.Errorf("%s result has no structured JSON content", name)
		return false
	}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Errorf("marshal %s structured content: %v", name, err)
		return false
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Errorf("decode %s structured content %s: %v", name, data, err)
		return false
	}
	return true
}

func assertMCPCreatedTask(t *testing.T, got domain.Task, id int64, text string, completed bool) {
	t.Helper()
	if got.ID != id || got.Text != text || got.Completed != completed {
		t.Errorf("created task = (%d, %q, %t), want (%d, %q, %t)", got.ID, got.Text, got.Completed, id, text, completed)
	}
	if got.CreatedAt.IsZero() || got.CreatedAt.Location() != time.UTC {
		t.Errorf("created task CreatedAt = %s (%s), want nonzero UTC time", got.CreatedAt, got.CreatedAt.Location())
	}
	if completed {
		if got.CompletedAt == nil || !got.CompletedAt.Equal(got.CreatedAt) {
			t.Errorf("created task CompletedAt = %v, want CreatedAt %s", got.CompletedAt, got.CreatedAt)
		}
	} else if got.CompletedAt != nil {
		t.Errorf("created incomplete task CompletedAt = %s, want nil", *got.CompletedAt)
	}
}

// TestMCPDiscoversAndExecutesAllTaskMutations describes: MCP discovers and executes all task mutations
//
// The official client discovers all six tools, verifies catalog descriptions and calls edit, completion and delete on real persisted tasks.
func TestMCPDiscoversAndExecutesAllTaskMutations(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
