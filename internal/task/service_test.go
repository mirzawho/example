package task_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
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
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)

	created, err := service.Create("original", true)
	if err != nil {
		t.Fatalf("create initial task: %v", err)
	}

	textWithWhitespace := "  revised text  "
	unchangedCompletion, err := service.Edit(created.ID, textWithWhitespace, nil)
	if err != nil {
		t.Fatalf("edit text without completion change: %v", err)
	}
	wantUnchangedCompletion := created
	wantUnchangedCompletion.Text = textWithWhitespace
	assertCreatedTask(t, "edit with nil completion", unchangedCompletion, wantUnchangedCompletion)

	markIncomplete := false
	emptied, err := service.Edit(created.ID, "", &markIncomplete)
	if err != nil {
		t.Fatalf("edit to empty text and incomplete: %v", err)
	}
	wantIncomplete := unchangedCompletion
	wantIncomplete.Text = ""
	wantIncomplete.Completed = false
	wantIncomplete.CompletedAt = nil
	assertCreatedTask(t, "edit to incomplete", emptied, wantIncomplete)

	markComplete := true
	completedBefore := time.Now().UTC()
	completedAgain, err := service.Edit(created.ID, "completed again", &markComplete)
	completedAfter := time.Now().UTC()
	if err != nil {
		t.Fatalf("edit back to completed: %v", err)
	}
	wantCompleted := emptied
	wantCompleted.Text = "completed again"
	wantCompleted.Completed = true
	wantCompleted.CompletedAt = completedAgain.CompletedAt
	assertCreatedTask(t, "edit to completed", completedAgain, wantCompleted)
	if completedAgain.CompletedAt == nil {
		t.Fatal("completed task CompletedAt = nil, want transition timestamp")
	}
	assertTransitionTimeWithin(t, "edit completion transition", *completedAgain.CompletedAt, completedBefore, completedAfter)

	wantTasks := []domain.Task{completedAgain}
	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read task store after edits: %v", err)
	}
	assertCreatedSnapshot(t, "snapshot after edits", snapshot, wantTasks, 2)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task store: %v", err)
	}
	assertCreatedSnapshot(t, "snapshot after edit reopen", afterReopen, wantTasks, 2)
}

// TestCompletionTransitionsPreserveTimestamps describes: Completion transitions preserve timestamps
//
// Completion transitions update or preserve UTC completion timestamps according to the requested state.
func TestCompletionTransitionsPreserveTimestamps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)

	created, err := service.Create("stable text", false)
	if err != nil {
		t.Fatalf("create initial task: %v", err)
	}

	completedBefore := time.Now().UTC()
	completedOnce, err := service.SetCompleted(created.ID, true)
	completedAfter := time.Now().UTC()
	if err != nil {
		t.Fatalf("set completed true: %v", err)
	}
	wantCompleted := created
	wantCompleted.Completed = true
	wantCompleted.CompletedAt = completedOnce.CompletedAt
	assertCreatedTask(t, "first completed transition", completedOnce, wantCompleted)
	if completedOnce.CompletedAt == nil {
		t.Fatal("CompletedAt = nil, want transition timestamp")
	}
	assertTransitionTimeWithin(t, "first completed transition", *completedOnce.CompletedAt, completedBefore, completedAfter)

	repeatedComplete, err := service.SetCompleted(created.ID, true)
	if err != nil {
		t.Fatalf("repeat completed true: %v", err)
	}
	assertCreatedTask(t, "repeated completed state", repeatedComplete, completedOnce)

	cleared, err := service.SetCompleted(created.ID, false)
	if err != nil {
		t.Fatalf("set completed false: %v", err)
	}
	wantIncomplete := completedOnce
	wantIncomplete.Completed = false
	wantIncomplete.CompletedAt = nil
	assertCreatedTask(t, "transition to incomplete", cleared, wantIncomplete)

	repeatedIncomplete, err := service.SetCompleted(created.ID, false)
	if err != nil {
		t.Fatalf("repeat completed false: %v", err)
	}
	assertCreatedTask(t, "repeated incomplete state", repeatedIncomplete, cleared)

	wantTasks := []domain.Task{repeatedIncomplete}
	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read task store after completion transitions: %v", err)
	}
	assertCreatedSnapshot(t, "snapshot after completion transitions", snapshot, wantTasks, 2)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task store: %v", err)
	}
	assertCreatedSnapshot(t, "snapshot after completion reopen", afterReopen, wantTasks, 2)
}

