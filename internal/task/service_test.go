package task_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
	"github.com/mirzawho/example/internal/task"
)

// TestCreatePersistsTaskWithSequentialIDs describes: Create persists task with sequential IDs
//
// Create preserves text, records UTC creation and completion fields, allocates sequential IDs and persists across store reopen.
func TestCreatePersistsTaskWithSequentialIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)

	firstBefore := time.Now().UTC()
	first, err := service.Create("  keep whitespace  ", false)
	firstAfter := time.Now().UTC()
	if err != nil {
		t.Fatalf("create first task: %v", err)
	}
	assertCreatedTask(t, "first created task", first, domain.Task{
		ID:   1,
		Text: "  keep whitespace  ",
	})
	assertCreatedAtWithin(t, "first created task", first.CreatedAt, firstBefore, firstAfter)

	secondBefore := time.Now().UTC()
	second, err := service.Create("", true)
	secondAfter := time.Now().UTC()
	if err != nil {
		t.Fatalf("create second task: %v", err)
	}
	secondWant := domain.Task{
		ID:          2,
		Text:        "",
		Completed:   true,
		CompletedAt: &second.CreatedAt,
	}
	assertCreatedTask(t, "second created task", second, secondWant)
	assertCreatedAtWithin(t, "second created task", second.CreatedAt, secondBefore, secondAfter)
	if second.CompletedAt == nil {
		t.Fatal("second task CompletedAt = nil, want CreatedAt")
	}
	if !second.CompletedAt.Equal(second.CreatedAt) {
		t.Errorf("second task CompletedAt = %s, want CreatedAt %s", *second.CompletedAt, second.CreatedAt)
	}

	wantTasks := []domain.Task{first, second}
	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read task store after creates: %v", err)
	}
	assertCreatedSnapshot(t, "snapshot after creates", snapshot, wantTasks, 3)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task store: %v", err)
	}
	assertCreatedSnapshot(t, "snapshot after reopen", afterReopen, wantTasks, 3)
}

func assertCreatedAtWithin(t *testing.T, label string, got, before, after time.Time) {
	t.Helper()
	if got.Location() != time.UTC {
		t.Errorf("%s CreatedAt location = %s, want UTC", label, got.Location())
	}
	if got.Before(before) || got.After(after) {
		t.Errorf("%s CreatedAt = %s, want within [%s, %s]", label, got, before, after)
	}
}

func assertCreatedTask(t *testing.T, label string, got, want domain.Task) {
	t.Helper()
	if got.ID != want.ID {
		t.Errorf("%s ID = %d, want %d", label, got.ID, want.ID)
	}
	if got.Text != want.Text {
		t.Errorf("%s Text = %q, want %q", label, got.Text, want.Text)
	}
	if got.Completed != want.Completed {
		t.Errorf("%s Completed = %t, want %t", label, got.Completed, want.Completed)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) && !want.CreatedAt.IsZero() {
		t.Errorf("%s CreatedAt = %s, want %s", label, got.CreatedAt, want.CreatedAt)
	}
	if got.CompletedAt == nil && want.CompletedAt != nil {
		t.Errorf("%s CompletedAt = nil, want %s", label, *want.CompletedAt)
	} else if got.CompletedAt != nil && (want.CompletedAt == nil || !got.CompletedAt.Equal(*want.CompletedAt)) {
		t.Errorf("%s CompletedAt = %s, want %v", label, *got.CompletedAt, want.CompletedAt)
	}
	if got.Deleted != want.Deleted {
		t.Errorf("%s Deleted = %t, want %t", label, got.Deleted, want.Deleted)
	}
	if got.DeletedAt == nil && want.DeletedAt != nil {
		t.Errorf("%s DeletedAt = nil, want %s", label, *want.DeletedAt)
	} else if got.DeletedAt != nil && (want.DeletedAt == nil || !got.DeletedAt.Equal(*want.DeletedAt)) {
		t.Errorf("%s DeletedAt = %s, want %v", label, *got.DeletedAt, want.DeletedAt)
	}
}

func assertCreatedSnapshot(t *testing.T, label string, got domain.Snapshot, wantTasks []domain.Task, wantNextID int64) {
	t.Helper()
	if got.NextID != wantNextID {
		t.Errorf("%s NextID = %d, want %d", label, got.NextID, wantNextID)
	}
	if len(got.Tasks) != len(wantTasks) {
		t.Fatalf("%s task count = %d, want %d", label, len(got.Tasks), len(wantTasks))
	}
	for i := range wantTasks {
		assertCreatedTask(t, label+" task", got.Tasks[i], wantTasks[i])
	}
}

// TestEditTaskPreservesOptionalCompletion describes: Edit task preserves optional completion
//
// Edit preserves text exactly and only changes completion when explicitly provided.
func TestEditTaskPreservesOptionalCompletion(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}

// TestCompletionTransitionsPreserveTimestamps describes: Completion transitions preserve timestamps
//
// Completion transitions update or preserve UTC completion timestamps according to the requested state.
func TestCompletionTransitionsPreserveTimestamps(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
