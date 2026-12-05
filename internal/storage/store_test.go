package storage_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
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
	path := filepath.Join(t.TempDir(), "snapshot.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open snapshot: %v", err)
	}

	completedAt := time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC)
	want := domain.Snapshot{
		Tasks: []domain.Task{{
			ID:          1,
			Text:        "write tests",
			Completed:   true,
			CreatedAt:   time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC),
			CompletedAt: &completedAt,
			Deleted:     false,
			DeletedAt:   nil,
		}},
		NextID: 2,
	}
	if err := store.Update(func(snapshot *domain.Snapshot) error {
		*snapshot = want
		return nil
	}); err != nil {
		t.Fatalf("update snapshot: %v", err)
	}

	current, err := store.Read()
	if err != nil {
		t.Fatalf("read updated snapshot: %v", err)
	}
	assertSnapshotEqual(t, "updated snapshot", current, want)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read persisted snapshot JSON: %v", err)
	}
	var persisted domain.Snapshot
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatalf("decode persisted snapshot JSON: %v", err)
	}
	assertSnapshotEqual(t, "persisted snapshot", persisted, want)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen updated snapshot: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read snapshot after reopening: %v", err)
	}
	assertSnapshotEqual(t, "snapshot after reopening", afterReopen, want)
}

// TestUpdateCallbackErrorPreservesSnapshot describes: Update callback error preserves snapshot
//
// When the update callback returns an error the previous snapshot and file bytes remain unchanged.
func TestUpdateCallbackErrorPreservesSnapshot(t *testing.T) {
	const fixture = `{"tasks":[{"id":1,"text":"keep this task","completed":false,"createdAt":"2026-12-05T10:30:00Z","completedAt":null,"deleted":false,"deletedAt":null}],"nextId":2}`
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatalf("write initial snapshot fixture: %v", err)
	}
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open initial snapshot: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial snapshot bytes: %v", err)
	}

	want := domain.Snapshot{
		Tasks: []domain.Task{{
			ID:        1,
			Text:      "keep this task",
			Completed: false,
			CreatedAt: time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC),
			Deleted:   false,
		}},
		NextID: 2,
	}
	callbackErr := errors.New("reject update")
	err = store.Update(func(snapshot *domain.Snapshot) error {
		snapshot.Tasks[0].Text = "discard this mutation"
		snapshot.NextID = 3
		return callbackErr
	})
	if !errors.Is(err, callbackErr) {
		t.Fatalf("Update error = %v, want callback error %v", err, callbackErr)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot bytes after rejected update: %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Errorf("snapshot file changed after callback error: before %q, after %q", before, after)
	}

	current, err := store.Read()
	if err != nil {
		t.Fatalf("read snapshot after callback error: %v", err)
	}
	assertSnapshotEqual(t, "snapshot after callback error", current, want)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen snapshot after callback error: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened snapshot after callback error: %v", err)
	}
	assertSnapshotEqual(t, "reopened snapshot after callback error", afterReopen, want)
}

func assertSnapshotEqual(t *testing.T, label string, got, want domain.Snapshot) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %#v, want %#v", label, got, want)
	}
}

// TestConcurrentUpdatesPreserveAllChanges describes: Concurrent updates preserve all changes
//
// Concurrent updates on one store instance do not lose increments and concurrent reads observe valid snapshots.
func TestConcurrentUpdatesPreserveAllChanges(t *testing.T) {
	const workers = 24
	path := filepath.Join(t.TempDir(), "snapshot.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open snapshot: %v", err)
	}

	start := make(chan struct{})
	errs := make(chan error, workers*2)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(worker int) {
			defer wg.Done()
			<-start

			if err := store.Update(func(snapshot *domain.Snapshot) error {
				snapshot.NextID++
				return nil
			}); err != nil {
				errs <- fmt.Errorf("worker %d update: %w", worker, err)
				return
			}

			snapshot, err := store.Read()
			if err != nil {
				errs <- fmt.Errorf("worker %d read: %w", worker, err)
				return
			}
			if snapshot.Tasks == nil || snapshot.NextID < 1 || snapshot.NextID > workers+1 {
				errs <- fmt.Errorf("worker %d read invalid snapshot: %#v", worker, snapshot)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent operation failed: %v", err)
	}

	wantNextID := int64(workers + 1)
	final, err := store.Read()
	if err != nil {
		t.Fatalf("read final snapshot: %v", err)
	}
	if final.NextID != wantNextID {
		t.Errorf("final NextID = %d, want %d after %d updates", final.NextID, wantNextID, workers)
	}
	if final.Tasks == nil {
		t.Error("final Tasks = nil, want an empty array")
	}

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen snapshot: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened snapshot: %v", err)
	}
	if afterReopen.NextID != wantNextID {
		t.Errorf("reopened NextID = %d, want %d", afterReopen.NextID, wantNextID)
	}
	if afterReopen.Tasks == nil {
		t.Error("reopened Tasks = nil, want an empty array")
	}
}

