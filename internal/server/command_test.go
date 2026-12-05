package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type commandTaskEnvelope struct {
	Data domain.Task `json:"data"`
}

type commandListEnvelope struct {
	Data       []domain.Task `json:"data"`
	Pagination struct {
		Page    int  `json:"page"`
		PerPage int  `json:"perpage"`
		HasNext bool `json:"has_next"`
		Count   int  `json:"count"`
	} `json:"pagination"`
}

// TestCommandStartsServerAndReportsConfigurationErrors describes: Command starts server and reports configuration errors
//
// The compiled command serves configured paths and exits nonzero for invalid configuration and startup errors.
func TestCommandStartsServerAndReportsConfigurationErrors(t *testing.T) {
	binary := buildCommandBinary(t)
	dataPath := filepath.Join(t.TempDir(), "tasks.json")

	// Reserve and release a local port for the child process. Releasing it before
	// startup leaves a small bind race, but avoids relying on a fixed port.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve local port: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release local port: %v", err)
	}

	child := exec.Command(binary, "-addr", address, "-data", dataPath)
	var stdout, stderr bytes.Buffer
	child.Stdout = &stdout
	child.Stderr = &stderr
	if err := child.Start(); err != nil {
		t.Fatalf("start command: %v", err)
	}
	done := make(chan struct{})
	var childErr error
	go func() {
		childErr = child.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		select {
		case <-done:
		default:
			_ = child.Process.Kill()
			<-done
		}
	})

	baseURL := "http://" + address
	client := &http.Client{Timeout: 250 * time.Millisecond}
	deadline := time.Now().Add(5 * time.Second)
	var readyResponse *http.Response
	for readyResponse == nil {
		select {
		case <-done:
			t.Fatalf("command exited before becoming ready: %v\nstdout: %s\nstderr: %s", childErr, stdout.String(), stderr.String())
		default:
		}
		response, err := client.Get(baseURL + "/api/v1/tasks")
		if err == nil {
			readyResponse = response
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("command did not become ready: %v", err)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if readyResponse.StatusCode != http.StatusOK {
		t.Errorf("GET /api/v1/tasks status = %d, want 200", readyResponse.StatusCode)
	}
	if got := readyResponse.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("GET /api/v1/tasks Content-Type = %q, want application/json", got)
	}
	var emptyList commandListEnvelope
	if err := json.NewDecoder(readyResponse.Body).Decode(&emptyList); err != nil {
		t.Errorf("decode initial task list: %v", err)
	} else if len(emptyList.Data) != 0 || emptyList.Pagination.Page != 1 || emptyList.Pagination.PerPage != 25 || emptyList.Pagination.Count != 0 || emptyList.Pagination.HasNext {
		t.Errorf("initial task list = %#v, want empty default page", emptyList)
	}
	readyResponse.Body.Close()

	for _, route := range []struct {
		path string
		want int
	}{
		{path: "/mcp", want: http.StatusBadRequest},
		{path: "/unknown", want: http.StatusNotFound},
	} {
		response, err := client.Get(baseURL + route.path)
		if err != nil {
			t.Fatalf("GET %s after readiness: %v", route.path, err)
		}
		if response.StatusCode != route.want {
			t.Errorf("GET %s status = %d, want %d", route.path, response.StatusCode, route.want)
		}
		response.Body.Close()
	}

	if _, err := os.Stat(dataPath); err != nil {
		t.Fatalf("data file after startup: %v", err)
	}
	store, err := storage.Open(dataPath)
	if err != nil {
		t.Fatalf("open initialized data file: %v", err)
	}
	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read initialized data file: %v", err)
	}
	if snapshot.Tasks == nil || len(snapshot.Tasks) != 0 || snapshot.NextID != 1 {
		t.Errorf("initial data snapshot = %#v, want empty tasks and NextID 1", snapshot)
	}

	corruptPath := filepath.Join(t.TempDir(), "corrupt.json")
	corrupt := []byte(`{"tasks":[broken json`)
	if err := os.WriteFile(corruptPath, corrupt, 0o600); err != nil {
		t.Fatalf("write corrupt data file: %v", err)
	}
	for _, args := range [][]string{
		{"-addr", address, "-data", ""},
		{"-addr", "not-an-address", "-data", filepath.Join(t.TempDir(), "bad-address.json")},
		{"-addr", address, "-data", corruptPath},
	} {
		command := exec.Command(binary, args...)
		output, err := command.CombinedOutput()
		if err == nil {
			t.Errorf("command %q succeeded, want nonzero exit; output=%s", args, output)
		} else if strings.TrimSpace(string(output)) == "" {
			t.Errorf("command %q failed without diagnostic output", args)
		}
	}
	corruptAfter, err := os.ReadFile(corruptPath)
	if err != nil {
		t.Fatalf("read corrupt data file after failed startup: %v", err)
	}
	if !bytes.Equal(corruptAfter, corrupt) {
		t.Errorf("corrupt data file changed: before %q, after %q", corrupt, corruptAfter)
	}
}

