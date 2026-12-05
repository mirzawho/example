package mcpapi

import (
	"net/http"

	"github.com/mirzawho/example/internal/task"
)

// New accepts the shared task service and returns a temporary handler until
// MCP behavior is implemented.
func New(_ *task.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	})
}
