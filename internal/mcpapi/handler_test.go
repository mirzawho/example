package mcpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/mcpapi"
	"github.com/mirzawho/example/internal/storage"
	"github.com/mirzawho/example/internal/task"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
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
	path := filepath.Join(t.TempDir(), "tasks.json")
	createdAt := time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC)
	writeMCPFixture(t, path, domain.Snapshot{
		Tasks:  []domain.Task{{ID: 1, Text: "original task", CreatedAt: createdAt}},
		NextID: 2,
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
	expectedNames := []string{"catalog", "create_task", "list_tasks", "delete_task", "edit_task", "set_task_completed"}
	toolsByName := make(map[string]*mcp.Tool, len(listed.Tools))
	for _, tool := range listed.Tools {
		toolsByName[tool.Name] = tool
	}
	if len(toolsByName) != len(expectedNames) {
		t.Errorf("tools/list names = %v, want exactly %v", mcpToolNames(toolsByName), expectedNames)
	}
	for _, name := range expectedNames {
		tool := toolsByName[name]
		if tool == nil {
			t.Errorf("tools/list did not advertise %q", name)
			continue
		}
		if strings.TrimSpace(tool.Description) == "" {
			t.Errorf("%s description is empty", name)
		}
		assertMCPObjectSchema(t, name, tool.InputSchema)
	}
	if tool := toolsByName["create_task"]; tool != nil {
		assertMCPRequiredInput(t, "create_task", tool.InputSchema, "text")
	}
	for _, tc := range []struct {
		name     string
		required []string
	}{
		{name: "edit_task", required: []string{"id", "text"}},
		{name: "set_task_completed", required: []string{"id", "completed"}},
		{name: "delete_task", required: []string{"id"}},
	} {
		if tool := toolsByName[tc.name]; tool != nil {
			for _, required := range tc.required {
				assertMCPInputProperty(t, tc.name, tool.InputSchema, required)
				assertMCPRequiredInput(t, tc.name, tool.InputSchema, required)
			}
		}
	}
	if tool := toolsByName["edit_task"]; tool != nil {
		assertMCPInputProperty(t, "edit_task", tool.InputSchema, "completed")
	}

	catalog := callMCPTool(t, ctx, session, "catalog", map[string]any{})
	if catalog != nil {
		catalogText := mcpResultText(catalog)
		for _, name := range expectedNames {
			tool := toolsByName[name]
			if !strings.Contains(catalogText, name) {
				t.Errorf("catalog result does not include %s: %q", name, catalogText)
			}
			if tool != nil && (strings.TrimSpace(tool.Description) == "" || !strings.Contains(catalogText, tool.Description)) {
				t.Errorf("catalog result does not include %s and its advertised description: %q", name, catalogText)
			}
		}
	}

	callTaskMutation := func(name string, arguments map[string]any, wantText string, wantCompleted, wantDeleted bool) *domain.Task {
		t.Helper()
		result := callMCPTool(t, ctx, session, name, arguments)
		if result == nil {
			return nil
		}
		var envelope struct {
			Data domain.Task `json:"data"`
		}
		if !decodeMCPStructured(t, name, result.StructuredContent, &envelope) {
			return nil
		}
		got := envelope.Data
		if got.ID != 1 || got.Text != wantText || got.Completed != wantCompleted || got.Deleted != wantDeleted {
			t.Errorf("%s task = (%d, %q, %t, %t), want (1, %q, %t, %t)", name, got.ID, got.Text, got.Completed, got.Deleted, wantText, wantCompleted, wantDeleted)
		}
		if !got.CreatedAt.Equal(createdAt) || got.CreatedAt.Location() != time.UTC {
			t.Errorf("%s CreatedAt = %s (%s), want unchanged UTC %s", name, got.CreatedAt, got.CreatedAt.Location(), createdAt)
		}
		if wantCompleted {
			if got.CompletedAt == nil || got.CompletedAt.Before(createdAt) || got.CompletedAt.Location() != time.UTC {
				t.Errorf("%s CompletedAt = %v, want UTC time at or after CreatedAt", name, got.CompletedAt)
			}
		} else if got.CompletedAt != nil {
			t.Errorf("%s CompletedAt = %s, want nil", name, *got.CompletedAt)
		}
		if wantDeleted {
			if got.DeletedAt == nil || got.DeletedAt.Location() != time.UTC {
				t.Errorf("%s DeletedAt = %v, want UTC timestamp", name, got.DeletedAt)
			}
		} else if got.DeletedAt != nil {
			t.Errorf("%s DeletedAt = %s, want nil", name, *got.DeletedAt)
		}
		return &got
	}

	callTaskMutation("edit_task", map[string]any{"id": 1, "text": "edited without status"}, "edited without status", false, false)
	callTaskMutation("edit_task", map[string]any{"id": 1, "text": "edited and completed", "completed": true}, "edited and completed", true, false)
	callTaskMutation("set_task_completed", map[string]any{"id": 1, "completed": false}, "edited and completed", false, false)
	callTaskMutation("set_task_completed", map[string]any{"id": 1, "completed": true}, "edited and completed", true, false)
	callTaskMutation("delete_task", map[string]any{"id": 1}, "edited and completed", true, true)

	listResult := callMCPTool(t, ctx, session, "list_tasks", map[string]any{})
	if listResult != nil {
		var envelope struct {
			Data       []domain.Task `json:"data"`
			Pagination struct {
				Page    int  `json:"page"`
				PerPage int  `json:"perpage"`
				HasNext bool `json:"has_next"`
				Count   int  `json:"count"`
			} `json:"pagination"`
		}
		if decodeMCPStructured(t, "list_tasks after delete", listResult.StructuredContent, &envelope) {
			if len(envelope.Data) != 0 {
				t.Errorf("list_tasks returned %d tasks after deleting task 1, want none", len(envelope.Data))
			}
			if envelope.Pagination.Count != 0 {
				t.Errorf("list_tasks Count after delete = %d, want 0", envelope.Pagination.Count)
			}
		}
	}

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	persisted, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened snapshot: %v", err)
	}
	if len(persisted.Tasks) != 1 {
		t.Fatalf("reopened snapshot has %d tasks, want retained tombstone", len(persisted.Tasks))
	}
	tombstone := persisted.Tasks[0]
	if tombstone.ID != 1 || tombstone.Text != "edited and completed" || !tombstone.Completed || !tombstone.Deleted {
		t.Errorf("reopened tombstone = %#v, want task 1 edited and completed then soft-deleted", tombstone)
	}
	if tombstone.CompletedAt == nil || tombstone.DeletedAt == nil {
		t.Errorf("reopened tombstone timestamps = completed %v, deleted %v, want both present", tombstone.CompletedAt, tombstone.DeletedAt)
	}
}

