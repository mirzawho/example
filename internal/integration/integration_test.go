package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type taskEnvelope struct {
	Data domain.Task `json:"data"`
}

type taskListEnvelope struct {
	Data       []domain.Task `json:"data"`
	Pagination struct {
		Page    int  `json:"page"`
		PerPage int  `json:"perpage"`
		HasNext bool `json:"has_next"`
		Count   int  `json:"count"`
	} `json:"pagination"`
}

type childProcess struct {
	command  *exec.Cmd
	baseURL  string
	stdout   *lockedBuffer
	stderr   *lockedBuffer
	done     chan struct{}
	err      error
	stopMu   sync.Mutex
	stopped  bool
	checked  bool
	stopErr  error
	reported bool
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(value []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(value)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// TestRESTAndMCPSharePersistedTaskLifecycle describes: REST and MCP share persisted task lifecycle
//
// A real executable exposes both interfaces and preserves bidirectional task changes and soft deletion after process restart.
func TestRESTAndMCPSharePersistedTaskLifecycle(t *testing.T) {
	binary := buildExecutable(t, false)
	dataPath := filepath.Join(t.TempDir(), "tasks.json")
	process := startExecutable(t, binary, dataPath)
	firstProcess := process
	defer firstProcess.stopAndCheck(t)
	client := &http.Client{Timeout: 3 * time.Second}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	session := connectMCP(t, ctx, client, process.baseURL)
	firstSession, firstCancel := session, cancel
	defer func() {
		_ = firstSession.Close()
		firstCancel()
	}()
	assertMCPToolCatalog(t, ctx, session)

	first := createRESTTask(t, client, process.baseURL, "REST task one", false)
	second := createRESTTask(t, client, process.baseURL, "REST task two", false)
	third := createRESTTask(t, client, process.baseURL, "REST task to delete", false)
	if first.ID != 1 || second.ID != 2 || third.ID != 3 {
		t.Fatalf("REST-created IDs = %d, %d, %d; want 1, 2, 3", first.ID, second.ID, third.ID)
	}

	var edited taskEnvelope
	decodeToolResult(t, callTool(t, ctx, session, "edit_task", map[string]any{"id": first.ID, "text": "edited through MCP"}), &edited)
	if edited.Data.ID != first.ID || edited.Data.Text != "edited through MCP" {
		t.Errorf("MCP edit result = %#v, want REST task %d with edited text", edited.Data, first.ID)
	}
	var completed taskEnvelope
	decodeToolResult(t, callTool(t, ctx, session, "set_task_completed", map[string]any{"id": first.ID, "completed": true}), &completed)
	if !completed.Data.Completed || completed.Data.CompletedAt == nil {
		t.Errorf("MCP completion result = %#v, want completed task and timestamp", completed.Data)
	}
	var deleted taskEnvelope
	decodeToolResult(t, callTool(t, ctx, session, "delete_task", map[string]any{"id": third.ID}), &deleted)
	if !deleted.Data.Deleted || deleted.Data.DeletedAt == nil || deleted.Data.Text != third.Text {
		t.Errorf("MCP delete result = %#v, want retained deleted REST task", deleted.Data)
	}

	fourthResult := callTool(t, ctx, session, "create_task", map[string]any{"text": "created through MCP", "completed": true})
	var fourthEnvelope taskEnvelope
	decodeToolResult(t, fourthResult, &fourthEnvelope)
	fourth := fourthEnvelope.Data
	if fourth.ID != 4 || fourth.Text != "created through MCP" || !fourth.Completed || fourth.CompletedAt == nil {
		t.Fatalf("MCP-created task = %#v, want completed task ID 4", fourth)
	}
	response := restRequest(t, client, http.MethodPatch, process.baseURL+"/api/v1/tasks/"+idString(fourth.ID), `{"text":"edited through REST","completed":false}`)
	assertStatus(t, response, http.StatusOK)
	var restEdited taskEnvelope
	decodeResponse(t, response, &restEdited)
	if restEdited.Data.Text != "edited through REST" || restEdited.Data.Completed || restEdited.Data.CompletedAt != nil {
		t.Errorf("REST edit of MCP task = %#v, want edited incomplete task", restEdited.Data)
	}
	var observedRESTEdit taskListEnvelope
	decodeToolResult(t, callTool(t, ctx, session, "list_tasks", map[string]any{"completed": false}), &observedRESTEdit)
	var observed *domain.Task
	for i := range observedRESTEdit.Data {
		if observedRESTEdit.Data[i].ID == fourth.ID {
			observed = &observedRESTEdit.Data[i]
			break
		}
	}
	if observed == nil {
		t.Fatalf("MCP list did not expose task %d after REST edit", fourth.ID)
	}
	if observed.Text != "edited through REST" || observed.Completed || observed.CompletedAt != nil {
		t.Errorf("MCP list observed REST-edited task as %#v, want text %q, incomplete, nil CompletedAt", *observed, "edited through REST")
	}
	var verifyMCP taskEnvelope
	decodeToolResult(t, callTool(t, ctx, session, "edit_task", map[string]any{"id": fourth.ID, "text": "confirmed through MCP"}), &verifyMCP)
	if verifyMCP.Data.Text != "confirmed through MCP" {
		t.Errorf("MCP did not observe REST edit; task = %#v", verifyMCP.Data)
	}

	assertRESTAndMCPLists(t, ctx, client, process.baseURL, session, first.CreatedAt, fourth.CreatedAt, []int64{1, 2, 4})
	assertInvalidInputsDoNotWrite(t, ctx, client, process.baseURL, session)
	assertSnapshot(t, dataPath, map[int64]bool{1: false, 2: false, 3: true, 4: false}, 5)

	if err := session.Close(); err != nil {
		t.Fatalf("close MCP session before restart: %v", err)
	}
	cancel()
	process.stopAndCheck(t)

	process = startExecutable(t, binary, dataPath)
	defer process.stopAndCheck(t)
	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	session = connectMCP(t, ctx, client, process.baseURL)
	defer func() { _ = session.Close() }()
	assertRESTAndMCPLists(t, ctx, client, process.baseURL, session, first.CreatedAt, fourth.CreatedAt, []int64{1, 2, 4})
	assertSnapshot(t, dataPath, map[int64]bool{1: false, 2: false, 3: true, 4: false}, 5)

	fifth := createRESTTask(t, client, process.baseURL, "created after restart", false)
	if fifth.ID != 5 {
		t.Errorf("next REST-created ID after restart = %d, want 5", fifth.ID)
	}
	var afterRestart taskListEnvelope
	decodeToolResult(t, callTool(t, ctx, session, "list_tasks", map[string]any{}), &afterRestart)
	if len(afterRestart.Data) != 4 || afterRestart.Pagination.Count != 4 {
		t.Errorf("MCP list after restart and REST create = %d tasks/count %d, want 4", len(afterRestart.Data), afterRestart.Pagination.Count)
	}
	response = restRequest(t, client, http.MethodPatch, process.baseURL+"/api/v1/tasks/3", `{"text":"must remain deleted"}`)
	assertStatus(t, response, http.StatusNotFound)
	response.Body.Close()
	deletedMutation, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "edit_task", Arguments: map[string]any{"id": 3, "text": "must remain deleted"}})
	if err == nil && (deletedMutation == nil || !deletedMutation.IsError) {
		t.Errorf("MCP edited persisted tombstone after restart: %#v", deletedMutation)
	}
}

