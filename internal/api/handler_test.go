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
	path := filepath.Join(t.TempDir(), "tasks.json")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	server := httptest.NewServer(api.New(task.New(store)))
	defer server.Close()
	client := server.Client()
	endpoint := server.URL + "/api/v1/tasks"

	createResponse := doAPIRequest(t, client, http.MethodPost, endpoint, `{"text":"original text","completed":true}`)
	if createResponse.StatusCode != http.StatusCreated {
		createResponse.Body.Close()
		t.Fatalf("POST task status = %d, want 201", createResponse.StatusCode)
	}
	assertJSONContentType(t, createResponse)
	var createdEnvelope apiTaskEnvelope
	if err := json.NewDecoder(createResponse.Body).Decode(&createdEnvelope); err != nil {
		createResponse.Body.Close()
		t.Fatalf("decode POST response: %v", err)
	}
	createResponse.Body.Close()
	created := createdEnvelope.Data
	if created.ID != 1 || created.Text != "original text" || !created.Completed || created.Deleted || created.DeletedAt != nil {
		t.Fatalf("created task = %#v, want initial completed task ID 1", created)
	}
	if created.CompletedAt == nil || !created.CompletedAt.Equal(created.CreatedAt) {
		t.Fatalf("created CompletedAt = %v, want CreatedAt %s", created.CompletedAt, created.CreatedAt)
	}

	patchResponse := doAPIRequest(t, client, http.MethodPatch, endpoint+"/1", `{"text":"  revised text  "}`)
	if patchResponse.StatusCode != http.StatusOK {
		patchResponse.Body.Close()
		t.Fatalf("PATCH task status = %d, want 200", patchResponse.StatusCode)
	}
	assertJSONContentType(t, patchResponse)
	var editedEnvelope apiTaskEnvelope
	if err := json.NewDecoder(patchResponse.Body).Decode(&editedEnvelope); err != nil {
		patchResponse.Body.Close()
		t.Fatalf("decode PATCH response: %v", err)
	}
	patchResponse.Body.Close()
	edited := editedEnvelope.Data
	wantEdited := created
	wantEdited.Text = "  revised text  "
	assertAPITaskEqual(t, "PATCH text only", edited, wantEdited)

	completedResponse := doAPIRequest(t, client, http.MethodPatch, endpoint+"/1/completed", `{"completed":false}`)
	if completedResponse.StatusCode != http.StatusOK {
		completedResponse.Body.Close()
		t.Fatalf("PATCH completed false status = %d, want 200", completedResponse.StatusCode)
	}
	assertJSONContentType(t, completedResponse)
	var incompleteEnvelope apiTaskEnvelope
	if err := json.NewDecoder(completedResponse.Body).Decode(&incompleteEnvelope); err != nil {
		completedResponse.Body.Close()
		t.Fatalf("decode PATCH completed false response: %v", err)
	}
	completedResponse.Body.Close()
	incomplete := incompleteEnvelope.Data
	wantIncomplete := edited
	wantIncomplete.Completed = false
	wantIncomplete.CompletedAt = nil
	assertAPITaskEqual(t, "PATCH completed false", incomplete, wantIncomplete)

	completedBefore := time.Now().UTC()
	completedResponse = doAPIRequest(t, client, http.MethodPatch, endpoint+"/1/completed", `{"completed":true}`)
	completedAfter := time.Now().UTC()
	if completedResponse.StatusCode != http.StatusOK {
		completedResponse.Body.Close()
		t.Fatalf("PATCH completed true status = %d, want 200", completedResponse.StatusCode)
	}
	assertJSONContentType(t, completedResponse)
	var completedEnvelope apiTaskEnvelope
	if err := json.NewDecoder(completedResponse.Body).Decode(&completedEnvelope); err != nil {
		completedResponse.Body.Close()
		t.Fatalf("decode PATCH completed true response: %v", err)
	}
	completedResponse.Body.Close()
	completed := completedEnvelope.Data
	if completed.ID != created.ID || completed.Text != edited.Text || !completed.Completed || !completed.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("PATCH completed true task = %#v, want ID/text/CreatedAt preserved and completed", completed)
	}
	if completed.CompletedAt == nil {
		t.Fatal("PATCH completed true CompletedAt = nil, want transition timestamp")
	}
	assertAPITimeWithin(t, "PATCH completed true timestamp", *completed.CompletedAt, completedBefore, completedAfter)
	if completed.Deleted || completed.DeletedAt != nil {
		t.Errorf("PATCH completed true deletion fields = (%t, %v), want (false, nil)", completed.Deleted, completed.DeletedAt)
	}

	finalPatchResponse := doAPIRequest(t, client, http.MethodPatch, endpoint+"/1", `{"text":"final text","completed":false}`)
	if finalPatchResponse.StatusCode != http.StatusOK {
		finalPatchResponse.Body.Close()
		t.Fatalf("PATCH explicit completed false status = %d, want 200", finalPatchResponse.StatusCode)
	}
	assertJSONContentType(t, finalPatchResponse)
	var finalPatchEnvelope apiTaskEnvelope
	if err := json.NewDecoder(finalPatchResponse.Body).Decode(&finalPatchEnvelope); err != nil {
		finalPatchResponse.Body.Close()
		t.Fatalf("decode PATCH explicit completed false response: %v", err)
	}
	finalPatchResponse.Body.Close()
	finalPatch := finalPatchEnvelope.Data
	wantFinalPatch := completed
	wantFinalPatch.Text = "final text"
	wantFinalPatch.Completed = false
	wantFinalPatch.CompletedAt = nil
	assertAPITaskEqual(t, "PATCH explicit completed false", finalPatch, wantFinalPatch)

	deleteBefore := time.Now().UTC()
	deleteResponse := doAPIRequest(t, client, http.MethodDelete, endpoint+"/1", "")
	deleteAfter := time.Now().UTC()
	if deleteResponse.StatusCode != http.StatusOK {
		deleteResponse.Body.Close()
		t.Fatalf("DELETE task status = %d, want 200", deleteResponse.StatusCode)
	}
	assertJSONContentType(t, deleteResponse)
	var deletedEnvelope apiTaskEnvelope
	if err := json.NewDecoder(deleteResponse.Body).Decode(&deletedEnvelope); err != nil {
		deleteResponse.Body.Close()
		t.Fatalf("decode DELETE response: %v", err)
	}
	deleteResponse.Body.Close()
	deleted := deletedEnvelope.Data
	wantDeleted := finalPatch
	wantDeleted.Deleted = true
	wantDeleted.DeletedAt = deleted.DeletedAt
	assertAPITaskEqual(t, "DELETE result", deleted, wantDeleted)
	if deleted.DeletedAt == nil {
		t.Fatal("DELETE DeletedAt = nil, want deletion timestamp")
	}
	assertAPITimeWithin(t, "DELETE timestamp", *deleted.DeletedAt, deleteBefore, deleteAfter)

	listResponse := doAPIRequest(t, client, http.MethodGet, endpoint, "")
	if listResponse.StatusCode != http.StatusOK {
		listResponse.Body.Close()
		t.Fatalf("GET tasks after delete status = %d, want 200", listResponse.StatusCode)
	}
	var listEnvelope apiListEnvelope
	if err := json.NewDecoder(listResponse.Body).Decode(&listEnvelope); err != nil {
		listResponse.Body.Close()
		t.Fatalf("decode GET after delete response: %v", err)
	}
	listResponse.Body.Close()
	assertAPITaskIDs(t, "GET after delete", listEnvelope.Data, []int64{})
	if listEnvelope.Pagination.Count != 0 || listEnvelope.Pagination.Page != 1 || listEnvelope.Pagination.PerPage != 25 || listEnvelope.Pagination.HasNext {
		t.Errorf("GET after delete pagination = %#v, want empty default page", listEnvelope.Pagination)
	}

	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read tombstone from store: %v", err)
	}
	if len(snapshot.Tasks) != 1 || snapshot.NextID != 2 {
		t.Fatalf("stored snapshot after delete = %#v, want one tombstone and NextID 2", snapshot)
	}
	assertAPITaskEqual(t, "stored tombstone", snapshot.Tasks[0], deleted)

	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen task store: %v", err)
	}
	reopenedSnapshot, err := reopened.Read()
	if err != nil {
		t.Fatalf("read reopened task store: %v", err)
	}
	if len(reopenedSnapshot.Tasks) != 1 || reopenedSnapshot.NextID != 2 {
		t.Fatalf("reopened snapshot = %#v, want retained tombstone and NextID 2", reopenedSnapshot)
	}
	assertAPITaskEqual(t, "reopened tombstone", reopenedSnapshot.Tasks[0], deleted)
	reopenedServer := httptest.NewServer(api.New(task.New(reopened)))
	defer reopenedServer.Close()
	reopenedListResponse := doAPIRequest(t, reopenedServer.Client(), http.MethodGet, reopenedServer.URL+"/api/v1/tasks", "")
	if reopenedListResponse.StatusCode != http.StatusOK {
		reopenedListResponse.Body.Close()
		t.Fatalf("GET after reopen status = %d, want 200", reopenedListResponse.StatusCode)
	}
	var reopenedList apiListEnvelope
	if err := json.NewDecoder(reopenedListResponse.Body).Decode(&reopenedList); err != nil {
		reopenedListResponse.Body.Close()
		t.Fatalf("decode GET after reopen: %v", err)
	}
	reopenedListResponse.Body.Close()
	assertAPITaskIDs(t, "GET after reopen", reopenedList.Data, []int64{})
	if reopenedList.Pagination.Count != 0 {
		t.Errorf("GET after reopen Count = %d, want 0", reopenedList.Pagination.Count)
	}

	repeatDelete := doAPIRequest(t, client, http.MethodDelete, endpoint+"/1", "")
	if repeatDelete.StatusCode != http.StatusNotFound {
		repeatDelete.Body.Close()
		t.Errorf("repeat DELETE status = %d, want 404", repeatDelete.StatusCode)
	}
	assertJSONContentType(t, repeatDelete)
	repeatDelete.Body.Close()
}