func assertTransitionTimeWithin(t *testing.T, label string, got, before, after time.Time) {
	t.Helper()
	if got.Location() != time.UTC {
		t.Errorf("%s location = %s, want UTC", label, got.Location())
	}
	if got.Before(before) || got.After(after) {
		t.Errorf("%s time = %s, want within [%s, %s]", label, got, before, after)
	}
}

// TestGetAndMutationsRejectAbsentOrDeletedTasks describes: Get and mutations reject absent or deleted tasks
//
// Get, Edit, and SetCompleted return ErrNotFound for invalid, absent, or soft-deleted IDs without changing stored data.
func TestGetAndMutationsRejectAbsentOrDeletedTasks(t *testing.T) {
	const fixture = `{"tasks":[{"id":1,"text":"live task","completed":false,"createdAt":"2026-12-05T10:30:00Z","completedAt":null,"deleted":false,"deletedAt":null},{"id":2,"text":"deleted task","completed":true,"createdAt":"2026-12-05T10:31:00Z","completedAt":"2026-12-05T10:32:00Z","deleted":true,"deletedAt":"2026-12-05T10:33:00Z"}],"nextId":3}`
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatalf("write task fixture: %v", err)
	}
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial task bytes: %v", err)
	}

	live, err := service.Get(1)
	if err != nil {
		t.Errorf("Get live task error = %v, want nil", err)
	} else {
		assertCreatedTask(t, "live task", live, domain.Task{
			ID:        1,
			Text:      "live task",
			Completed: false,
			CreatedAt: time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC),
			Deleted:   false,
		})
	}

	for _, id := range []int64{0, -1, 999, 2} {
		if _, err := service.Get(id); !errors.Is(err, task.ErrNotFound) {
			t.Errorf("Get(%d) error = %v, want ErrNotFound", id, err)
		}
		if _, err := service.Edit(id, "changed", nil); !errors.Is(err, task.ErrNotFound) {
			t.Errorf("Edit(%d) error = %v, want ErrNotFound", id, err)
		}
		if _, err := service.SetCompleted(id, true); !errors.Is(err, task.ErrNotFound) {
			t.Errorf("SetCompleted(%d) error = %v, want ErrNotFound", id, err)
		}
	}

	assertTaskFileBytesEqual(t, "task fixture after lookups and rejected mutations", path, before)
}

// TestTaskOperationsPropagateStorageErrors describes: Task operations propagate storage errors
//
// Task operations report storage failures without reporting success or altering corrupted data.
func TestTaskOperationsPropagateStorageErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)
	const corrupt = `{"tasks":[`
	if err := os.WriteFile(path, []byte(corrupt), 0o600); err != nil {
		t.Fatalf("write corrupt task data: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read corrupt task bytes: %v", err)
	}

	if _, err := store.Read(); err == nil {
		t.Fatal("direct storage Read error = nil, want JSON syntax error")
	} else {
		var syntaxErr *json.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Fatalf("direct storage Read error = %T (%v), want JSON syntax error", err, err)
		}
	}

	operations := []struct {
		name string
		call func() (domain.Task, error)
	}{
		{name: "Create", call: func() (domain.Task, error) { return service.Create("new task", false) }},
		{name: "Get", call: func() (domain.Task, error) { return service.Get(1) }},
		{name: "Edit", call: func() (domain.Task, error) { return service.Edit(1, "changed", nil) }},
		{name: "SetCompleted", call: func() (domain.Task, error) { return service.SetCompleted(1, true) }},
	}
	for _, operation := range operations {
		got, err := operation.call()
		if err == nil {
			t.Errorf("%s error = nil, want storage JSON error (returned task %#v)", operation.name, got)
			continue
		}
		if errors.Is(err, task.ErrNotFound) {
			t.Errorf("%s error = %v, want propagated storage error rather than ErrNotFound", operation.name, err)
		}
		var syntaxErr *json.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Errorf("%s error = %T (%v), want propagated JSON syntax error", operation.name, err, err)
		}
	}

	assertTaskFileBytesEqual(t, "corrupt task bytes after failed operations", path, before)
}

