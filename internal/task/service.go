package task

import (
	"errors"
	"sort"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
)

var (
	// ErrNotFound is returned when a task ID is absent, invalid, or soft-deleted.
	ErrNotFound = errors.New("task not found")
	// ErrInvalidArgument is returned for invalid task operation parameters.
	ErrInvalidArgument = errors.New("invalid argument")
)

// Filter selects tasks by creation time and completion state.
type Filter struct {
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Completed   *bool
}

// Page contains a page of filtered tasks and its pagination metadata.
type Page struct {
	Tasks   []domain.Task
	Page    int
	PerPage int
	HasNext bool
	Count   int
}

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

// Get returns a live task by ID.
func (s *Service) Get(id int64) (domain.Task, error) {
	snapshot, err := s.store.Read()
	if err != nil {
		return domain.Task{}, err
	}
	if id <= 0 {
		return domain.Task{}, ErrNotFound
	}
	for _, task := range snapshot.Tasks {
		if task.ID == id && !task.Deleted {
			return task, nil
		}
	}
	return domain.Task{}, ErrNotFound
}

// List filters and paginates live tasks in ascending ID order.
func (s *Service) List(filter Filter, page, perPage int) (Page, error) {
	if page < 0 || perPage < 0 || perPage > 100 {
		return Page{}, ErrInvalidArgument
	}
	if filter.CreatedFrom != nil && filter.CreatedTo != nil && filter.CreatedFrom.After(*filter.CreatedTo) {
		return Page{}, ErrInvalidArgument
	}
	if page == 0 {
		page = 1
	}
	if perPage == 0 {
		perPage = 25
	}

	snapshot, err := s.store.Read()
	if err != nil {
		return Page{}, err
	}

	tasks := make([]domain.Task, 0, len(snapshot.Tasks))
	for _, task := range snapshot.Tasks {
		if task.Deleted {
			continue
		}
		if filter.Completed != nil && task.Completed != *filter.Completed {
			continue
		}
		if filter.CreatedFrom != nil && task.CreatedAt.Before(*filter.CreatedFrom) {
			continue
		}
		if filter.CreatedTo != nil && task.CreatedAt.After(*filter.CreatedTo) {
			continue
		}
		tasks = append(tasks, task)
	}
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	count := len(tasks)
	pageIndex := page - 1
	if pageIndex > count/perPage {
		return Page{Tasks: []domain.Task{}, Page: page, PerPage: perPage, Count: count}, nil
	}
	start := pageIndex * perPage
	if start >= count {
		return Page{Tasks: []domain.Task{}, Page: page, PerPage: perPage, Count: count}, nil
	}
	end := count
	if perPage < count-start {
		end = start + perPage
	}

	return Page{
		Tasks:   append([]domain.Task{}, tasks[start:end]...),
		Page:    page,
		PerPage: perPage,
		HasNext: end < count,
		Count:   count,
	}, nil
}

// Delete marks a live task as deleted and returns the updated task.
func (s *Service) Delete(id int64) (domain.Task, error) {
	var deleted domain.Task
	err := s.store.Update(func(snapshot *domain.Snapshot) error {
		if id <= 0 {
			return ErrNotFound
		}
		for i := range snapshot.Tasks {
			task := &snapshot.Tasks[i]
			if task.ID != id || task.Deleted {
				continue
			}

			now := time.Now().UTC()
			task.Deleted = true
			task.DeletedAt = &now
			deleted = *task
			return nil
		}
		return ErrNotFound
	})
	if err != nil {
		return domain.Task{}, err
	}
	return deleted, nil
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
		return ErrNotFound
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
		return ErrNotFound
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