func buildCommandBinary(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "example")
	command := exec.Command("go", "build", "-o", binary, "../../cmd/example")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("build command binary: %v\n%s", err, output)
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("built command binary: %v", err)
	}
	return binary
}

// TestCommandExposesRESTAndPreservesTasksAcrossRestart describes: Command exposes REST and preserves tasks across restart
//
// The real command exposes the REST handler and persists changes across process restart while MCP remains unavailable.
func TestCommandExposesRESTAndPreservesTasksAcrossRestart(t *testing.T) {
	binary := buildCommandBinary(t)
	dataPath := filepath.Join(t.TempDir(), "tasks.json")
	baseURL, stop := startCommandProcess(t, binary, dataPath)
	defer stop()
	client := &http.Client{Timeout: 500 * time.Millisecond}

	createResponse := sendCommandRequest(t, client, http.MethodPost, baseURL+"/api/v1/tasks", `{"text":"created over REST","completed":true}`)
	if createResponse.StatusCode != http.StatusCreated {
		createResponse.Body.Close()
		t.Fatalf("POST task status = %d, want 201", createResponse.StatusCode)
	}
	assertCommandJSON(t, createResponse)
	var createdEnvelope commandTaskEnvelope
	if err := json.NewDecoder(createResponse.Body).Decode(&createdEnvelope); err != nil {
		createResponse.Body.Close()
		t.Fatalf("decode POST response: %v", err)
	}
	createResponse.Body.Close()
	created := createdEnvelope.Data
	if created.ID != 1 || created.Text != "created over REST" || !created.Completed || created.Deleted || created.DeletedAt != nil {
		t.Fatalf("created task = %#v, want task 1 from REST", created)
	}
	if created.CompletedAt == nil || !created.CompletedAt.Equal(created.CreatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created task timestamps = (%s, %v), want matching UTC timestamps", created.CreatedAt, created.CompletedAt)
	}

	patchResponse := sendCommandRequest(t, client, http.MethodPatch, baseURL+"/api/v1/tasks/1", `{"text":"edited before restart"}`)
	if patchResponse.StatusCode != http.StatusOK {
		patchResponse.Body.Close()
		t.Fatalf("PATCH task status = %d, want 200", patchResponse.StatusCode)
	}
	assertCommandJSON(t, patchResponse)
	var editedEnvelope commandTaskEnvelope
	if err := json.NewDecoder(patchResponse.Body).Decode(&editedEnvelope); err != nil {
		patchResponse.Body.Close()
		t.Fatalf("decode PATCH response: %v", err)
	}
	patchResponse.Body.Close()
	edited := editedEnvelope.Data
	if edited.ID != created.ID || edited.Text != "edited before restart" || !edited.Completed || edited.CompletedAt == nil || !edited.CompletedAt.Equal(*created.CompletedAt) {
		t.Fatalf("edited task = %#v, want edited text and preserved completion", edited)
	}

	stop()
	baseURL, stop = startCommandProcess(t, binary, dataPath)
	defer stop()
	restartedResponse := sendCommandRequest(t, client, http.MethodGet, baseURL+"/api/v1/tasks", "")
	if restartedResponse.StatusCode != http.StatusOK {
		restartedResponse.Body.Close()
		t.Fatalf("GET after restart status = %d, want 200", restartedResponse.StatusCode)
	}
	assertCommandJSON(t, restartedResponse)
	var restartedList commandListEnvelope
	if err := json.NewDecoder(restartedResponse.Body).Decode(&restartedList); err != nil {
		restartedResponse.Body.Close()
		t.Fatalf("decode GET after restart: %v", err)
	}
	restartedResponse.Body.Close()
	if len(restartedList.Data) != 1 {
		t.Fatalf("GET after restart task count = %d, want 1", len(restartedList.Data))
	}
	got := restartedList.Data[0]
	if got.ID != edited.ID || got.Text != edited.Text || got.Completed != edited.Completed || got.CompletedAt == nil || !got.CompletedAt.Equal(*edited.CompletedAt) {
		t.Errorf("task after restart = %#v, want %#v", got, edited)
	}
	if got.CreatedAt.Location() != time.UTC || restartedList.Pagination.Page != 1 || restartedList.Pagination.PerPage != 25 || restartedList.Pagination.Count != 1 || restartedList.Pagination.HasNext {
		t.Errorf("restart response metadata/task time = (%#v, %s), want default page and UTC CreatedAt", restartedList.Pagination, got.CreatedAt.Location())
	}
}