// TestRESTAndMCPConcurrentOperationsRemainConsistent describes: REST and MCP concurrent operations remain consistent
//
// Concurrent REST and MCP operations against a race-instrumented executable retain all committed tasks and return consistent lists.
func TestRESTAndMCPConcurrentOperationsRemainConsistent(t *testing.T) {
	const operationsPerInterface = 12
	binary := buildExecutable(t, true)
	dataPath := filepath.Join(t.TempDir(), "tasks.json")
	process := startExecutable(t, binary, dataPath)
	defer process.stopAndCheck(t)
	client := &http.Client{Timeout: 5 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	sessions := make([]*mcp.ClientSession, operationsPerInterface)
	for i := range sessions {
		sessions[i] = connectMCP(t, ctx, client, process.baseURL)
	}
	defer func() {
		for _, session := range sessions {
			_ = session.Close()
		}
	}()

	type createResult struct {
		task domain.Task
		err  error
	}
	results := make(chan createResult, 2*operationsPerInterface)
	var workers sync.WaitGroup
	for i := 0; i < operationsPerInterface; i++ {
		workers.Add(2)
		go func(i int) {
			defer workers.Done()
			text := fmt.Sprintf("REST concurrent %02d", i)
			response, err := client.Post(process.baseURL+"/api/v1/tasks", "application/json", strings.NewReader(`{"text":"`+text+`"}`))
			if err != nil {
				results <- createResult{err: fmt.Errorf("REST create: %w", err)}
				return
			}
			var envelope taskEnvelope
			if response.StatusCode != http.StatusCreated {
				response.Body.Close()
				results <- createResult{err: fmt.Errorf("REST create status = %d, want 201", response.StatusCode)}
				return
			}
			err = json.NewDecoder(response.Body).Decode(&envelope)
			response.Body.Close()
			if err != nil {
				results <- createResult{err: fmt.Errorf("decode REST create: %w", err)}
				return
			}
			results <- createResult{task: envelope.Data}
		}(i)
		go func(i int) {
			defer workers.Done()
			text := fmt.Sprintf("MCP concurrent %02d", i)
			called, err := sessions[i].CallTool(ctx, &mcp.CallToolParams{Name: "create_task", Arguments: map[string]any{"text": text}})
			if err != nil {
				results <- createResult{err: fmt.Errorf("MCP create: %w", err)}
				return
			}
			if called == nil || called.IsError {
				results <- createResult{err: fmt.Errorf("MCP create returned error result: %#v", called)}
				return
			}
			var envelope taskEnvelope
			if err := decodeStructured(called.StructuredContent, &envelope); err != nil {
				results <- createResult{err: fmt.Errorf("decode MCP create: %w", err)}
				return
			}
			results <- createResult{task: envelope.Data}
		}(i)
	}
	workers.Wait()
	close(results)

	ids := make([]int64, 0, cap(results))
	for result := range results {
		if result.err != nil {
			t.Errorf("concurrent create failed: %v", result.err)
			continue
		}
		if result.task.ID <= 0 {
			t.Errorf("concurrent create returned invalid ID %d", result.task.ID)
		}
		ids = append(ids, result.task.ID)
	}
	if len(ids) != 2*operationsPerInterface {
		t.Fatalf("successful concurrent creates = %d, want %d", len(ids), 2*operationsPerInterface)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, id := range ids {
		want := int64(i + 1)
		if id != want {
			t.Errorf("sorted concurrent ID[%d] = %d, want %d (IDs %v)", i, id, want, ids)
			break
		}
	}

	var restList taskListEnvelope
	response := restRequest(t, client, http.MethodGet, process.baseURL+"/api/v1/tasks?perpage=100", "")
	assertStatus(t, response, http.StatusOK)
	decodeResponse(t, response, &restList)
	if len(restList.Data) != 2*operationsPerInterface || restList.Pagination.Count != 2*operationsPerInterface || restList.Pagination.HasNext {
		t.Errorf("REST final list = %d tasks, pagination %#v; want %d tasks/count and no next page", len(restList.Data), restList.Pagination, 2*operationsPerInterface)
	}
	assertUniqueTaskIDs(t, "REST final list", restList.Data, ids)

	var mcpList taskListEnvelope
	called, err := sessions[0].CallTool(ctx, &mcp.CallToolParams{Name: "list_tasks", Arguments: map[string]any{"perpage": 100}})
	if err != nil {
		t.Fatalf("MCP final list: %v", err)
	}
	if called.IsError {
		t.Fatalf("MCP final list returned error: %#v", called)
	}
	if err := decodeStructured(called.StructuredContent, &mcpList); err != nil {
		t.Fatalf("decode MCP final list: %v", err)
	}
	if len(mcpList.Data) != len(restList.Data) || mcpList.Pagination.Count != restList.Pagination.Count || mcpList.Pagination.Page != restList.Pagination.Page || mcpList.Pagination.PerPage != restList.Pagination.PerPage || mcpList.Pagination.HasNext != restList.Pagination.HasNext {
		t.Errorf("MCP list pagination/data = (%d, %#v), REST = (%d, %#v)", len(mcpList.Data), mcpList.Pagination, len(restList.Data), restList.Pagination)
	}
	assertUniqueTaskIDs(t, "MCP final list", mcpList.Data, ids)
	assertSnapshot(t, dataPath, nil, int64(2*operationsPerInterface+1))

	for _, session := range sessions {
		_ = session.Close()
	}
	process.stopAndCheck(t)
}

func buildExecutable(t *testing.T, race bool) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "example")
	args := []string{"build"}
	if race {
		args = append(args, "-race")
	}
	args = append(args, "-o", binary, "../../cmd/example")
	command := exec.Command("go", args...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("build executable (race=%t): %v\n%s", race, err, output)
	}
	return binary
}