func mcpToolNames(tools map[string]*mcp.Tool) []string {
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// TestMCPValidatesToolInputAndReportsErrors describes: MCP validates tool input and reports errors
//
// The official MCP client receives standard errors for invalid arguments, missing tasks and storage failures without data mutation or internal detail leaks.
func TestMCPValidatesToolInputAndReportsErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	createdAt := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	deletedAt := createdAt.Add(2 * time.Hour)
	writeMCPFixture(t, path, domain.Snapshot{
		Tasks: []domain.Task{
			{ID: 1, Text: "live task", CreatedAt: createdAt},
			{ID: 2, Text: "deleted task", Completed: true, CreatedAt: createdAt, CompletedAt: timePtrMCP(createdAt.Add(time.Hour)), Deleted: true, DeletedAt: &deletedAt},
		},
		NextID: 3,
	})
	originalBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial fixture: %v", err)
	}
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

	toolList, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list MCP tools before validation checks: %v", err)
	}
	available := map[string]bool{}
	for _, tool := range toolList.Tools {
		available[tool.Name] = true
	}
	for _, name := range []string{"create_task", "list_tasks", "edit_task", "set_task_completed", "delete_task"} {
		if !available[name] {
			t.Fatalf("cannot exercise validation for missing tool %q", name)
		}
	}

	invalidMutations := []struct {
		name string
		tool string
		args map[string]any
	}{
		{name: "create missing text", tool: "create_task", args: map[string]any{}},
		{name: "create text wrong type", tool: "create_task", args: map[string]any{"text": 7}},
		{name: "create completed wrong type", tool: "create_task", args: map[string]any{"text": "new", "completed": "true"}},
		{name: "edit missing id", tool: "edit_task", args: map[string]any{"text": "changed"}},
		{name: "edit id wrong type", tool: "edit_task", args: map[string]any{"id": "1", "text": "changed"}},
		{name: "edit id zero", tool: "edit_task", args: map[string]any{"id": 0, "text": "changed"}},
		{name: "edit id negative", tool: "edit_task", args: map[string]any{"id": -1, "text": "changed"}},
		{name: "edit missing text", tool: "edit_task", args: map[string]any{"id": 1}},
		{name: "edit text wrong type", tool: "edit_task", args: map[string]any{"id": 1, "text": 7}},
		{name: "edit completion wrong type", tool: "edit_task", args: map[string]any{"id": 1, "text": "changed", "completed": "true"}},
		{name: "edit missing task", tool: "edit_task", args: map[string]any{"id": 99, "text": "changed"}},
		{name: "edit deleted task", tool: "edit_task", args: map[string]any{"id": 2, "text": "changed"}},
		{name: "set completion missing id", tool: "set_task_completed", args: map[string]any{"completed": true}},
		{name: "set completion id wrong type", tool: "set_task_completed", args: map[string]any{"id": "1", "completed": true}},
		{name: "set completion id zero", tool: "set_task_completed", args: map[string]any{"id": 0, "completed": true}},
		{name: "set completion id negative", tool: "set_task_completed", args: map[string]any{"id": -1, "completed": true}},
		{name: "set completion missing value", tool: "set_task_completed", args: map[string]any{"id": 1}},
		{name: "set completion wrong type", tool: "set_task_completed", args: map[string]any{"id": 1, "completed": "yes"}},
		{name: "set completion missing task", tool: "set_task_completed", args: map[string]any{"id": 99, "completed": true}},
		{name: "set completion deleted task", tool: "set_task_completed", args: map[string]any{"id": 2, "completed": false}},
		{name: "delete missing id", tool: "delete_task", args: map[string]any{}},
		{name: "delete id wrong type", tool: "delete_task", args: map[string]any{"id": "1"}},
		{name: "delete id zero", tool: "delete_task", args: map[string]any{"id": 0}},
		{name: "delete id negative", tool: "delete_task", args: map[string]any{"id": -1}},
		{name: "delete missing task", tool: "delete_task", args: map[string]any{"id": 99}},
		{name: "delete deleted task", tool: "delete_task", args: map[string]any{"id": 2}},
	}
	for _, tc := range invalidMutations {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, originalBytes, 0o600); err != nil {
				t.Fatalf("restore fixture before invalid call: %v", err)
			}
			expectMCPError(t, ctx, session, tc.tool, tc.args)
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read snapshot after invalid call: %v", err)
			}
			if !bytes.Equal(got, originalBytes) {
				t.Errorf("invalid %s changed storage: before %q, after %q", tc.name, originalBytes, got)
			}
		})
	}

	invalidLists := []struct {
		name string
		args map[string]any
	}{
		{name: "list completed wrong type", args: map[string]any{"completed": "true"}},
		{name: "list date wrong type", args: map[string]any{"createdFrom": 123}},
		{name: "list invalid date", args: map[string]any{"createdFrom": "not-a-date"}},
		{name: "list reversed date range", args: map[string]any{"createdFrom": "2025-03-02", "createdTo": "2025-03-01"}},
		{name: "list page negative", args: map[string]any{"page": -1}},
		{name: "list perpage wrong type", args: map[string]any{"perpage": "many"}},
		{name: "list perpage negative", args: map[string]any{"perpage": -1}},
		{name: "list perpage above limit", args: map[string]any{"perpage": 101}},
	}
	for _, tc := range invalidLists {
		t.Run(tc.name, func(t *testing.T) {
			expectMCPError(t, ctx, session, "list_tasks", tc.args)
		})
	}

	validCreate := callMCPTool(t, ctx, session, "create_task", map[string]any{"text": "valid control"})
	if validCreate != nil {
		var envelope struct {
			Data domain.Task `json:"data"`
		}
		decodeMCPStructured(t, "valid create control", validCreate.StructuredContent, &envelope)
		if envelope.Data.ID != 3 || envelope.Data.Text != "valid control" {
			t.Errorf("valid create control = %#v, want task 3 with expected text", envelope.Data)
		}
	}
	validList := callMCPTool(t, ctx, session, "list_tasks", map[string]any{})
	if validList != nil {
		var envelope struct {
			Data []domain.Task `json:"data"`
		}
		decodeMCPStructured(t, "valid list control", validList.StructuredContent, &envelope)
		if len(envelope.Data) != 2 {
			t.Errorf("valid list control returned %d tasks, want 2 live tasks", len(envelope.Data))
		}
	}

	corrupt := []byte(`MCP_STORAGE_SECRET_MARKER`)
	if err := os.WriteFile(path, corrupt, 0o600); err != nil {
		t.Fatalf("corrupt storage fixture: %v", err)
	}
	_, storageErr := store.Read()
	if storageErr == nil {
		t.Fatal("read corrupted storage error = nil, want concrete storage error")
	}
	corruptCalls := []struct {
		name string
		tool string
		args map[string]any
	}{
		{name: "corrupt create", tool: "create_task", args: map[string]any{"text": "must fail"}},
		{name: "corrupt list", tool: "list_tasks", args: map[string]any{}},
		{name: "corrupt edit", tool: "edit_task", args: map[string]any{"id": 1, "text": "must fail"}},
		{name: "corrupt delete", tool: "delete_task", args: map[string]any{"id": 1}},
		{name: "corrupt completion", tool: "set_task_completed", args: map[string]any{"id": 1, "completed": true}},
	}
	for _, tc := range corruptCalls {
		t.Run(tc.name, func(t *testing.T) {
			expectMCPErrorWithoutDetails(t, ctx, session, tc.tool, tc.args, storageErr.Error(), string(corrupt))
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read corrupt snapshot after call: %v", err)
			}
			if !bytes.Equal(got, corrupt) {
				t.Errorf("storage changed after %s: before %q, after %q", tc.name, corrupt, got)
			}
		})
	}
}