// TestConcurrentTaskCreationAssignsUniqueIDs describes: Concurrent task creation assigns unique IDs
//
// Concurrent Create calls through a shared store persist unique increasing IDs without lost tasks.
func TestConcurrentTaskCreationAssignsUniqueIDs(t *testing.T) {
	const workers = 24
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)

	start := make(chan struct{})
	type result struct {
		worker int
		task   domain.Task
	}
	results := make(chan result, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func(worker int) {
			defer wg.Done()
			<-start
			created, err := service.Create(fmt.Sprintf("task-%02d", worker), false)
			if err != nil {
				errs <- fmt.Errorf("worker %d Create: %w", worker, err)
				return
			}
			results <- result{worker: worker, task: created}
		}(worker)
	}
	close(start)
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Errorf("concurrent creation failed: %v", err)
	}

	byID := make(map[int64]domain.Task, workers)
	texts := make(map[string]bool, workers)
	successfulCreates := 0
	for result := range results {
		successfulCreates++
		created := result.task
		if created.ID < 1 || created.ID > workers {
			t.Errorf("worker %d received ID %d, want range [1,%d]", result.worker, created.ID, workers)
		}
		if previous, exists := byID[created.ID]; exists {
			t.Errorf("duplicate task ID %d for texts %q and %q", created.ID, previous.Text, created.Text)
		}
		byID[created.ID] = created
		texts[created.Text] = true
	}
	if successfulCreates != workers {
		t.Errorf("number of successful creates = %d, want %d", successfulCreates, workers)
	}
	for id := int64(1); id <= workers; id++ {
		if _, exists := byID[id]; !exists {
			t.Errorf("task ID %d missing from complete sequence", id)
		}
	}
	if len(texts) != workers {
		t.Errorf("number of unique task texts = %d, want %d", len(texts), workers)
	}

	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read task snapshot after concurrent creates: %v", err)
	}
	if snapshot.NextID != workers+1 {
		t.Errorf("snapshot NextID = %d, want %d", snapshot.NextID, workers+1)
	}
	if len(snapshot.Tasks) != workers {
		t.Fatalf("persisted task count = %d, want %d", len(snapshot.Tasks), workers)
	}
	for _, persisted := range snapshot.Tasks {
		created, exists := byID[persisted.ID]
		if !exists {
			t.Errorf("persisted unexpected task ID %d", persisted.ID)
			continue
		}
		assertCreatedTask(t, "persisted concurrent task", persisted, created)
	}

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task snapshot: %v", err)
	}
	if afterReopen.NextID != workers+1 {
		t.Errorf("reopened NextID = %d, want %d", afterReopen.NextID, workers+1)
	}
	if len(afterReopen.Tasks) != workers {
		t.Fatalf("reopened task count = %d, want %d", len(afterReopen.Tasks), workers)
	}
	for _, persisted := range afterReopen.Tasks {
		created, exists := byID[persisted.ID]
		if !exists {
			t.Errorf("reopened unexpected task ID %d", persisted.ID)
			continue
		}
		assertCreatedTask(t, "reopened concurrent task", persisted, created)
	}
}

func assertTaskFileBytesEqual(t *testing.T, label, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	if string(got) != string(want) {
		t.Errorf("%s changed: want %q, got %q", label, want, got)
	}
}

