package task

import (
	"errors"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
)

var errCreateNotImplemented = errors.New("task create not implemented")

// Service implements task operations using the shared storage store.
type Service struct {
	store *storage.Store
}

// New creates a task service backed by store.
func New(store *storage.Store) *Service {
	return &Service{store: store}
}

// Create is not implemented yet; it returns an explicit error until task
// creation is developed in its own TDD cycle.
func (s *Service) Create(text string, completed bool) (domain.Task, error) {
	return domain.Task{}, errCreateNotImplemented
}