func startExecutable(t *testing.T, binary, dataPath string) *childProcess {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve loopback port: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release loopback port: %v", err)
	}

	stdout, stderr := &lockedBuffer{}, &lockedBuffer{}
	command := exec.Command(binary, "-addr", address, "-data", dataPath)
	command.Stdout, command.Stderr = stdout, stderr
	if err := command.Start(); err != nil {
		t.Fatalf("start executable: %v", err)
	}
	process := &childProcess{command: command, baseURL: "http://" + address, stdout: stdout, stderr: stderr, done: make(chan struct{})}
	go func() {
		process.err = command.Wait()
		close(process.done)
	}()
	t.Cleanup(func() { process.stopAndCheck(t) })

	client := &http.Client{Timeout: 400 * time.Millisecond}
	deadline := time.Now().Add(8 * time.Second)
	for {
		select {
		case <-process.done:
			t.Fatalf("executable exited before readiness: %v\nstdout: %s\nstderr: %s", process.err, stdout.String(), stderr.String())
		default:
		}
		response, requestErr := client.Get(process.baseURL + "/api/v1/tasks")
		if requestErr == nil {
			response.Body.Close()
			return process
		}
		if time.Now().After(deadline) {
			process.stopAndCheck(t)
			t.Fatalf("executable not ready before deadline: %v\nstdout: %s\nstderr: %s", requestErr, stdout.String(), stderr.String())
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (p *childProcess) stopAndCheck(t *testing.T) {
	t.Helper()
	if err := p.stopAndReport(); err != nil {
		p.stopMu.Lock()
		report := !p.reported
		p.reported = true
		p.stopMu.Unlock()
		if report {
			t.Errorf("stop executable: %v", err)
		}
	}
}

func (p *childProcess) stopAndReport() error {
	p.stopMu.Lock()
	defer p.stopMu.Unlock()
	if p.checked {
		return p.stopErr
	}
	if p.stopped {
		<-p.done
	} else {
		select {
		case <-p.done:
			p.stopErr = fmt.Errorf("executable exited before test-initiated stop (exit: %v; stderr: %s)", p.err, p.stderr.String())
		default:
			p.stopped = true
			if err := p.command.Process.Kill(); err != nil {
				select {
				case <-p.done:
					p.stopErr = fmt.Errorf("executable exited before test Kill succeeded (exit: %v; kill: %v; stderr: %s)", p.err, err, p.stderr.String())
				default:
					p.stopErr = fmt.Errorf("kill executable: %w", err)
					// Make a second best-effort kill so an unexpected signaling error
					// does not leave the test child running after the test ends.
					if retryErr := p.command.Process.Kill(); retryErr == nil {
						<-p.done
					}
				}
			} else {
				<-p.done
			}
		}
	}
	if p.stopErr == nil && strings.Contains(p.stderr.String(), "DATA RACE") {
		p.stopErr = fmt.Errorf("child race detector reported DATA RACE: %s", p.stderr.String())
	}
	p.checked = true
	return p.stopErr
}

func TestChildProcessReportsUnexpectedExit(t *testing.T) {
	command := exec.Command(os.Args[0], "-test.run=^TestIntegrationExitFixture$")
	command.Env = append(os.Environ(), "ISSUE8_INTEGRATION_EXIT_FIXTURE=1")
	stdout, stderr := &lockedBuffer{}, &lockedBuffer{}
	command.Stdout, command.Stderr = stdout, stderr
	if err := command.Start(); err != nil {
		t.Fatalf("start exit fixture: %v", err)
	}
	process := &childProcess{command: command, stdout: stdout, stderr: stderr, done: make(chan struct{})}
	go func() {
		process.err = command.Wait()
		close(process.done)
	}()
	select {
	case <-process.done:
	case <-time.After(5 * time.Second):
		_ = command.Process.Kill()
		<-process.done
		t.Fatalf("exit fixture did not finish in time; stdout: %s; stderr: %s", stdout.String(), stderr.String())
	}

	got := process.stopAndReport()
	if got == nil {
		t.Fatal("stopAndReport returned nil for child that exited before test stop")
	}
	var exitErr *exec.ExitError
	if !errors.As(process.err, &exitErr) || exitErr.ExitCode() != 23 {
		t.Fatalf("fixture exit = %v, want exit status 23", process.err)
	}
	if !strings.Contains(got.Error(), "exit status 23") || !strings.Contains(got.Error(), "integration exit fixture") {
		t.Errorf("unexpected-exit diagnostic = %v, want exit status and stderr", got)
	}
}

func TestIntegrationExitFixture(t *testing.T) {
	if os.Getenv("ISSUE8_INTEGRATION_EXIT_FIXTURE") != "1" {
		return
	}
	fmt.Fprintln(os.Stderr, "integration exit fixture")
	os.Exit(23)
}

func connectMCP(t *testing.T, ctx context.Context, client *http.Client, baseURL string) *mcp.ClientSession {
	t.Helper()
	implementation := &mcp.Implementation{Name: "integration-test", Version: "1.0"}
	clientSDK := mcp.NewClient(implementation, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: baseURL + "/mcp", HTTPClient: client, DisableStandaloneSSE: true}
	session, err := clientSDK.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("connect official MCP client to executable: %v", err)
	}
	return session
}

func assertMCPToolCatalog(t *testing.T, ctx context.Context, session *mcp.ClientSession) {
	t.Helper()
	listed, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	wantNames := []string{"catalog", "create_task", "delete_task", "edit_task", "list_tasks", "set_task_completed"}
	gotNames := make([]string, 0, len(listed.Tools))
	byName := make(map[string]*mcp.Tool, len(listed.Tools))
	for _, tool := range listed.Tools {
		gotNames = append(gotNames, tool.Name)
		byName[tool.Name] = tool
	}
	sort.Strings(gotNames)
	if fmt.Sprint(gotNames) != fmt.Sprint(wantNames) {
		t.Fatalf("tools/list names = %v, want %v", gotNames, wantNames)
	}
	for _, name := range wantNames {
		if strings.TrimSpace(byName[name].Description) == "" {
			t.Errorf("tool %q has empty description", name)
		}
	}
	result := callTool(t, ctx, session, "catalog", map[string]any{})
	text := mcpResultText(result)
	for _, name := range wantNames {
		if !strings.Contains(text, name) || !strings.Contains(text, byName[name].Description) {
			t.Errorf("catalog result omits %q or its description: %q", name, text)
		}
	}
}

func callTool(t *testing.T, ctx context.Context, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call MCP tool %q: %v", name, err)
	}
	if result == nil || result.IsError {
		t.Fatalf("MCP tool %q returned error result: %#v", name, result)
	}
	return result
}

