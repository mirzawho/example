package server

import (
	"net/http"

	"github.com/mirzawho/example/internal/storage"
	"github.com/mirzawho/example/internal/task"
)

// New initializes one shared task service and routes requests to the injected
// API and MCP handlers.
func New(dataPath string, apiFactory, mcpFactory func(*task.Service) http.Handler) (http.Handler, error) {
	store, err := storage.Open(dataPath)
	if err != nil {
		return nil, err
	}
	if _, err := store.Read(); err != nil {
		return nil, err
	}

	service := task.New(store)
	apiHandler := notImplementedHandler()
	if apiFactory != nil {
		apiHandler = apiFactory(service)
	}
	mcpHandler := notImplementedHandler()
	if mcpFactory != nil {
		mcpHandler = mcpFactory(service)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/v1", apiHandler)
	mux.Handle("/api/v1/", apiHandler)
	mux.Handle("/mcp", mcpHandler)
	return mux, nil
}

func notImplementedHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	})
}
