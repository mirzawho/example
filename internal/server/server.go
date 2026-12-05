package server

import (
	"errors"
	"net/http"

	"github.com/mirzawho/example/internal/task"
)

var errNewNotImplemented = errors.New("server wiring not implemented")

// New is not implemented yet; it returns an explicit error until shared
// server wiring is developed in its own TDD cycle.
func New(dataPath string, apiFactory, mcpFactory func(*task.Service) http.Handler) (http.Handler, error) {
	return nil, errNewNotImplemented
}