func expectMCPError(t *testing.T, ctx context.Context, session *mcp.ClientSession, name string, arguments map[string]any) {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		var protocolErr *jsonrpc.Error
		if !errors.As(err, &protocolErr) {
			t.Errorf("%s invalid arguments returned non-protocol error %T: %v", name, err, err)
		}
		return
	}
	if result == nil {
		t.Errorf("%s invalid arguments returned nil result and nil error", name)
		return
	}
	if !result.IsError {
		t.Errorf("%s invalid arguments returned success-shaped result: %#v", name, result.StructuredContent)
	}
}

func expectMCPErrorWithoutDetails(t *testing.T, ctx context.Context, session *mcp.ClientSession, name string, arguments map[string]any, forbidden ...string) {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	var message string
	if err != nil {
		var protocolErr *jsonrpc.Error
		if !errors.As(err, &protocolErr) {
			t.Errorf("%s storage failure returned non-protocol error %T: %v", name, err, err)
		}
		message = err.Error()
	} else if result == nil {
		t.Errorf("%s storage failure returned nil result and nil error", name)
	} else if !result.IsError {
		t.Errorf("%s storage failure returned success-shaped result: %#v", name, result.StructuredContent)
	} else {
		message = mcpResultText(result)
	}
	if strings.TrimSpace(message) == "" {
		t.Errorf("%s storage failure returned empty error", name)
	}
	for _, detail := range forbidden {
		if detail != "" && strings.Contains(message, detail) {
			t.Errorf("%s error leaked internal detail %q", name, detail)
		}
	}
}

