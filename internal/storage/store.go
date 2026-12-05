package storage

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/mirzawho/example/internal/domain"
)

var errUpdateNotImplemented = errors.New("storage update not implemented")

// Store holds the path to a persisted snapshot.
type Store struct {
	path string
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
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return nil, err
		}
	}
	return &Store{path: path}, nil
}

// Read returns the snapshot currently stored at the store's path.
func (s *Store) Read() (domain.Snapshot, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return domain.Snapshot{}, err
	}

	var snapshot domain.Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return domain.Snapshot{}, err
	}
	return snapshot, nil
}

// Update is not implemented yet; it returns an explicit error until the
// update behavior is developed in its own TDD cycle.
func (s *Store) Update(func(*domain.Snapshot) error) error {
	return errUpdateNotImplemented
}