// TestCorruptSnapshotReturnsErrorsWithoutResetting describes: Corrupt snapshot returns errors without resetting
//
// Read and Update report malformed JSON and preserve original bytes without running the update callback.
func TestCorruptSnapshotReturnsErrorsWithoutResetting(t *testing.T) {
	const fixture = `{"tasks":[`
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatalf("write corrupt snapshot fixture: %v", err)
	}
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open corrupt snapshot: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read corrupt snapshot bytes: %v", err)
	}

	if _, err := store.Read(); err == nil {
		t.Fatal("Read error = nil, want malformed JSON error")
	}
	callbackCalled := false
	if err := store.Update(func(snapshot *domain.Snapshot) error {
		callbackCalled = true
		snapshot.NextID++
		return nil
	}); err == nil {
		t.Fatal("Update error = nil, want malformed JSON error")
	}
	if callbackCalled {
		t.Error("Update callback ran for a corrupt snapshot")
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read corrupt snapshot bytes after operations: %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Errorf("corrupt snapshot bytes changed: before %q, after %q", before, after)
	}
}

// TestUpdateWriteFailurePreservesPreviousSnapshot describes: Update write failure preserves previous snapshot
//
// A filesystem failure before replacement is reported and the previous snapshot remains intact.
func TestUpdateWriteFailurePreservesPreviousSnapshot(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "store")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("create store directory: %v", err)
	}
	path := filepath.Join(dir, "snapshot.json")
	const fixture = `{"tasks":[],"nextId":1}`
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatalf("write initial snapshot fixture: %v", err)
	}
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open initial snapshot: %v", err)
	}
	beforeBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial snapshot bytes: %v", err)
	}
	beforeSnapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read initial snapshot: %v", err)
	}

	movedDir := filepath.Join(root, "store-moved")
	moved := false
	restoreDir := func() error {
		if !moved {
			return nil
		}
		if err := os.Rename(movedDir, dir); err != nil {
			return err
		}
		moved = false
		return nil
	}
	t.Cleanup(func() {
		if err := restoreDir(); err != nil {
			t.Errorf("restore store directory during cleanup: %v", err)
		}
	})

	var moveErr error
	updateErr := store.Update(func(snapshot *domain.Snapshot) error {
		if err := os.Rename(dir, movedDir); err != nil {
			moveErr = err
			return err
		}
		moved = true
		snapshot.NextID = 2
		return nil
	})
	if err := restoreDir(); err != nil {
		t.Fatalf("restore store directory after update: %v", err)
	}
	if moveErr != nil {
		t.Fatalf("move store directory during update: %v", moveErr)
	}
	if updateErr == nil {
		t.Fatal("Update error = nil, want temporary-file creation failure")
	}
	if !errors.Is(updateErr, os.ErrNotExist) {
		t.Fatalf("Update error = %v, want missing temporary-file directory error", updateErr)
	}

	afterBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot bytes after failed update: %v", err)
	}
	if !reflect.DeepEqual(afterBytes, beforeBytes) {
		t.Errorf("snapshot bytes changed after failed update: before %q, after %q", beforeBytes, afterBytes)
	}
	afterSnapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read snapshot after failed update: %v", err)
	}
	assertSnapshotEqual(t, "snapshot after failed update", afterSnapshot, beforeSnapshot)
}

// TestOpenReturnsErrorForMissingParent describes: Open returns error for missing parent
//
// Opening a path whose parent directory is absent returns an error.
func TestOpenReturnsErrorForMissingParent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-parent", "snapshot.json")
	if _, err := storage.Open(path); err == nil {
		t.Fatal("Open error = nil, want missing-parent error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("snapshot stat error = %v, want not-exist", err)
	}
}

