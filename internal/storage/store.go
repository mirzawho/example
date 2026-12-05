package storage

import (
	"errors"

	"github.com/mirzawho/example/internal/domain"
)

var errReadNotImplemented = errors.New("storage read not implemented")

// Store holds the path to a persisted snapshot.
type Store struct {
	path string
}

// Open prepares a store for the snapshot at path.
func Open(path string) (*Store, error) {
	return &Store{path: path}, nil
}

// Read is not implemented yet; it returns an explicit error until the read
// behavior is developed in its own TDD cycle.
func (s *Store) Read() (domain.Snapshot, error) {
	return domain.Snapshot{}, errReadNotImplemented
}
