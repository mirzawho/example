package storage_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/storage"
)

// TestReadExistingSnapshot describes: Read existing snapshot
//
// Given an existing valid JSON snapshot containing a task and next ID, opening
// the store and reading it returns the same task and next ID without modifying
// the file.
func TestReadExistingSnapshot(t *testing.T) {
	const fixture = `{"tasks":[{"id":1,"text":"buy milk","completed":false,"createdAt":"2026-12-05T10:30:00Z","completedAt":null,"deleted":false,"deletedAt":null}],"nextId":2}`

	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatalf("write snapshot fixture: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot fixture before operation: %v", err)
	}

	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open existing snapshot: %v", err)
	}
	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read existing snapshot: %v", err)
	}

	if snapshot.NextID != 2 {
		t.Errorf("NextID = %d, want 2", snapshot.NextID)
	}
	if len(snapshot.Tasks) != 1 {
		t.Fatalf("len(Tasks) = %d, want 1", len(snapshot.Tasks))
	}
	task := snapshot.Tasks[0]
	if task.ID != 1 {
		t.Errorf("Task.ID = %d, want 1", task.ID)
	}
	if task.Text != "buy milk" {
		t.Errorf("Task.Text = %q, want %q", task.Text, "buy milk")
	}
	if task.Completed {
		t.Errorf("Task.Completed = true, want false")
	}
	wantCreatedAt := time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC)
	if !task.CreatedAt.Equal(wantCreatedAt) {
		t.Errorf("Task.CreatedAt = %s, want %s", task.CreatedAt, wantCreatedAt)
	}
	if task.CompletedAt != nil {
		t.Errorf("Task.CompletedAt = %s, want nil", task.CompletedAt)
	}
	if task.Deleted {
		t.Errorf("Task.Deleted = true, want false")
	}
	if task.DeletedAt != nil {
		t.Errorf("Task.DeletedAt = %s, want nil", task.DeletedAt)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot fixture after operation: %v", err)
	}
	if string(after) != string(before) {
		t.Errorf("snapshot file changed during read: before %q, after %q", before, after)
	}
}

// TestOpenCreatesMissingSnapshot describes: Open creates missing snapshot
//
// Opening a missing file in an existing directory creates a persistent empty JSON snapshot with next ID 1; reading and reopening returns the same empty state.
func TestOpenCreatesMissingSnapshot(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