// TestIdleMCPSessionsExpireWhileActiveSessionsPersist describes: Idle MCP sessions expire while active sessions persist
//
// Idle streamable HTTP sessions expire after configured inactivity while periodic client requests keep another session active.
func TestIdleMCPSessionsExpireWhileActiveSessionsPersist(t *testing.T) {
	if got, want := mcpapi.DefaultSessionTimeout, 30*time.Minute; got != want {
		t.Errorf("DefaultSessionTimeout = %s, want %s", got, want)
	}
	const idleTimeout = 600 * time.Millisecond
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	httpServer := httptest.NewServer(mcpapi.NewWithSessionTimeout(task.New(store), idleTimeout))
	defer httpServer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	connect := func() *mcp.ClientSession {
		t.Helper()
		client := mcp.NewClient(&mcp.Implementation{Name: "timeout-test-client", Version: "v1.0.0"}, nil)
		transport := &mcp.StreamableClientTransport{
			Endpoint:             httpServer.URL,
			HTTPClient:           httpServer.Client(),
			DisableStandaloneSSE: true,
		}
		session, err := client.Connect(ctx, transport, &mcp.ClientSessionOptions{ProtocolVersion: "2025-11-25"})
		if err != nil {
			t.Fatalf("connect official client: %v", err)
		}
		return session
	}

	idleSession := connect()
	defer idleSession.Close()
	activeSession := connect()
	defer activeSession.Close()
	if _, err := activeSession.ListTools(ctx, &mcp.ListToolsParams{}); err != nil {
		t.Fatalf("initial active-session tools/list: %v", err)
	}

	activeDone := make(chan error, 1)
	activeDuration := 4 * idleTimeout
	go func() {
		deadline := time.Now().Add(activeDuration)
		for time.Now().Before(deadline) {
			if _, err := activeSession.ListTools(ctx, &mcp.ListToolsParams{}); err != nil {
				activeDone <- err
				return
			}
			time.Sleep(idleTimeout / 4)
		}
		activeDone <- nil
	}()

	// Do not send any request on idleSession during this interval; activity on
	// activeSession proves that the handler keeps independent sessions alive.
	select {
	case <-time.After(3 * idleTimeout):
	case <-ctx.Done():
		t.Fatalf("timed out waiting for idle session expiry: %v", ctx.Err())
	}
	_, idleErr := idleSession.ListTools(ctx, &mcp.ListToolsParams{})
	if !errors.Is(idleErr, mcp.ErrSessionMissing) {
		t.Errorf("idle session tools/list error = %v, want expired-session error %v", idleErr, mcp.ErrSessionMissing)
	}

	select {
	case err := <-activeDone:
		if err != nil {
			t.Errorf("periodic active-session tools/list failed: %v", err)
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for active-session requests: %v", ctx.Err())
	}
	if _, err := activeSession.ListTools(ctx, &mcp.ListToolsParams{}); err != nil {
		t.Errorf("active session did not survive periodic successful requests: %v", err)
	}
}

// TestMCPValidatesBrowserOriginsBeforeSessionCreation describes: MCP validates browser origins before session creation
//
// MCP accepts no Origin or same-origin requests and rejects foreign or malformed origins before creating a session.
func TestMCPValidatesBrowserOriginsBeforeSessionCreation(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "tasks.json"))
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	handler := mcpapi.New(task.New(store))
	httpServer := httptest.NewServer(handler)
	defer httpServer.Close()

	tlsServer := httptest.NewTLSServer(mcpapi.New(task.New(store)))
	defer tlsServer.Close()

	initialize := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"origin-test","version":"1.0"}}}`
	type result struct {
		status    int
		sessionID string
		body      []byte
	}
	postInitialize := func(t *testing.T, client *http.Client, endpoint string, origins []string, headers http.Header) result {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(initialize))
		if err != nil {
			t.Fatalf("build initialize request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		for _, origin := range origins {
			req.Header.Add("Origin", origin)
		}
		for key, values := range headers {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("send initialize request: %v", err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read initialize response: %v", err)
		}
		return result{status: resp.StatusCode, sessionID: resp.Header.Get("Mcp-Session-Id"), body: body}
	}
	assertAllowed := func(t *testing.T, endpoint string, client *http.Client, origins []string) {
		t.Helper()
		got := postInitialize(t, client, endpoint, origins, nil)
		if got.status != http.StatusOK {
			t.Errorf("initialize status = %d, want %d; body: %s", got.status, http.StatusOK, got.body)
		}
		if got.sessionID == "" {
			t.Error("successful initialize returned no Mcp-Session-Id")
		}
		if !bytes.Contains(got.body, []byte(`"protocolVersion":"2025-06-18"`)) {
			t.Errorf("initialize response did not contain negotiated protocol version: %s", got.body)
		}
	}
	assertDenied := func(t *testing.T, origins []string, headers http.Header) {
		t.Helper()
		got := postInitialize(t, httpServer.Client(), httpServer.URL, origins, headers)
		if got.status != http.StatusForbidden {
			t.Errorf("initialize with Origin %q status = %d, want %d; body: %s", origins, got.status, http.StatusForbidden, got.body)
		}
		if got.sessionID != "" {
			t.Errorf("denied initialize issued Mcp-Session-Id %q", got.sessionID)
		}
	}

	t.Run("HTTP without Origin", func(t *testing.T) {
		assertAllowed(t, httpServer.URL, httpServer.Client(), nil)
	})
	t.Run("HTTP same origin", func(t *testing.T) {
		assertAllowed(t, httpServer.URL, httpServer.Client(), []string{httpServer.URL})
	})
	t.Run("HTTPS same origin", func(t *testing.T) {
		assertAllowed(t, tlsServer.URL, tlsServer.Client(), []string{tlsServer.URL})
	})

	serverURL, err := url.Parse(httpServer.URL)
	if err != nil {
		t.Fatalf("parse test server URL: %v", err)
	}
	wrongScheme := *serverURL
	wrongScheme.Scheme = "https"
	wrongPort := *serverURL
	wrongPort.Host = "127.0.0.1:1"
	for _, tc := range []struct {
		name    string
		origins []string
		headers http.Header
	}{
		{name: "foreign", origins: []string{"http://foreign.example"}},
		{name: "wrong scheme", origins: []string{wrongScheme.String()}},
		{name: "wrong port", origins: []string{wrongPort.String()}},
		{name: "malformed", origins: []string{"http://[::1"}},
		{name: "null", origins: []string{"null"}},
		{name: "multiple Origin values", origins: []string{httpServer.URL, "http://foreign.example"}},
		{
			name:    "spoofed proxy headers",
			origins: []string{"http://foreign.example"},
			headers: http.Header{
				"Forwarded":         {"proto=https;host=foreign.example"},
				"X-Forwarded-Proto": {"https"},
				"X-Forwarded-Host":  {"foreign.example"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) { assertDenied(t, tc.origins, tc.headers) })
	}
}