func mcpResultText(result *mcp.CallToolResult) string {
	var parts []string
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			parts = append(parts, text.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func decodeToolResult(t *testing.T, result *mcp.CallToolResult, target any) {
	t.Helper()
	if err := decodeStructured(result.StructuredContent, target); err != nil {
		t.Fatalf("decode MCP structured result: %v", err)
	}
}

func decodeStructured(raw any, target any) error {
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func createRESTTask(t *testing.T, client *http.Client, baseURL, text string, completed bool) domain.Task {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"text": text, "completed": completed})
	response := restRequest(t, client, http.MethodPost, baseURL+"/api/v1/tasks", string(body))
	assertStatus(t, response, http.StatusCreated)
	var envelope taskEnvelope
	decodeResponse(t, response, &envelope)
	return envelope.Data
}

func restRequest(t *testing.T, client *http.Client, method, target, body string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatalf("build REST %s %s: %v", method, target, err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("REST %s %s: %v", method, target, err)
	}
	return response
}

func assertStatus(t *testing.T, response *http.Response, want int) {
	t.Helper()
	if response.StatusCode != want {
		t.Errorf("HTTP status = %d, want %d", response.StatusCode, want)
	}
}

func decodeResponse(t *testing.T, response *http.Response, target any) {
	t.Helper()
	defer response.Body.Close()
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		t.Fatalf("decode REST response: %v", err)
	}
}