func startCommandProcess(t *testing.T, binary, dataPath string) (string, func()) {
	t.Helper()
	// Releasing the reserved loopback port before child startup leaves a small
	// bind race, but avoids relying on a fixed port.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve local port: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release local port: %v", err)
	}

	child := exec.Command(binary, "-addr", address, "-data", dataPath)
	var stdout, stderr bytes.Buffer
	child.Stdout = &stdout
	child.Stderr = &stderr
	if err := child.Start(); err != nil {
		t.Fatalf("start command: %v", err)
	}
	done := make(chan struct{})
	var childErr error
	go func() {
		childErr = child.Wait()
		close(done)
	}()
	stop := func() {
		select {
		case <-done:
			return
		default:
			_ = child.Process.Kill()
			<-done
		}
	}
	t.Cleanup(stop)

	baseURL := "http://" + address
	client := &http.Client{Timeout: 250 * time.Millisecond}
	deadline := time.Now().Add(5 * time.Second)
	for {
		select {
		case <-done:
			t.Fatalf("command exited before readiness: %v\nstdout: %s\nstderr: %s", childErr, stdout.String(), stderr.String())
		default:
		}
		response, err := client.Get(baseURL + "/api/v1/tasks")
		if err == nil {
			response.Body.Close()
			return baseURL, stop
		}
		if time.Now().After(deadline) {
			t.Fatalf("command did not become ready: %v", err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func sendCommandRequest(t *testing.T, client *http.Client, method, target, body string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create %s request to %s: %v", method, target, err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	return response
}

func assertCommandJSON(t *testing.T, response *http.Response) {
	t.Helper()
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
}

// TestCommandServesMCPAndPersistsTasksAcrossRestart describes: Command serves MCP and persists tasks across restart
//
// The real command exposes Streamable HTTP MCP to the official client and persists task changes across process restart.
func TestCommandServesMCPAndPersistsTasksAcrossRestart(t *testing.T) {
	binary := buildCommandBinary(t)
	dataPath := filepath.Join(t.TempDir(), "tasks.json")
	baseURL, stop := startCommandProcess(t, binary, dataPath)
	client := &http.Client{Timeout: 2 * time.Second}
	session, ctx, cancel := connectCommandMCP(t, client, baseURL)
	defer func() {
		_ = session.Close()
		cancel()
	}()

	listed, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list tools from command: %v", err)
	}
	expectedNames := []string{"catalog", "create_task", "list_tasks", "delete_task", "edit_task", "set_task_completed"}
	toolsByName := make(map[string]*mcp.Tool, len(listed.Tools))
	for _, tool := range listed.Tools {
		toolsByName[tool.Name] = tool
	}
	if len(toolsByName) != len(expectedNames) {
		t.Fatalf("command tools = %v, want exactly %v", commandMCPToolNames(toolsByName), expectedNames)
	}
	for _, name := range expectedNames {
		tool := toolsByName[name]
		if tool == nil || strings.TrimSpace(tool.Description) == "" {
			t.Fatalf("command did not advertise useful %q tool", name)
		}
	}

	catalog := callCommandMCP(t, ctx, session, "catalog", map[string]any{})
	catalogText := commandMCPText(catalog)
	for _, name := range expectedNames {
		if !strings.Contains(catalogText, name) || !strings.Contains(catalogText, toolsByName[name].Description) {
			t.Errorf("catalog does not include %s and its description: %q", name, catalogText)
		}
	}

	createdResult := callCommandMCP(t, ctx, session, "create_task", map[string]any{"text": "created through executable MCP"})
	var created commandTaskEnvelope
	decodeCommandMCP(t, "create_task", createdResult.StructuredContent, &created)
	if created.Data.ID != 1 || created.Data.Text != "created through executable MCP" || created.Data.Completed || created.Data.Deleted {
		t.Fatalf("create_task returned %#v, want initial live task", created.Data)
	}
	if created.Data.CompletedAt != nil || created.Data.CreatedAt.IsZero() || created.Data.CreatedAt.Location() != time.UTC {
		t.Errorf("create_task timestamps/state = (%s, %v), want UTC CreatedAt and nil CompletedAt", created.Data.CreatedAt, created.Data.CompletedAt)
	}

	listResult := callCommandMCP(t, ctx, session, "list_tasks", map[string]any{})
	var listedTasks commandListEnvelope
	decodeCommandMCP(t, "list_tasks", listResult.StructuredContent, &listedTasks)
	if len(listedTasks.Data) != 1 || listedTasks.Data[0].ID != created.Data.ID || listedTasks.Pagination.Count != 1 {
		t.Errorf("list_tasks after create = %#v, want task 1 and count 1", listedTasks)
	}

	editResult := callCommandMCP(t, ctx, session, "edit_task", map[string]any{"id": 1, "text": "edited through executable MCP"})
	var edited commandTaskEnvelope
	decodeCommandMCP(t, "edit_task", editResult.StructuredContent, &edited)
	if edited.Data.ID != 1 || edited.Data.Text != "edited through executable MCP" || edited.Data.Completed {
		t.Errorf("edit_task returned %#v, want updated incomplete task", edited.Data)
	}

	completedResult := callCommandMCP(t, ctx, session, "set_task_completed", map[string]any{"id": 1, "completed": true})
	var completed commandTaskEnvelope
	decodeCommandMCP(t, "set_task_completed", completedResult.StructuredContent, &completed)
	if !completed.Data.Completed || completed.Data.CompletedAt == nil || completed.Data.CompletedAt.Before(completed.Data.CreatedAt) {
		t.Errorf("set_task_completed returned %#v, want completed task with timestamp", completed.Data)
	}

	deletedResult := callCommandMCP(t, ctx, session, "delete_task", map[string]any{"id": 1})
	var deleted commandTaskEnvelope
	decodeCommandMCP(t, "delete_task", deletedResult.StructuredContent, &deleted)
	if deleted.Data.ID != 1 || deleted.Data.Text != "edited through executable MCP" || !deleted.Data.Completed || !deleted.Data.Deleted || deleted.Data.DeletedAt == nil {
		t.Errorf("delete_task returned %#v, want retained deleted task", deleted.Data)
	}

	afterDeleteResult := callCommandMCP(t, ctx, session, "list_tasks", map[string]any{})
	var afterDelete commandListEnvelope
	decodeCommandMCP(t, "list_tasks after delete", afterDeleteResult.StructuredContent, &afterDelete)
	if len(afterDelete.Data) != 0 || afterDelete.Pagination.Count != 0 {
		t.Errorf("list_tasks after delete = %#v, want empty list/count", afterDelete)
	}

	if err := session.Close(); err != nil {
		t.Fatalf("close MCP session before restart: %v", err)
	}
	cancel()
	stop()

	baseURL, stop = startCommandProcess(t, binary, dataPath)
	defer stop()
	session, ctx, cancel = connectCommandMCP(t, client, baseURL)
	defer func() {
		_ = session.Close()
		cancel()
	}()
	restartedResult := callCommandMCP(t, ctx, session, "list_tasks", map[string]any{})
	var afterRestart commandListEnvelope
	decodeCommandMCP(t, "list_tasks after restart", restartedResult.StructuredContent, &afterRestart)
	if len(afterRestart.Data) != 0 || afterRestart.Pagination.Count != 0 {
		t.Errorf("list_tasks after restart = %#v, want empty live list", afterRestart)
	}

	reopened, err := storage.Open(dataPath)
	if err != nil {
		t.Fatalf("open task store after restart: %v", err)
	}
	snapshot, err := reopened.Read()
	if err != nil {
		t.Fatalf("read task store after restart: %v", err)
	}
	if len(snapshot.Tasks) != 1 || snapshot.NextID != 2 {
		t.Fatalf("persisted snapshot = %#v, want one retained tombstone and next ID 2", snapshot)
	}
	persisted := snapshot.Tasks[0]
	if persisted.ID != 1 || persisted.Text != deleted.Data.Text || !persisted.Completed || !persisted.Deleted || persisted.CompletedAt == nil || persisted.DeletedAt == nil {
		t.Errorf("persisted task after restart = %#v, want deleted task returned before restart", persisted)
	}
}

func connectCommandMCP(t *testing.T, client *http.Client, baseURL string) (*mcp.ClientSession, context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	clientSDK := mcp.NewClient(&mcp.Implementation{Name: "example-command-test", Version: "v1.0.0"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: baseURL + "/mcp", HTTPClient: client, DisableStandaloneSSE: true}
	session, err := clientSDK.Connect(ctx, transport, nil)
	if err != nil {
		cancel()
		t.Fatalf("connect official client to executable MCP endpoint: %v", err)
	}
	return session, ctx, cancel
}

func callCommandMCP(t *testing.T, ctx context.Context, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call executable MCP tool %s: %v", name, err)
	}
	if result == nil || result.IsError {
		t.Fatalf("call executable MCP tool %s returned error result: %#v", name, result)
	}
	return result
}

func decodeCommandMCP(t *testing.T, name string, raw any, target any) {
	t.Helper()
	if raw == nil {
		t.Fatalf("%s result has no structured content", name)
	}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("marshal %s result: %v", name, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode %s result %s: %v", name, data, err)
	}
}

func commandMCPText(result *mcp.CallToolResult) string {
	var output strings.Builder
	for _, item := range result.Content {
		if text, ok := item.(*mcp.TextContent); ok {
			output.WriteString(text.Text)
		}
	}
	return output.String()
}

func commandMCPToolNames(tools map[string]*mcp.Tool) []string {
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
