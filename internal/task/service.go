package task

import (
	"errors"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
)

var errTaskNotFound = errors.New("task not found")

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

// Edit updates a task's text and changes completion only when completed is nonnil.
func (s *Service) Edit(id int64, text string, completed *bool) (domain.Task, error) {
	var updated domain.Task
	err := s.store.Update(func(snapshot *domain.Snapshot) error {
		for i := range snapshot.Tasks {
			task := &snapshot.Tasks[i]
			if task.ID != id || task.Deleted {
				continue
			}

			task.Text = text
			if completed != nil {
				setCompletion(task, *completed)
			}
			updated = *task
			return nil
		}
		return errTaskNotFound
	})
	if err != nil {
		return domain.Task{}, err
	}
	return updated, nil
}

// SetCompleted changes a task's completion state.
func (s *Service) SetCompleted(id int64, completed bool) (domain.Task, error) {
	var updated domain.Task
	err := s.store.Update(func(snapshot *domain.Snapshot) error {
		for i := range snapshot.Tasks {
			task := &snapshot.Tasks[i]
			if task.ID != id || task.Deleted {
				continue
			}

			setCompletion(task, completed)
			updated = *task
			return nil
		}
		return errTaskNotFound
	})
	if err != nil {
		return domain.Task{}, err
	}
	return updated, nil
}

func setCompletion(task *domain.Task, completed bool) {
	if task.Completed == completed {
		return
	}

	task.Completed = completed
	if completed {
		completedAt := time.Now().UTC()
		task.CompletedAt = &completedAt
		return
	}
	task.CompletedAt = nil
}
