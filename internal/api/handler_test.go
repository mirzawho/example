package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/api"
	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
	"github.com/mirzawho/example/internal/task"
)

type apiTaskEnvelope struct {
	Data domain.Task `json:"data"`
}

type apiListEnvelope struct {
	Data       []domain.Task `json:"data"`
	Pagination struct {
		Page    int  `json:"page"`
		PerPage int  `json:"perpage"`
		HasNext bool `json:"has_next"`
		Count   int  `json:"count"`
	} `json:"pagination"`
}

// TestCreateAndListTasksWithPagination describes: Create and list tasks with pagination
//
// POST creates tasks and GET lists stored tasks with filtered pagination metadata.
func TestCreateAndListTasksWithPagination(t *testing.T) {
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)
	fixture := domain.Snapshot{
		Tasks: []domain.Task{
			{ID: 2, Text: "boundary completed", Completed: true, CreatedAt: end, CompletedAt: timePtr(end.Add(time.Hour))},
			{ID: 3, Text: "deleted", Completed: true, CreatedAt: start, CompletedAt: timePtr(start.Add(time.Hour)), Deleted: true, DeletedAt: timePtr(start.Add(2 * time.Hour))},
			{ID: 1, Text: "boundary incomplete", CreatedAt: start},
		},
		NextID: 4,
	}
	path := filepath.Join(t.TempDir(), "tasks.json")
	writeAPIFixture(t, path, fixture)
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	service := task.New(store)
	server := httptest.NewServer(api.New(service))
	defer server.Close()
	client := server.Client()
	endpoint := server.URL + "/api/v1/tasks"

	creates := []struct {
		body      string
		text      string
		completed bool
	}{
		{body: `{"text":"  preserve whitespace  ","completed":false}`, text: "  preserve whitespace  "},
		{body: `{"text":"","completed":true}`, text: "", completed: true},
		{body: `{"text":"completion omitted"}`, text: "completion omitted"},
	}
	for i, input := range creates {
		before := time.Now().UTC()
		response := doAPIRequest(t, client, http.MethodPost, endpoint, input.body)
		after := time.Now().UTC()
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("POST task %d status = %d, want 201", i+1, response.StatusCode)
		}
		assertJSONContentType(t, response)
		var envelope apiTaskEnvelope
		if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
			response.Body.Close()
			t.Fatalf("decode POST task %d response: %v", i+1, err)
		}
		response.Body.Close()
		got := envelope.Data
		wantID := int64(i + 4)
		if got.ID != wantID || got.Text != input.text || got.Completed != input.completed {
			t.Errorf("POST task %d data = (%d, %q, %t), want (%d, %q, %t)", i+1, got.ID, got.Text, got.Completed, wantID, input.text, input.completed)
		}
		if got.CreatedAt.Location() != time.UTC || got.CreatedAt.Before(before) || got.CreatedAt.After(after) {
			t.Errorf("POST task %d CreatedAt = %s (%s), want UTC within [%s, %s]", i+1, got.CreatedAt, got.CreatedAt.Location(), before, after)
		}
		if input.completed {
			if got.CompletedAt == nil || !got.CompletedAt.Equal(got.CreatedAt) {
				t.Errorf("POST task %d CompletedAt = %v, want CreatedAt %s", i+1, got.CompletedAt, got.CreatedAt)
			}
		} else if got.CompletedAt != nil {
			t.Errorf("POST task %d CompletedAt = %s, want nil", i+1, *got.CompletedAt)
		}
		if got.Deleted || got.DeletedAt != nil {
			t.Errorf("POST task %d deletion fields = (%t, %v), want (false, nil)", i+1, got.Deleted, got.DeletedAt)
		}
	}

	list := func(query string, wantIDs []int64, page, perPage, count int, hasNext bool) apiListEnvelope {
		t.Helper()
		response := doAPIRequest(t, client, http.MethodGet, endpoint+query, "")
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			t.Fatalf("GET tasks%s status = %d, want 200", query, response.StatusCode)
		}
		assertJSONContentType(t, response)
		var envelope apiListEnvelope
		if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
			response.Body.Close()
			t.Fatalf("decode GET tasks%s response: %v", query, err)
		}
		response.Body.Close()
		if envelope.Pagination.Page != page || envelope.Pagination.PerPage != perPage || envelope.Pagination.Count != count || envelope.Pagination.HasNext != hasNext {
			t.Errorf("GET tasks%s pagination = (%d, %d, %t, %d), want (%d, %d, %t, %d)", query, envelope.Pagination.Page, envelope.Pagination.PerPage, envelope.Pagination.HasNext, envelope.Pagination.Count, page, perPage, hasNext, count)
		}
		assertAPITaskIDs(t, query, envelope.Data, wantIDs)
		return envelope
	}

	allIDs := []int64{1, 2, 4, 5, 6}
	defaultList := list("", allIDs, 1, 25, 5, false)
	list("?completed=true", []int64{2, 5}, 1, 25, 2, false)
	list("?completed=false", []int64{1, 4, 6}, 1, 25, 3, false)
	list("?completed=null", allIDs, 1, 25, 5, false)

	query := url.Values{}
	query.Set("createdFrom", start.Format(time.RFC3339))
	query.Set("createdTo", end.Format(time.RFC3339))
	query.Set("completed", "true")
	list("?"+query.Encode(), []int64{2}, 1, 25, 1, false)
	query = url.Values{}
	query.Set("createdTo", start.Format("2006-01-02"))
	list("?"+query.Encode(), []int64{1}, 1, 25, 1, false)

	list("?perpage=2", []int64{1, 2}, 1, 2, 5, true)
	list("?page=2&perpage=2", []int64{4, 5}, 2, 2, 5, true)
	list("?page=3&perpage=2", []int64{6}, 3, 2, 5, false)

	beforeReopen, err := store.Read()
	if err != nil {
		t.Fatalf("read task store before reopen: %v", err)
	}
	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	afterReopen, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task store: %v", err)
	}
	wantBeforeBytes, err := json.Marshal(beforeReopen)
	if err != nil {
		t.Fatalf("marshal snapshot before reopen: %v", err)
	}
	wantAfterBytes, err := json.Marshal(afterReopen)
	if err != nil {
		t.Fatalf("marshal snapshot after reopen: %v", err)
	}
	if !bytes.Equal(wantBeforeBytes, wantAfterBytes) {
		t.Errorf("snapshot changed across reopen: before %s, after %s", wantBeforeBytes, wantAfterBytes)
	}

	reopenedServer := httptest.NewServer(api.New(task.New(reopened)))
	defer reopenedServer.Close()
	reopenedResponse := doAPIRequest(t, reopenedServer.Client(), http.MethodGet, reopenedServer.URL+"/api/v1/tasks", "")
	if reopenedResponse.StatusCode != http.StatusOK {
		reopenedResponse.Body.Close()
		t.Fatalf("GET after reopen status = %d, want 200", reopenedResponse.StatusCode)
	}
	var reopenedList apiListEnvelope
	if err := json.NewDecoder(reopenedResponse.Body).Decode(&reopenedList); err != nil {
		reopenedResponse.Body.Close()
		t.Fatalf("decode GET after reopen: %v", err)
	}
	reopenedResponse.Body.Close()
	assertAPITaskIDs(t, "after reopen", reopenedList.Data, allIDs)
	if reopenedList.Pagination.Page != defaultList.Pagination.Page || reopenedList.Pagination.PerPage != defaultList.Pagination.PerPage || reopenedList.Pagination.Count != defaultList.Pagination.Count {
		t.Errorf("pagination after reopen = %#v, want %#v", reopenedList.Pagination, defaultList.Pagination)
	}
}