func assertRESTAndMCPLists(t *testing.T, ctx context.Context, client *http.Client, baseURL string, session *mcp.ClientSession, from, to time.Time, wantIDs []int64) {
	t.Helper()
	query := url.Values{}
	query.Set("createdFrom", from.Format(time.RFC3339Nano))
	query.Set("createdTo", to.Format(time.RFC3339Nano))
	response := restRequest(t, client, http.MethodGet, baseURL+"/api/v1/tasks?"+query.Encode()+"&perpage=2", "")
	assertStatus(t, response, http.StatusOK)
	var firstPage taskListEnvelope
	decodeResponse(t, response, &firstPage)
	assertList(t, "REST first page", firstPage, wantIDs[:2], 1, 2, len(wantIDs), true)

	query.Set("page", "2")
	response = restRequest(t, client, http.MethodGet, baseURL+"/api/v1/tasks?"+query.Encode()+"&perpage=2", "")
	assertStatus(t, response, http.StatusOK)
	var secondPage taskListEnvelope
	decodeResponse(t, response, &secondPage)
	assertList(t, "REST second page", secondPage, wantIDs[2:], 2, 2, len(wantIDs), false)
	response = restRequest(t, client, http.MethodGet, baseURL+"/api/v1/tasks?completed=true", "")
	assertStatus(t, response, http.StatusOK)
	var restCompleted taskListEnvelope
	decodeResponse(t, response, &restCompleted)
	assertList(t, "REST completed filter", restCompleted, []int64{wantIDs[0]}, 1, 25, 1, false)

	for _, tc := range []struct {
		name string
		args map[string]any
		ids  []int64
	}{
		{name: "all filtered", args: map[string]any{"createdFrom": from.Format(time.RFC3339Nano), "createdTo": to.Format(time.RFC3339Nano), "perpage": 2}, ids: wantIDs[:2]},
		{name: "completed", args: map[string]any{"completed": true}, ids: []int64{wantIDs[0]}},
	} {
		result := callTool(t, ctx, session, "list_tasks", tc.args)
		var listed taskListEnvelope
		decodeToolResult(t, result, &listed)
		if tc.name == "all filtered" {
			assertList(t, "MCP first filtered page", listed, tc.ids, 1, 2, len(wantIDs), true)
		} else {
			assertList(t, "MCP completed filter", listed, tc.ids, 1, 25, 1, false)
		}
	}
	pageTwo := callTool(t, ctx, session, "list_tasks", map[string]any{
		"createdFrom": from.Format(time.RFC3339Nano),
		"createdTo":   to.Format(time.RFC3339Nano),
		"page":        2,
		"perpage":     2,
	})
	var mcpSecondPage taskListEnvelope
	decodeToolResult(t, pageTwo, &mcpSecondPage)
	assertList(t, "MCP second filtered page", mcpSecondPage, wantIDs[2:], 2, 2, len(wantIDs), false)
}

