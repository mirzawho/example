package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/mirzawho/example/internal/domain"
)

// Store holds the path to a persisted snapshot.
type Store struct {
	path string
	mu   sync.Mutex
}

// Open prepares a store for the snapshot at path.
func Open(path string) (*Store, error) {
	if _, err := os.Stat(path); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		initial := domain.Snapshot{Tasks: []domain.Task{}, NextID: 1}
		data, err := json.Marshal(initial)
		if err != nil {
			return nil, err
		}
		if err := createInitialSnapshot(path, data); err != nil {
			return nil, err
		}
	}
	return &Store{path: path}, nil
}

func createInitialSnapshot(path string, data []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*.tmp")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if _, err := temp.Write(data); err != nil {
		return errors.Join(err, temp.Close())
	}
	if err := temp.Sync(); err != nil {
		return errors.Join(err, temp.Close())
	}
	if err := temp.Close(); err != nil {
		return err
	}

	if err := os.Link(tempPath, path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

// Read returns the snapshot currently stored at the store's path.
func (s *Store) Read() (domain.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readSnapshot()
}

func (s *Store) readSnapshot() (domain.Snapshot, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return domain.Snapshot{}, err
	}

	var snapshot domain.Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return domain.Snapshot{}, err
	}
	if err := validateSnapshot(snapshot); err != nil {
		return domain.Snapshot{}, err
	}
	return snapshot, nil
}

func validateSnapshot(snapshot domain.Snapshot) error {
	if snapshot.Tasks == nil {
		return errors.New("snapshot tasks must be a non-null array")
	}
	if snapshot.NextID <= 0 {
		return errors.New("snapshot nextId must be positive")
	}

	seen := make(map[int64]struct{}, len(snapshot.Tasks))
	for i, task := range snapshot.Tasks {
		if task.ID <= 0 {
			return fmt.Errorf("snapshot task %d ID must be positive", i)
		}
		if _, ok := seen[task.ID]; ok {
			return fmt.Errorf("snapshot task ID %d is duplicated", task.ID)
		}
		seen[task.ID] = struct{}{}
		if task.ID >= snapshot.NextID {
			return fmt.Errorf("snapshot nextId %d must be greater than task ID %d", snapshot.NextID, task.ID)
		}
	}
	return nil
}

// Update applies change to an independent snapshot and atomically persists it.
func (s *Store) Update(change func(*domain.Snapshot) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.readSnapshot()
	if err != nil {
		return err
	}
	if err := change(&snapshot); err != nil {
		return err
	}
	if err := validateSnapshot(snapshot); err != nil {
		return err
	}

	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}

	temp, err := os.CreateTemp(filepath.Dir(s.path), ".snapshot-*.tmp")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if _, err := temp.Write(data); err != nil {
		return errors.Join(err, temp.Close())
	}
	if err := temp.Sync(); err != nil {
		return errors.Join(err, temp.Close())
	}
	if err := temp.Close(); err != nil {
		return err
	}

	return os.Rename(tempPath, s.path)
}