func writeAPIFixture(t *testing.T, path string, snapshot domain.Snapshot) {
	t.Helper()
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal API fixture: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write API fixture: %v", err)
	}
}

func doAPIRequest(t *testing.T, client *http.Client, method, target, body string) *http.Response {
	t.Helper()
	var requestBody *strings.Reader
	if body != "" {
		requestBody = strings.NewReader(body)
	} else {
		requestBody = strings.NewReader("")
	}
	request, err := http.NewRequest(method, target, requestBody)
	if err != nil {
		t.Fatalf("create %s request to %s: %v", method, target, err)
	}
	if method == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	return response
}

func assertJSONContentType(t *testing.T, response *http.Response) {
	t.Helper()
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
}

func assertAPITaskIDs(t *testing.T, label string, got []domain.Task, want []int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s task count = %d, want %d (IDs %v)", label, len(got), len(want), want)
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Errorf("%s task[%d] ID = %d, want %d", label, i, got[i].ID, id)
		}
	}
}

func timePtr(value time.Time) *time.Time {
	return &value
}

// TestEditCompleteAndDeleteTasksOverHTTP describes: Edit complete and delete tasks over HTTP
//
// PATCH edits text or completion and DELETE returns the soft-deleted task and hides it after restart.
func TestEditCompleteAndDeleteTasksOverHTTP(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