// TestSnapshotSurvivesProcessRestart describes: Snapshot survives process restart
//
// A fresh process can open and read the state committed before the previous process exited.
func TestSnapshotSurvivesProcessRestart(t *testing.T) {
	const modeEnv = "EXAMPLE_STORAGE_RESTART_MODE"
	const pathEnv = "EXAMPLE_STORAGE_RESTART_PATH"
	if mode := os.Getenv(modeEnv); mode != "" {
		path := os.Getenv(pathEnv)
		store, err := storage.Open(path)
		if err != nil {
			t.Fatalf("open snapshot in %s helper: %v", mode, err)
		}
		switch mode {
		case "write":
			want := restartExpectedSnapshot()
			if err := store.Update(func(snapshot *domain.Snapshot) error {
				*snapshot = want
				return nil
			}); err != nil {
				t.Fatalf("update snapshot in write helper: %v", err)
			}
		case "read":
			got, err := store.Read()
			if err != nil {
				t.Fatalf("read snapshot in fresh process: %v", err)
			}
			assertSnapshotEqual(t, "snapshot after process restart", got, restartExpectedSnapshot())
		default:
			t.Fatalf("unknown restart helper mode %q", mode)
		}
		return
	}

	path := filepath.Join(t.TempDir(), "snapshot.json")
	runHelper := func(mode string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestSnapshotSurvivesProcessRestart$")
		cmd.Env = append(os.Environ(), modeEnv+"="+mode, pathEnv+"="+path)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s helper process failed: %v\n%s", mode, err, output)
		}
	}

	runHelper("write")
	runHelper("read")
}

func restartExpectedSnapshot() domain.Snapshot {
	completedAt := time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC)
	return domain.Snapshot{
		Tasks: []domain.Task{{
			ID:          7,
			Text:        "survive restart",
			Completed:   true,
			CreatedAt:   time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC),
			CompletedAt: &completedAt,
			Deleted:     false,
			DeletedAt:   nil,
		}},
		NextID: 8,
	}
}

// TestRejectInvalidStoredSnapshotsWithoutMutation describes: Reject invalid stored snapshots without mutation
//
// Read and Update reject malformed snapshot structure or inconsistent identifiers and preserve the original file.
func TestRejectInvalidStoredSnapshotsWithoutMutation(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		valid   bool
		want    domain.Snapshot
	}{
		{name: "empty object", fixture: `{}`},
		{name: "null snapshot", fixture: `null`},
		{name: "missing tasks", fixture: `{"nextId":1}`},
		{name: "null tasks", fixture: `{"tasks":null,"nextId":1}`},
		{name: "missing next ID", fixture: `{"tasks":[]}`},
		{name: "zero next ID", fixture: `{"tasks":[],"nextId":0}`},
		{name: "negative next ID", fixture: `{"tasks":[],"nextId":-1}`},
		{name: "fractional next ID", fixture: `{"tasks":[],"nextId":1.5}`},
		{name: "zero deleted task ID", fixture: `{"tasks":[{"id":0,"deleted":true}],"nextId":1}`},
		{name: "negative deleted task ID", fixture: `{"tasks":[{"id":-1,"deleted":true}],"nextId":1}`},
		{name: "duplicate ID including deleted task", fixture: `{"tasks":[{"id":2,"deleted":true},{"id":2}],"nextId":3}`},
		{name: "next ID equal to deleted task ID", fixture: `{"tasks":[{"id":2,"deleted":true}],"nextId":2}`},
		{name: "next ID below deleted task ID", fixture: `{"tasks":[{"id":2,"deleted":true}],"nextId":1}`},
		{
			name:    "valid empty snapshot",
			fixture: `{"tasks":[],"nextId":1}`,
			valid:   true,
			want:    domain.Snapshot{Tasks: []domain.Task{}, NextID: 1},
		},
		{
			name:    "valid noncontiguous IDs including deleted task",
			fixture: `{"tasks":[{"id":2,"deleted":true},{"id":6}],"nextId":7}`,
			valid:   true,
			want: domain.Snapshot{
				Tasks:  []domain.Task{{ID: 2, Deleted: true}, {ID: 6}},
				NextID: 7,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "snapshot.json")
			if err := os.WriteFile(path, []byte(tt.fixture), 0o600); err != nil {
				t.Fatalf("write snapshot fixture: %v", err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read snapshot fixture: %v", err)
			}

			store, openErr := storage.Open(path)
			if openErr != nil {
				if tt.valid {
					t.Fatalf("open valid snapshot: %v", openErr)
				}
				assertFileBytesEqual(t, "snapshot after rejected Open", path, before)
				return
			}
			assertFileBytesEqual(t, "snapshot after Open", path, before)

			if tt.valid {
				got, err := store.Read()
				if err != nil {
					t.Fatalf("read valid snapshot: %v", err)
				}
				assertSnapshotEqual(t, "valid snapshot", got, tt.want)
				return
			}

			if _, err := store.Read(); err == nil {
				t.Error("Read error = nil, want invalid stored snapshot error")
			}
			assertFileBytesEqual(t, "snapshot after rejected Read", path, before)

			callbackCalled := false
			updateErr := store.Update(func(snapshot *domain.Snapshot) error {
				callbackCalled = true
				snapshot.NextID = 42
				return nil
			})
			if updateErr == nil {
				t.Error("Update error = nil, want invalid stored snapshot error")
			}
			if callbackCalled {
				t.Error("Update callback ran for an invalid stored snapshot")
			}
			assertFileBytesEqual(t, "snapshot after rejected Update", path, before)
		})
	}
}

