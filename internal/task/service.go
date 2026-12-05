package task

import (
	"errors"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
)

var (
	errEditNotImplemented         = errors.New("task edit not implemented")
	errSetCompletedNotImplemented = errors.New("task set completed not implemented")
)

// Service implements task operations using the shared storage store.
type Service struct {
	store *storage.Store
}

// New creates a task service backed by store.
func New(store *storage.Store) *Service {
	return &Service{store: store}
}

// Create allocates an ID and persists a new task through the shared store.
func (s *Service) Create(text string, completed bool) (domain.Task, error) {
	var created domain.Task
	err := s.store.Update(func(snapshot *domain.Snapshot) error {
		now := time.Now().UTC()
		created = domain.Task{
			ID:        snapshot.NextID,
			Text:      text,
			Completed: completed,
			CreatedAt: now,
		}
		if completed {
			completedAt := now
			created.CompletedAt = &completedAt
		}
		snapshot.Tasks = append(snapshot.Tasks, created)
		snapshot.NextID++
		return nil
	})
	if err != nil {
		return domain.Task{}, err
	}
	return created, nil
}

// Edit is not implemented yet; it returns an explicit error until task editing
// is developed in its own TDD cycle.
func (s *Service) Edit(id int64, text string, completed *bool) (domain.Task, error) {
	return domain.Task{}, errEditNotImplemented
}

// SetCompleted is not implemented yet; it returns an explicit error until
// completion changes are developed in their own TDD cycle.
func (s *Service) SetCompleted(id int64, completed bool) (domain.Task, error) {
	return domain.Task{}, errSetCompletedNotImplemented
}
