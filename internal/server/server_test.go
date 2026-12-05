package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/mirzawho/example/internal/server"
	"github.com/mirzawho/example/internal/storage"
	"github.com/mirzawho/example/internal/task"
)

// TestHandlersShareOneTaskServiceAndRouteCorrectly describes: Handlers share one task service and route correctly
//
// Both injected handlers receive the same Task Service and share real storage; routing preserves API and MCP paths.
func TestHandlersShareOneTaskServiceAndRouteCorrectly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	var apiService, mcpService *task.Service
	apiPaths := make([]string, 0, 8)
	mcpPaths := make([]string, 0, 2)
	apiFactory := func(service *task.Service) http.Handler {
		apiService = service
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiPaths = append(apiPaths, r.URL.Path)
			w.Header().Set("X-Observed-Path", r.URL.Path)
			switch r.URL.Path {
			case "/api/v1/tasks":
				created, err := service.Create("created through API", false)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				w.Header().Set("X-Task-ID", "1")
				w.Header().Set("X-Task-Text", created.Text)
				w.WriteHeader(http.StatusCreated)
			case "/api/v1/tasks/2":
				got, err := service.Get(2)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				w.Header().Set("X-Task-Text", got.Text)
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNoContent)
			}
		})
	}
	mcpFactory := func(service *task.Service) http.Handler {
		mcpService = service
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mcpPaths = append(mcpPaths, r.URL.Path)
			w.Header().Set("X-Observed-Path", r.URL.Path)
			if r.URL.Query().Get("create") == "1" {
				created, err := service.Create("created through MCP", false)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				w.Header().Set("X-Task-ID", "2")
				w.Header().Set("X-Task-Text", created.Text)
				w.WriteHeader(http.StatusCreated)
				return
			}
			got, err := service.Get(1)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("X-Task-Text", got.Text)
			w.WriteHeader(http.StatusOK)
		})
	}
	handler, err := server.New(path, apiFactory, mcpFactory)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	if apiService == nil || mcpService == nil {
		t.Fatalf("factory services = (%p, %p), want both non-nil", apiService, mcpService)
	}
	if apiService != mcpService {
		t.Fatalf("API service %p != MCP service %p, want same instance", apiService, mcpService)
	}

	ts := httptest.NewServer(handler)
	defer ts.Close()
	request := func(path string, wantStatus int) *http.Response {
		t.Helper()
		response, err := ts.Client().Get(ts.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		if response.StatusCode != wantStatus {
			response.Body.Close()
			t.Fatalf("GET %s status = %d, want %d", path, response.StatusCode, wantStatus)
		}
		return response
	}

	response := request("/api/v1/tasks", http.StatusCreated)
	if response.Header.Get("X-Task-ID") != "1" || response.Header.Get("X-Task-Text") != "created through API" {
		t.Errorf("API create result headers = (%q, %q), want task 1 and text", response.Header.Get("X-Task-ID"), response.Header.Get("X-Task-Text"))
	}
	if response.Header.Get("X-Observed-Path") != "/api/v1/tasks" {
		t.Errorf("API fake observed path = %q, want original path", response.Header.Get("X-Observed-Path"))
	}
	response.Body.Close()

	response = request("/mcp", http.StatusOK)
	if response.Header.Get("X-Task-Text") != "created through API" {
		t.Errorf("MCP read text = %q, want task created through API", response.Header.Get("X-Task-Text"))
	}
	if response.Header.Get("X-Observed-Path") != "/mcp" {
		t.Errorf("MCP fake observed path = %q, want original path", response.Header.Get("X-Observed-Path"))
	}
	response.Body.Close()

	response = request("/mcp?create=1", http.StatusCreated)
	if response.Header.Get("X-Task-ID") != "2" || response.Header.Get("X-Task-Text") != "created through MCP" {
		t.Errorf("MCP create result headers = (%q, %q), want task 2 and text", response.Header.Get("X-Task-ID"), response.Header.Get("X-Task-Text"))
	}
	response.Body.Close()

	response = request("/api/v1/tasks/2", http.StatusOK)
	if response.Header.Get("X-Task-Text") != "created through MCP" {
		t.Errorf("API read text = %q, want task created through MCP", response.Header.Get("X-Task-Text"))
	}
	response.Body.Close()

	for _, route := range []string{"/api/v1", "/api/v1/", "/api/v1/nested"} {
		response = request(route, http.StatusNoContent)
		if response.Header.Get("X-Observed-Path") != route {
			t.Errorf("API fake observed path = %q, want %q", response.Header.Get("X-Observed-Path"), route)
		}
		response.Body.Close()
	}
	for _, route := range []string{"/unknown", "/mcp/extra"} {
		response = request(route, http.StatusNotFound)
		response.Body.Close()
	}
	if got, want := apiPaths, []string{"/api/v1/tasks", "/api/v1/tasks/2", "/api/v1", "/api/v1/", "/api/v1/nested"}; len(got) != len(want) {
		t.Errorf("API factory paths = %v, want %v", got, want)
	} else {
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("API factory path[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	}
	if got, want := mcpPaths, []string{"/mcp", "/mcp"}; len(got) != len(want) {
		t.Errorf("MCP factory paths = %v, want %v", got, want)
	} else {
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("MCP factory path[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	}

	nilHandler, err := server.New(filepath.Join(t.TempDir(), "nil-factories.json"), nil, nil)
	if err != nil {
		t.Fatalf("server.New with nil factories: %v", err)
	}
	nilServer := httptest.NewServer(nilHandler)
	defer nilServer.Close()
	for _, route := range []string{"/api/v1/tasks", "/mcp"} {
		response, err := nilServer.Client().Get(nilServer.URL + route)
		if err != nil {
			t.Fatalf("GET %s with nil factory: %v", route, err)
		}
		if response.StatusCode != http.StatusNotImplemented {
			t.Errorf("GET %s status with nil factory = %d, want 501", route, response.StatusCode)
		}
		response.Body.Close()
	}
}

// TestServerInitializationRejectsInvalidStorage describes: Server initialization rejects invalid storage
//
// Server initialization reports empty paths and unreadable or corrupt storage without overwriting existing bytes.
func TestServerInitializationRejectsInvalidStorage(t *testing.T) {
	apiCalls := 0
	mcpCalls := 0
	apiFactory := func(service *task.Service) http.Handler {
		apiCalls++
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			created, err := service.Create("initialized task", false)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("X-Task-ID", "1")
			w.Header().Set("X-Task-Text", created.Text)
			w.WriteHeader(http.StatusCreated)
		})
	}
	mcpFactory := func(service *task.Service) http.Handler {
		mcpCalls++
		return http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	}

	if _, err := server.New("", apiFactory, mcpFactory); err == nil {
		t.Fatal("server.New with empty data path error = nil, want error")
	}
	if apiCalls != 0 || mcpCalls != 0 {
		t.Fatalf("factory calls after empty path = (%d, %d), want (0, 0)", apiCalls, mcpCalls)
	}

	missingParentPath := filepath.Join(t.TempDir(), "missing", "tasks.json")
	if _, err := server.New(missingParentPath, apiFactory, mcpFactory); err == nil {
		t.Fatal("server.New with missing parent error = nil, want error")
	}
	if apiCalls != 0 || mcpCalls != 0 {
		t.Fatalf("factory calls after missing parent = (%d, %d), want (0, 0)", apiCalls, mcpCalls)
	}

	corruptPath := filepath.Join(t.TempDir(), "corrupt.json")
	corrupt := []byte(`{"tasks":[broken json`)
	if err := os.WriteFile(corruptPath, corrupt, 0o600); err != nil {
		t.Fatalf("write corrupt storage: %v", err)
	}
	if _, err := server.New(corruptPath, apiFactory, mcpFactory); err == nil {
		t.Fatal("server.New with corrupt snapshot error = nil, want error")
	}
	if apiCalls != 0 || mcpCalls != 0 {
		t.Fatalf("factory calls after corrupt storage = (%d, %d), want (0, 0)", apiCalls, mcpCalls)
	}
	corruptAfter, err := os.ReadFile(corruptPath)
	if err != nil {
		t.Fatalf("read corrupt storage after failed startup: %v", err)
	}
	if string(corruptAfter) != string(corrupt) {
		t.Errorf("corrupt storage changed: before %q, after %q", corrupt, corruptAfter)
	}

	validMissingPath := filepath.Join(t.TempDir(), "valid", "tasks.json")
	if err := os.Mkdir(filepath.Dir(validMissingPath), 0o700); err != nil {
		t.Fatalf("create valid data directory: %v", err)
	}
	handler, err := server.New(validMissingPath, apiFactory, mcpFactory)
	if err != nil {
		t.Fatalf("server.New with valid missing file: %v", err)
	}
	if apiCalls != 1 || mcpCalls != 1 {
		t.Fatalf("factory calls after valid startup = (%d, %d), want (1, 1)", apiCalls, mcpCalls)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/tasks", nil))
	if response.Code != http.StatusCreated || response.Header().Get("X-Task-ID") != "1" || response.Header().Get("X-Task-Text") != "initialized task" {
		t.Errorf("valid initialized handler response = (%d, %q, %q), want create task 1", response.Code, response.Header().Get("X-Task-ID"), response.Header().Get("X-Task-Text"))
	}
	store, err := storage.Open(validMissingPath)
	if err != nil {
		t.Fatalf("open initialized storage: %v", err)
	}
	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read initialized storage: %v", err)
	}
	if snapshot.NextID != 2 || len(snapshot.Tasks) != 1 || snapshot.Tasks[0].Text != "initialized task" {
		t.Errorf("initialized snapshot = %#v, want one usable task and NextID 2", snapshot)
	}
}