func assertList(t *testing.T, label string, got taskListEnvelope, wantIDs []int64, page, perPage, count int, hasNext bool) {
	t.Helper()
	if len(got.Data) != len(wantIDs) {
		t.Errorf("%s task count = %d, want %d", label, len(got.Data), len(wantIDs))
	}
	for i := range got.Data {
		if i < len(wantIDs) && got.Data[i].ID != wantIDs[i] {
			t.Errorf("%s task[%d] ID = %d, want %d", label, i, got.Data[i].ID, wantIDs[i])
		}
	}
	p := got.Pagination
	if p.Page != page || p.PerPage != perPage || p.Count != count || p.HasNext != hasNext {
		t.Errorf("%s pagination = (%d,%d,%t,%d), want (%d,%d,%t,%d)", label, p.Page, p.PerPage, p.HasNext, p.Count, page, perPage, hasNext, count)
	}
}

func assertInvalidInputsDoNotWrite(t *testing.T, ctx context.Context, client *http.Client, baseURL string, session *mcp.ClientSession) {
	t.Helper()
	response := restRequest(t, client, http.MethodPost, baseURL+"/api/v1/tasks", `{"text":null}`)
	assertStatus(t, response, http.StatusBadRequest)
	response.Body.Close()
	var mcpList taskListEnvelope
	decodeToolResult(t, callTool(t, ctx, session, "list_tasks", map[string]any{}), &mcpList)
	before := mcpList.Pagination.Count
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "set_task_completed", Arguments: map[string]any{"id": 9999, "completed": true}})
	if err == nil && (result == nil || !result.IsError) {
		t.Errorf("MCP mutation for missing task returned success: %#v", result)
	}
	decodeToolResult(t, callTool(t, ctx, session, "list_tasks", map[string]any{}), &mcpList)
	if mcpList.Pagination.Count != before {
		t.Errorf("invalid REST/MCP requests changed live task count from %d to %d", before, mcpList.Pagination.Count)
	}
}