// TestTaskChangesSurviveProcessRestart describes: Task changes survive process restart
//
// A fresh process reads a created and edited task, then creates the next sequential ID.
func TestTaskChangesSurviveProcessRestart(t *testing.T) {
	const modeEnv = "EXAMPLE_TASK_RESTART_MODE"
	const pathEnv = "EXAMPLE_TASK_RESTART_PATH"
	if mode := os.Getenv(modeEnv); mode != "" {
		path := os.Getenv(pathEnv)
		store, err := storage.Open(path)
		if err != nil {
			t.Fatalf("open task store in %s helper: %v", mode, err)
		}
		service := task.New(store)
		switch mode {
		case "write":
			created, err := service.Create("before restart", false)
			if err != nil {
				t.Fatalf("create task in writer process: %v", err)
			}
			if created.ID != 1 {
				t.Fatalf("first created task ID = %d, want 1", created.ID)
			}

			completed := true
			completedBefore := time.Now().UTC()
			updated, err := service.Edit(created.ID, "persisted after restart", &completed)
			completedAfter := time.Now().UTC()
			if err != nil {
				t.Fatalf("edit task in writer process: %v", err)
			}
			want := created
			want.Text = "persisted after restart"
			want.Completed = true
			want.CompletedAt = updated.CompletedAt
			assertCreatedTask(t, "writer task after edit", updated, want)
			if updated.CompletedAt == nil {
				t.Fatal("writer task CompletedAt = nil, want completion timestamp")
			}
			assertTransitionTimeWithin(t, "writer task completion time", *updated.CompletedAt, completedBefore, completedAfter)
			expectedBytes, err := json.Marshal(updated)
			if err != nil {
				t.Fatalf("encode writer task expectation: %v", err)
			}
			if err := os.WriteFile(path+".expected", expectedBytes, 0o600); err != nil {
				t.Fatalf("write reader task expectation: %v", err)
			}
		case "read":
			persisted, err := service.Get(1)
			if err != nil {
				t.Fatalf("Get task in fresh reader process: %v", err)
			}
			expectedBytes, err := os.ReadFile(path + ".expected")
			if err != nil {
				t.Fatalf("read writer task expectation: %v", err)
			}
			var expected domain.Task
			if err := json.Unmarshal(expectedBytes, &expected); err != nil {
				t.Fatalf("decode writer task expectation: %v", err)
			}
			assertCreatedTask(t, "task after process restart", persisted, expected)
			if persisted.ID != 1 {
				t.Errorf("persisted task ID = %d, want 1", persisted.ID)
			}
			if persisted.Text != "persisted after restart" {
				t.Errorf("persisted task Text = %q, want %q", persisted.Text, "persisted after restart")
			}
			if !persisted.Completed {
				t.Error("persisted task Completed = false, want true")
			}
			if persisted.CreatedAt.IsZero() || persisted.CreatedAt.Location() != time.UTC {
				t.Errorf("persisted CreatedAt = %s (%s), want nonzero UTC time", persisted.CreatedAt, persisted.CreatedAt.Location())
			}
			if persisted.CompletedAt == nil {
				t.Fatal("persisted CompletedAt = nil, want completion time")
			}
			if persisted.CompletedAt.Location() != time.UTC {
				t.Errorf("persisted CompletedAt location = %s, want UTC", persisted.CompletedAt.Location())
			}
			if persisted.CompletedAt.Before(persisted.CreatedAt) {
				t.Errorf("persisted CompletedAt %s precedes CreatedAt %s", *persisted.CompletedAt, persisted.CreatedAt)
			}
			if persisted.Deleted || persisted.DeletedAt != nil {
				t.Errorf("persisted deletion fields = (%t, %v), want (false, nil)", persisted.Deleted, persisted.DeletedAt)
			}

			next, err := service.Create("created by reader", false)
			if err != nil {
				t.Fatalf("create next task in reader process: %v", err)
			}
			if next.ID != 2 {
				t.Errorf("next task ID after process restart = %d, want 2", next.ID)
			}
			snapshot, err := store.Read()
			if err != nil {
				t.Fatalf("read task snapshot in reader process: %v", err)
			}
			if snapshot.NextID != 3 {
				t.Errorf("snapshot NextID after reader create = %d, want 3", snapshot.NextID)
			}
		case "":
			t.Fatal("restart helper mode is empty")
		default:
			t.Fatalf("unknown restart helper mode %q", mode)
		}
		return
	}

	path := filepath.Join(t.TempDir(), "tasks.json")
	for _, mode := range []string{"write", "read"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestTaskChangesSurviveProcessRestart$")
		cmd.Env = append(os.Environ(), modeEnv+"="+mode, pathEnv+"="+path)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s helper process failed: %v\n%s", mode, err, output)
		}
	}
}