// TestRejectInvalidSnapshotUpdatesWithoutMutation describes: Reject invalid snapshot updates without mutation
//
// Updates that violate snapshot identifier invariants fail and leave the prior file unchanged.
func TestRejectInvalidSnapshotUpdatesWithoutMutation(t *testing.T) {
	mutations := []struct {
		name   string
		change func(*domain.Snapshot)
	}{
		{
			name: "nil tasks",
			change: func(snapshot *domain.Snapshot) {
				snapshot.Tasks = nil
			},
		},
		{
			name: "zero task ID",
			change: func(snapshot *domain.Snapshot) {
				snapshot.Tasks[0].ID = 0
			},
		},
		{
			name: "duplicate IDs",
			change: func(snapshot *domain.Snapshot) {
				snapshot.Tasks[1].ID = snapshot.Tasks[0].ID
			},
		},
		{
			name: "next ID equal to maximum task ID",
			change: func(snapshot *domain.Snapshot) {
				snapshot.NextID = 6
			},
		},
		{
			name: "next ID below maximum task ID",
			change: func(snapshot *domain.Snapshot) {
				snapshot.NextID = 5
			},
		},
	}

	for _, mutation := range mutations {
		t.Run(mutation.name, func(t *testing.T) {
			const fixture = `{"tasks":[{"id":2,"deleted":true},{"id":6}],"nextId":7}`
			path := filepath.Join(t.TempDir(), "snapshot.json")
			if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
				t.Fatalf("write valid snapshot fixture: %v", err)
			}
			store, err := storage.Open(path)
			if err != nil {
				t.Fatalf("open valid snapshot: %v", err)
			}
			beforeBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read initial snapshot bytes: %v", err)
			}
			beforeSnapshot, err := store.Read()
			if err != nil {
				t.Fatalf("read initial snapshot: %v", err)
			}

			callbackCalled := false
			updateErr := store.Update(func(snapshot *domain.Snapshot) error {
				callbackCalled = true
				mutation.change(snapshot)
				return nil
			})
			if !callbackCalled {
				t.Fatal("Update callback was not called for a valid stored snapshot")
			}
			if updateErr == nil {
				t.Error("Update error = nil, want invalid callback result error")
			}

			afterBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read snapshot bytes after rejected update: %v", err)
			}
			if !reflect.DeepEqual(afterBytes, beforeBytes) {
				t.Errorf("snapshot bytes changed after rejected update: before %q, after %q", beforeBytes, afterBytes)
			}
			afterSnapshot, err := store.Read()
			if err != nil {
				t.Fatalf("read snapshot after rejected update: %v", err)
			}
			assertSnapshotEqual(t, "snapshot after rejected update", afterSnapshot, beforeSnapshot)
		})
	}
}

func assertFileBytesEqual(t *testing.T, label, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s differ: want %q, got %q", label, want, got)
	}
}
