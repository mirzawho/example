package storage

import (
	"encoding/json"
	"os"

	"github.com/mirzawho/example/internal/domain"
)

// Store holds the path to a persisted snapshot.
type Store struct {
	path string
}

// Open prepares a store for the snapshot at path.
func Open(path string) (*Store, error) {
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