// TestListFiltersLiveTasksInclusivelyInIDOrder describes: List filters live tasks inclusively in ID order
//
// List applies optional completion and inclusive creation-time filters together, excludes deleted tasks and orders by ID.
func TestListFiltersLiveTasksInclusivelyInIDOrder(t *testing.T) {
	time1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	time2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	time3 := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	fixture := domain.Snapshot{
		Tasks: []domain.Task{
			{ID: 4, Text: "four", Completed: true, CreatedAt: time3, CompletedAt: timePtr(time3.Add(time.Hour))},
			{ID: 2, Text: "two", CreatedAt: time2},
			{ID: 1, Text: "one", Completed: true, CreatedAt: time1, CompletedAt: timePtr(time1.Add(time.Hour))},
			{ID: 3, Text: "deleted", Completed: true, CreatedAt: time2, CompletedAt: timePtr(time2.Add(time.Hour)), Deleted: true, DeletedAt: timePtr(time2.Add(2 * time.Hour))},
		},
		NextID: 5,
	}
	path := filepath.Join(t.TempDir(), "tasks.json")
	writeTaskListFixture(t, path, fixture)
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)

	completedTrue := true
	completedFalse := false
	tests := []struct {
		name    string
		filter  task.Filter
		wantIDs []int64
	}{
		{name: "all live tasks", wantIDs: []int64{1, 2, 4}},
		{name: "completed true", filter: task.Filter{Completed: &completedTrue}, wantIDs: []int64{1, 4}},
		{name: "completed false", filter: task.Filter{Completed: &completedFalse}, wantIDs: []int64{2}},
		{name: "inclusive created from", filter: task.Filter{CreatedFrom: &time2}, wantIDs: []int64{2, 4}},
		{name: "inclusive created to", filter: task.Filter{CreatedTo: &time2}, wantIDs: []int64{1, 2}},
		{name: "combined inclusive range and completion", filter: task.Filter{CreatedFrom: &time2, CreatedTo: &time3, Completed: &completedTrue}, wantIDs: []int64{4}},
		{name: "equal date bounds with deleted exclusion", filter: task.Filter{CreatedFrom: &time2, CreatedTo: &time2}, wantIDs: []int64{2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.List(tt.filter, 0, 0)
			if err != nil {
				t.Fatalf("List error: %v", err)
			}
			assertListPage(t, tt.name, got, tt.wantIDs, 1, 25, len(tt.wantIDs), false)
		})
	}
}

// TestListPaginatesFilteredResults describes: List paginates filtered results
//
// List applies page defaults and limits and returns total filtered count and has-next metadata safely.
func TestListPaginatesFilteredResults(t *testing.T) {
	base := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	tasks := make([]domain.Task, 0, 32)
	for id := int64(1); id <= 30; id++ {
		completedAt := base.Add(time.Hour)
		tasks = append(tasks, domain.Task{
			ID:          id,
			Text:        fmt.Sprintf("task-%02d", id),
			Completed:   true,
			CreatedAt:   base,
			CompletedAt: &completedAt,
		})
	}
	tasks = append(tasks,
		domain.Task{ID: 31, Text: "deleted matching task", Completed: true, CreatedAt: base, CompletedAt: timePtr(base.Add(time.Hour)), Deleted: true, DeletedAt: timePtr(base.Add(2 * time.Hour))},
		domain.Task{ID: 32, Text: "live nonmatching task", CreatedAt: base},
	)
	fixture := domain.Snapshot{Tasks: tasks, NextID: 33}
	path := filepath.Join(t.TempDir(), "tasks.json")
	writeTaskListFixture(t, path, fixture)
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)
	completed := true
	filter := task.Filter{Completed: &completed}
	allIDs := int64Range(1, 30)

	first, err := service.List(filter, 0, 0)
	if err != nil {
		t.Fatalf("List default page: %v", err)
	}
	assertListPage(t, "default page", first, int64Range(1, 25), 1, 25, 30, true)
	firstSmall, err := service.List(filter, 1, 12)
	if err != nil {
		t.Fatalf("List first small page: %v", err)
	}
	assertListPage(t, "first small page", firstSmall, int64Range(1, 12), 1, 12, 30, true)

	middle, err := service.List(filter, 2, 12)
	if err != nil {
		t.Fatalf("List middle page: %v", err)
	}
	assertListPage(t, "middle page", middle, int64Range(13, 24), 2, 12, 30, true)

	last, err := service.List(filter, 3, 12)
	if err != nil {
		t.Fatalf("List last page: %v", err)
	}
	assertListPage(t, "last page", last, int64Range(25, 30), 3, 12, 30, false)

	outOfRange, err := service.List(filter, 4, 12)
	if err != nil {
		t.Fatalf("List out-of-range page: %v", err)
	}
	assertListPage(t, "out-of-range page", outOfRange, []int64{}, 4, 12, 30, false)
	if outOfRange.Tasks == nil {
		t.Error("out-of-range Tasks = nil, want empty non-nil slice")
	}

	seen := make(map[int64]bool, len(allIDs))
	for _, page := range []task.Page{firstSmall, middle, last} {
		for _, listed := range page.Tasks {
			if seen[listed.ID] {
				t.Errorf("ID %d appeared on multiple pages", listed.ID)
			}
			seen[listed.ID] = true
		}
	}
	if len(seen) != len(allIDs) {
		t.Errorf("unique IDs across pages = %d, want %d", len(seen), len(allIDs))
	}

	hundred, err := service.List(filter, 1, 100)
	if err != nil {
		t.Fatalf("List perPage 100: %v", err)
	}
	assertListPage(t, "perPage 100", hundred, allIDs, 1, 100, 30, false)

	equalBounds := task.Filter{Completed: &completed, CreatedFrom: &base, CreatedTo: &base}
	equal, err := service.List(equalBounds, 0, 0)
	if err != nil {
		t.Fatalf("List equal date bounds: %v", err)
	}
	assertListPage(t, "equal date bounds", equal, int64Range(1, 25), 1, 25, 30, true)

	maxInt := int(^uint(0) >> 1)
	maxPage, err := service.List(filter, maxInt, 12)
	if err != nil {
		t.Fatalf("List maximum int page: %v", err)
	}
	assertListPage(t, "maximum int page", maxPage, []int64{}, maxInt, 12, 30, false)
	if maxPage.Tasks == nil {
		t.Error("maximum int page Tasks = nil, want empty non-nil slice")
	}

	fromAfter := base.Add(time.Hour)
	toBefore := base
	invalid := []struct {
		name   string
		filter task.Filter
		page   int
		size   int
	}{
		{name: "negative page", filter: filter, page: -1, size: 10},
		{name: "negative perPage", filter: filter, page: 1, size: -1},
		{name: "perPage above max", filter: filter, page: 1, size: 101},
		{name: "reversed dates", filter: task.Filter{CreatedFrom: &fromAfter, CreatedTo: &toBefore}, page: 1, size: 10},
	}
	for _, invalidCase := range invalid {
		t.Run(invalidCase.name, func(t *testing.T) {
			if _, err := service.List(invalidCase.filter, invalidCase.page, invalidCase.size); !errors.Is(err, task.ErrInvalidArgument) {
				t.Errorf("List error = %v, want ErrInvalidArgument", err)
			}
		})
	}
}