func assertSnapshot(t *testing.T, path string, wantDeleted map[int64]bool, nextID int64) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read executable snapshot: %v", err)
	}
	var snapshot domain.Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		t.Fatalf("decode executable snapshot: %v", err)
	}
	if snapshot.NextID != nextID {
		t.Errorf("persisted nextId = %d, want %d", snapshot.NextID, nextID)
	}
	if wantDeleted == nil {
		if snapshot.Tasks == nil || int64(len(snapshot.Tasks)) != nextID-1 {
			t.Errorf("persisted concurrent task count = %d, want %d", len(snapshot.Tasks), nextID-1)
		}
		return
	}
	if len(snapshot.Tasks) != len(wantDeleted) {
		t.Errorf("persisted task count = %d, want %d", len(snapshot.Tasks), len(wantDeleted))
	}
	seen := make(map[int64]bool, len(snapshot.Tasks))
	for _, task := range snapshot.Tasks {
		want, exists := wantDeleted[task.ID]
		if !exists {
			t.Errorf("unexpected persisted task ID %d", task.ID)
			continue
		}
		seen[task.ID] = true
		if task.Deleted != want {
			t.Errorf("persisted task %d deleted = %t, want %t", task.ID, task.Deleted, want)
		}
		if task.Deleted && task.DeletedAt == nil {
			t.Errorf("persisted tombstone %d has nil deletedAt", task.ID)
		}
	}
	for id := range wantDeleted {
		if !seen[id] {
			t.Errorf("persisted snapshot missing task %d", id)
		}
	}
}

func assertUniqueTaskIDs(t *testing.T, label string, tasks []domain.Task, expected []int64) {
	t.Helper()
	got := make([]int64, len(tasks))
	seen := make(map[int64]bool, len(tasks))
	for i, task := range tasks {
		got[i] = task.ID
		if seen[task.ID] {
			t.Errorf("%s contains duplicate ID %d", label, task.ID)
		}
		seen[task.ID] = true
	}
	sort.Slice(got, func(i, j int) bool { return got[i] < got[j] })
	if fmt.Sprint(got) != fmt.Sprint(expected) {
		t.Errorf("%s IDs = %v, want %v", label, got, expected)
	}
}

func idString(id int64) string { return fmt.Sprintf("%d", id) }