func assertAPITaskEqual(t *testing.T, label string, got, want domain.Task) {
	t.Helper()
	if got.ID != want.ID || got.Text != want.Text || got.Completed != want.Completed {
		t.Errorf("%s identity/state = (%d, %q, %t), want (%d, %q, %t)", label, got.ID, got.Text, got.Completed, want.ID, want.Text, want.Completed)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("%s CreatedAt = %s, want %s", label, got.CreatedAt, want.CreatedAt)
	}
	if (got.CompletedAt == nil) != (want.CompletedAt == nil) || got.CompletedAt != nil && !got.CompletedAt.Equal(*want.CompletedAt) {
		t.Errorf("%s CompletedAt = %v, want %v", label, got.CompletedAt, want.CompletedAt)
	}
	if got.Deleted != want.Deleted {
		t.Errorf("%s Deleted = %t, want %t", label, got.Deleted, want.Deleted)
	}
	if (got.DeletedAt == nil) != (want.DeletedAt == nil) || got.DeletedAt != nil && !got.DeletedAt.Equal(*want.DeletedAt) {
		t.Errorf("%s DeletedAt = %v, want %v", label, got.DeletedAt, want.DeletedAt)
	}
}

func assertAPITimeWithin(t *testing.T, label string, got, before, after time.Time) {
	t.Helper()
	if got.Location() != time.UTC {
		t.Errorf("%s location = %s, want UTC", label, got.Location())
	}
	if got.Before(before) || got.After(after) {
		t.Errorf("%s = %s, want within [%s, %s]", label, got, before, after)
	}
}

// TestRejectInvalidRESTInputAndMapErrors describes: Reject invalid REST input and map errors
//
// Invalid requests, absent tasks, unsupported methods and storage failures return the documented JSON status without mutating data.
func TestRejectInvalidRESTInputAndMapErrors(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