func writeTaskListFixture(t *testing.T, path string, snapshot domain.Snapshot) {
	t.Helper()
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal task list fixture: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write task list fixture: %v", err)
	}
}

func assertListPage(t *testing.T, label string, got task.Page, wantIDs []int64, wantPage, wantPerPage, wantCount int, wantHasNext bool) {
	t.Helper()
	if got.Page != wantPage || got.PerPage != wantPerPage {
		t.Errorf("%s page metadata = (%d, %d), want (%d, %d)", label, got.Page, got.PerPage, wantPage, wantPerPage)
	}
	if got.Count != wantCount {
		t.Errorf("%s Count = %d, want %d", label, got.Count, wantCount)
	}
	if got.HasNext != wantHasNext {
		t.Errorf("%s HasNext = %t, want %t", label, got.HasNext, wantHasNext)
	}
	if got.Tasks == nil {
		t.Errorf("%s Tasks = nil, want non-nil slice", label)
	}
	if len(got.Tasks) != len(wantIDs) {
		t.Fatalf("%s task count = %d, want %d", label, len(got.Tasks), len(wantIDs))
	}
	for i, wantID := range wantIDs {
		if got.Tasks[i].ID != wantID {
			t.Errorf("%s task[%d] ID = %d, want %d", label, i, got.Tasks[i].ID, wantID)
		}
	}
}

func int64Range(first, last int64) []int64 {
	if last < first {
		return []int64{}
	}
	ids := make([]int64, 0, last-first+1)
	for id := first; id <= last; id++ {
		ids = append(ids, id)
	}
	return ids
}

func timePtr(value time.Time) *time.Time {
	return &value
}

