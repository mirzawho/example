package storage_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/domain"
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
	dir := t.TempDir()
	path := filepath.Join(dir, "snapshot.json")

	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open missing snapshot: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("snapshot file does not exist after Open: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read created snapshot file: %v", err)
	}
	var persisted domain.Snapshot
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatalf("decode created snapshot JSON: %v", err)
	}
	if persisted.Tasks == nil {
		t.Fatal("persisted tasks = nil, want an empty JSON array")
	}
	if len(persisted.Tasks) != 0 {
		t.Errorf("len(persisted tasks) = %d, want 0", len(persisted.Tasks))
	}
	if persisted.NextID != 1 {
		t.Errorf("persisted next ID = %d, want 1", persisted.NextID)
	}

	checkEmptySnapshot := func(label string, got domain.Snapshot) {
		t.Helper()
		if got.Tasks == nil {
			t.Errorf("%s tasks = nil, want an empty slice", label)
		} else if len(got.Tasks) != 0 {
			t.Errorf("%s task count = %d, want 0", label, len(got.Tasks))
		}
		if got.NextID != 1 {
			t.Errorf("%s next ID = %d, want 1", label, got.NextID)
		}
	}

	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read created snapshot: %v", err)
	}
	checkEmptySnapshot("first read", snapshot)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen created snapshot: %v", err)
	}
	afterRestart, err := reopened.Read()
	if err != nil {
		t.Fatalf("read snapshot after reopening: %v", err)
	}
	checkEmptySnapshot("read after reopening", afterRestart)
}

// TestUpdatePersistsSnapshotAcrossReopen describes: Update persists snapshot across reopen
//
// Update writes a changed snapshot and reopening the store returns the committed state.
func TestUpdatePersistsSnapshotAcrossReopen(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}

// TestUpdateCallbackErrorPreservesSnapshot describes: Update callback error preserves snapshot
//
// When the update callback returns an error the previous snapshot and file bytes remain unchanged.
func TestUpdateCallbackErrorPreservesSnapshot(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