// TestDeleteRetainsTaskAndHidesItPersistently describes: Delete retains task and hides it persistently
//
// Soft deletion returns the stored task with a UTC deletion timestamp, hides it from List and Get, and survives reopen.
func TestDeleteRetainsTaskAndHidesItPersistently(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)

	deletedTask, err := service.Create("delete me", true)
	if err != nil {
		t.Fatalf("create task to delete: %v", err)
	}
	keptTask, err := service.Create("keep me", false)
	if err != nil {
		t.Fatalf("create task to keep: %v", err)
	}

	deleteBefore := time.Now().UTC()
	gotDeleted, err := service.Delete(deletedTask.ID)
	deleteAfter := time.Now().UTC()
	if err != nil {
		t.Fatalf("delete task: %v", err)
	}
	wantDeleted := deletedTask
	wantDeleted.Deleted = true
	wantDeleted.DeletedAt = gotDeleted.DeletedAt
	assertCreatedTask(t, "deleted task result", gotDeleted, wantDeleted)
	if gotDeleted.DeletedAt == nil {
		t.Fatal("DeletedAt = nil, want deletion timestamp")
	}
	assertTransitionTimeWithin(t, "deleted task timestamp", *gotDeleted.DeletedAt, deleteBefore, deleteAfter)

	if _, err := service.Get(deletedTask.ID); !errors.Is(err, task.ErrNotFound) {
		t.Errorf("Get deleted task error = %v, want ErrNotFound", err)
	}
	page, err := service.List(task.Filter{}, 0, 0)
	if err != nil {
		t.Fatalf("List after delete: %v", err)
	}
	assertListPage(t, "List after delete", page, []int64{keptTask.ID}, 1, 25, 1, false)

	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read task store after delete: %v", err)
	}
	wantDeletedTasks := deletedTask
	wantDeletedTasks.Deleted = true
	wantDeletedTasks.DeletedAt = gotDeleted.DeletedAt
	assertCreatedSnapshot(t, "snapshot after delete", snapshot, []domain.Task{wantDeletedTasks, keptTask}, 3)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task store: %v", err)
	}
	assertCreatedSnapshot(t, "snapshot after reopen", afterReopen, []domain.Task{wantDeletedTasks, keptTask}, 3)

	beforeRejectedDeletes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read task file before rejected deletes: %v", err)
	}
	invalidIDs := []struct {
		name string
		id   int64
	}{
		{name: "already deleted", id: deletedTask.ID},
		{name: "missing", id: 99},
		{name: "zero", id: 0},
		{name: "negative", id: -1},
	}
	for _, invalidID := range invalidIDs {
		t.Run(invalidID.name, func(t *testing.T) {
			if _, err := service.Delete(invalidID.id); !errors.Is(err, task.ErrNotFound) {
				t.Errorf("Delete(%d) error = %v, want ErrNotFound", invalidID.id, err)
			}
			assertTaskFileBytesEqual(t, "task file after rejected delete", path, beforeRejectedDeletes)
		})
	}
}

// TestListAndDeletePropagateStorageErrors describes: List and delete propagate storage errors
//
// List and Delete propagate real storage errors without overwriting invalid data.
func TestListAndDeletePropagateStorageErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)
	corrupt := []byte(`{"tasks":[broken json`)
	if err := os.WriteFile(path, corrupt, 0o600); err != nil {
		t.Fatalf("write corrupt task snapshot: %v", err)
	}

	if _, err := service.List(task.Filter{}, 1, 25); err == nil {
		t.Fatal("List error = nil, want JSON syntax error")
	} else {
		var syntaxErr *json.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Errorf("List error = %T (%v), want JSON syntax error", err, err)
		}
		if errors.Is(err, task.ErrNotFound) {
			t.Errorf("List error = %v, want storage JSON error rather than ErrNotFound", err)
		}
	}
	assertTaskFileBytesEqual(t, "corrupt bytes after List", path, corrupt)

	if _, err := service.Delete(1); err == nil {
		t.Fatal("Delete error = nil, want JSON syntax error")
	} else {
		var syntaxErr *json.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Errorf("Delete error = %T (%v), want JSON syntax error", err, err)
		}
		if errors.Is(err, task.ErrNotFound) {
			t.Errorf("Delete error = %v, want storage JSON error rather than ErrNotFound", err)
		}
	}
	assertTaskFileBytesEqual(t, "corrupt bytes after Delete", path, corrupt)
}

// TestSoftDeleteSurvivesProcessRestart describes: Soft delete survives process restart
//
// A fresh process observes the hidden deleted task and its persisted tombstone after the deleting process exits.
func TestSoftDeleteSurvivesProcessRestart(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}

// TestConcurrentListAndDeleteRemainConsistent describes: Concurrent list and delete remain consistent
//
// Concurrent list and delete operations on a shared store return consistent snapshots under the race detector.
func TestConcurrentListAndDeleteRemainConsistent(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
