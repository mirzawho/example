package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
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

type apiErrorEnvelope struct {
	Error string `json:"error"`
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
	path := filepath.Join(t.TempDir(), "tasks.json")
	fixture := domain.Snapshot{
		Tasks: []domain.Task{
			{ID: 1, Text: "unchanged live task", CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
			{ID: 2, Text: "deleted task", Completed: true, CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), CompletedAt: timePtr(time.Date(2025, 1, 1, 1, 0, 0, 0, time.UTC)), Deleted: true, DeletedAt: timePtr(time.Date(2025, 1, 1, 2, 0, 0, 0, time.UTC))},
		},
		NextID: 3,
	}
	writeAPIFixture(t, path, fixture)
	originalBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial fixture bytes: %v", err)
	}
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	server := httptest.NewServer(api.New(task.New(store)))
	defer server.Close()

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{name: "malformed POST JSON", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":`},
		{name: "POST root is not object", method: http.MethodPost, path: "/api/v1/tasks", body: `[]`},
		{name: "POST missing text", method: http.MethodPost, path: "/api/v1/tasks", body: `{}`},
		{name: "POST null text", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":null}`},
		{name: "POST text wrong type", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":7}`},
		{name: "POST null completed", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"new","completed":null}`},
		{name: "POST completed wrong type", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"new","completed":"yes"}`},
		{name: "POST unknown field", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"new","extra":true}`},
		{name: "POST trailing JSON", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"new"}{"text":"second"}`},
		{name: "PATCH malformed JSON", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":`},
		{name: "PATCH root null", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `null`},
		{name: "PATCH missing text", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{}`},
		{name: "PATCH null text", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":null}`},
		{name: "PATCH text wrong type", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":7}`},
		{name: "PATCH null completed", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"new","completed":null}`},
		{name: "PATCH completed wrong type", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"new","completed":"yes"}`},
		{name: "PATCH unknown field", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"new","extra":true}`},
		{name: "PATCH trailing JSON", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"new"}{"text":"second"}`},
		{name: "completion missing completed", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{}`},
		{name: "completion null completed", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{"completed":null}`},
		{name: "completion wrong type", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{"completed":"yes"}`},
		{name: "completion unknown field", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{"completed":true,"extra":true}`},
		{name: "completion trailing JSON", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{"completed":true}{"completed":false}`},
		{name: "path ID nonnumeric", method: http.MethodPatch, path: "/api/v1/tasks/nope", body: `{"text":"new"}`},
		{name: "path ID zero", method: http.MethodDelete, path: "/api/v1/tasks/0"},
		{name: "path ID negative", method: http.MethodDelete, path: "/api/v1/tasks/-1"},
		{name: "path ID overflow", method: http.MethodDelete, path: "/api/v1/tasks/999999999999999999999999"},
		{name: "boolean query", method: http.MethodGet, path: "/api/v1/tasks?completed=maybe"},
		{name: "date query", method: http.MethodGet, path: "/api/v1/tasks?createdFrom=not-a-date"},
		{name: "page zero", method: http.MethodGet, path: "/api/v1/tasks?page=0"},
		{name: "perpage nonnumeric", method: http.MethodGet, path: "/api/v1/tasks?perpage=many"},
		{name: "perpage over limit", method: http.MethodGet, path: "/api/v1/tasks?perpage=101"},
		{name: "reversed dates", method: http.MethodGet, path: "/api/v1/tasks?createdFrom=2025-01-02T00:00:00Z&createdTo=2025-01-01T00:00:00Z"},
		{name: "missing task PATCH", method: http.MethodPatch, path: "/api/v1/tasks/99", body: `{"text":"new"}`, wantStatus: http.StatusNotFound},
		{name: "deleted task PATCH", method: http.MethodPatch, path: "/api/v1/tasks/2", body: `{"text":"new"}`, wantStatus: http.StatusNotFound},
		{name: "missing task DELETE", method: http.MethodDelete, path: "/api/v1/tasks/99", wantStatus: http.StatusNotFound},
		{name: "deleted task DELETE", method: http.MethodDelete, path: "/api/v1/tasks/2", wantStatus: http.StatusNotFound},
		{name: "collection method", method: http.MethodPut, path: "/api/v1/tasks", wantStatus: http.StatusMethodNotAllowed},
		{name: "task method", method: http.MethodPut, path: "/api/v1/tasks/1", wantStatus: http.StatusMethodNotAllowed},
		{name: "completion method", method: http.MethodPut, path: "/api/v1/tasks/1/completed", wantStatus: http.StatusMethodNotAllowed},
	}
	for _, tc := range cases {
		wantStatus := tc.wantStatus
		if wantStatus == 0 {
			wantStatus = http.StatusBadRequest
		}
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, originalBytes, 0o600); err != nil {
				t.Fatalf("restore fixture before request: %v", err)
			}
			response := doJSONAPIRequest(t, server.Client(), tc.method, server.URL+tc.path, tc.body)
			assertAPIErrorResponse(t, response, wantStatus)
			response.Body.Close()
			gotBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read storage after %s: %v", tc.name, err)
			}
			if !bytes.Equal(gotBytes, originalBytes) {
				t.Errorf("storage changed after %s: before %q, after %q", tc.name, originalBytes, gotBytes)
			}
		})
	}

	corruptPath := filepath.Join(t.TempDir(), "corrupt.json")
	corrupt := []byte(`BROKEN_STORAGE_MARKER`)
	if err := os.WriteFile(corruptPath, corrupt, 0o600); err != nil {
		t.Fatalf("write corrupt snapshot: %v", err)
	}
	corruptStore, err := storage.Open(corruptPath)
	if err != nil {
		t.Fatalf("open corrupt snapshot path: %v", err)
	}
	_, storageErr := corruptStore.Read()
	if storageErr == nil {
		t.Fatal("read corrupt snapshot error = nil, want concrete storage error")
	}
	corruptServer := httptest.NewServer(api.New(task.New(corruptStore)))
	defer corruptServer.Close()
	internalErrorRequests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "corrupt GET", method: http.MethodGet, path: "/api/v1/tasks"},
		{name: "corrupt POST", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"new"}`},
		{name: "corrupt PATCH", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"new"}`},
		{name: "corrupt DELETE", method: http.MethodDelete, path: "/api/v1/tasks/1"},
	}
	for _, tc := range internalErrorRequests {
		t.Run(tc.name, func(t *testing.T) {
			response := doJSONAPIRequest(t, corruptServer.Client(), tc.method, corruptServer.URL+tc.path, tc.body)
			assertAPIErrorResponse(t, response, http.StatusInternalServerError, storageErr.Error(), "BROKEN_STORAGE_MARKER")
			response.Body.Close()
			gotBytes, err := os.ReadFile(corruptPath)
			if err != nil {
				t.Fatalf("read corrupt snapshot after %s: %v", tc.name, err)
			}
			if !bytes.Equal(gotBytes, corrupt) {
				t.Errorf("corrupt storage changed after %s: before %q, after %q", tc.name, corrupt, gotBytes)
			}
		})
	}
}

func doJSONAPIRequest(t *testing.T, client *http.Client, method, target, body string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create %s request to %s: %v", method, target, err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	return response
}

func assertAPIErrorResponse(t *testing.T, response *http.Response, wantStatus int, sensitive ...string) {
	t.Helper()
	if response.StatusCode != wantStatus {
		t.Errorf("response status = %d, want %d", response.StatusCode, wantStatus)
	}
	assertJSONContentType(t, response)
	var envelope apiErrorEnvelope
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Errorf("decode error response: %v", err)
		return
	}
	if strings.TrimSpace(envelope.Error) == "" {
		t.Error("error response has empty error field")
	}
	for _, detail := range sensitive {
		if detail != "" && strings.Contains(envelope.Error, detail) {
			t.Errorf("error response leaked internal detail %q", detail)
		}
	}
}

// TestOpenAPIDocumentsRESTContract describes: OpenAPI documents REST contract
//
// The OpenAPI document describes the actual REST paths, request and response schemas, filters and error statuses.
func TestOpenAPIDocumentsRESTContract(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "openapi.json"))
	if err != nil {
		t.Fatalf("read OpenAPI document: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode OpenAPI document JSON: %v", err)
	}
	if got, want := document["openapi"], "3.0.3"; got != want {
		t.Errorf("OpenAPI version = %v, want %s", got, want)
	}

	paths := openAPIObject(t, document, "paths")
	collection := openAPIObject(t, paths, "/api/v1/tasks")
	taskItem := openAPIObject(t, paths, "/api/v1/tasks/{id}")
	completionItem := openAPIObject(t, paths, "/api/v1/tasks/{id}/completed")
	getOperation := openAPIObject(t, collection, "get")
	postOperation := openAPIObject(t, collection, "post")
	patchOperation := openAPIObject(t, taskItem, "patch")
	deleteOperation := openAPIObject(t, taskItem, "delete")
	completionOperation := openAPIObject(t, completionItem, "patch")
	if _, exists := taskItem["get"]; exists {
		t.Error("OpenAPI documents GET /api/v1/tasks/{id}; GET-by-ID is not part of this contract")
	}

	assertOpenAPIStatuses(t, document, "GET /api/v1/tasks", getOperation, []string{"200", "400", "405", "500"})
	assertOpenAPIStatuses(t, document, "POST /api/v1/tasks", postOperation, []string{"201", "400", "405", "500"})
	assertOpenAPIStatuses(t, document, "PATCH /api/v1/tasks/{id}", patchOperation, []string{"200", "400", "404", "405", "500"})
	assertOpenAPIStatuses(t, document, "DELETE /api/v1/tasks/{id}", deleteOperation, []string{"200", "400", "404", "405", "500"})
	assertOpenAPIStatuses(t, document, "PATCH /api/v1/tasks/{id}/completed", completionOperation, []string{"200", "400", "404", "405", "500"})

	pathID := findOpenAPIParameter(t, document, taskItem, patchOperation, "id", "path")
	if pathID["required"] != true {
		t.Error("path parameter id is not required")
	}
	pathIDSchema := resolveOpenAPIObject(t, document, pathID["schema"], "path parameter id schema")
	assertOpenAPIType(t, "path parameter id", pathIDSchema, "integer")
	if minimum, ok := pathIDSchema["minimum"].(float64); !ok || minimum != 1 {
		t.Errorf("path parameter id minimum = %v, want 1", pathIDSchema["minimum"])
	}

	queryParameters := map[string]map[string]any{}
	for _, parameter := range openAPIParameters(t, document, collection, getOperation) {
		if parameter["in"] == "query" {
			if name, ok := parameter["name"].(string); ok {
				queryParameters[name] = parameter
			}
		}
	}
	for _, name := range []string{"createdFrom", "createdTo", "completed", "page", "perpage"} {
		if _, ok := queryParameters[name]; !ok {
			t.Errorf("GET /api/v1/tasks query parameter %q is undocumented", name)
		}
	}
	for _, name := range []string{"createdFrom", "createdTo"} {
		parameter := queryParameters[name]
		if parameter == nil {
			continue
		}
		schema := resolveOpenAPIObject(t, document, parameter["schema"], name+" schema")
		assertOpenAPIType(t, name, schema, "string")
		hasDate, hasDateTime := openAPIDateFormats(schema)
		description := strings.ToUpper(fmt.Sprint(parameter["description"]))
		if !(hasDate && hasDateTime) && !(strings.Contains(description, "RFC3339") && strings.Contains(description, "YYYY-MM-DD")) {
			t.Errorf("%s does not document RFC3339/date input formats", name)
		}
		if parameter["required"] == true {
			t.Errorf("%s query parameter required = true, want optional", name)
		}
	}
	if parameter := queryParameters["completed"]; parameter != nil {
		schema := resolveOpenAPIObject(t, document, parameter["schema"], "completed filter schema")
		assertOpenAPIType(t, "completed filter", schema, "string")
		enum := openAPIArray(t, schema["enum"], "completed filter enum")
		values := map[string]bool{}
		for _, value := range enum {
			if text, ok := value.(string); ok {
				values[text] = true
			}
		}
		if len(enum) != 3 || len(values) != 3 || !values["true"] || !values["false"] || !values["null"] {
			t.Errorf("completed filter enum = %v, want exactly [true false null] as strings", schema["enum"])
		}
		if !strings.Contains(strings.ToLower(fmt.Sprint(parameter["description"])), "null") {
			t.Error("completed filter description does not specify that null disables the filter")
		}
		if parameter["required"] == true {
			t.Error("completed query parameter required = true, want optional")
		}
	}
	if parameter := queryParameters["page"]; parameter != nil {
		schema := resolveOpenAPIObject(t, document, parameter["schema"], "page schema")
		assertOpenAPIType(t, "page", schema, "integer")
		assertOpenAPIDefault(t, "page", schema, float64(1))
		assertOpenAPIOptionalMinimum(t, "page", parameter, document, 1)
	}
	if parameter := queryParameters["perpage"]; parameter != nil {
		schema := resolveOpenAPIObject(t, document, parameter["schema"], "perpage schema")
		assertOpenAPIType(t, "perpage", schema, "integer")
		assertOpenAPIDefault(t, "perpage", schema, float64(25))
		assertOpenAPIOptionalMinimum(t, "perpage", parameter, document, 1)
		if maximum, ok := schema["maximum"].(float64); !ok || maximum != 100 {
			t.Errorf("perpage maximum = %v, want 100", schema["maximum"])
		}
	}

	assertOpenAPIRequestBody(t, document, "POST /api/v1/tasks", postOperation, []string{"text"}, map[string]string{"text": "string", "completed": "boolean"})
	assertOpenAPIRequestBody(t, document, "PATCH /api/v1/tasks/{id}", patchOperation, []string{"text"}, map[string]string{"text": "string", "completed": "boolean"})
	assertOpenAPIRequestBody(t, document, "PATCH /api/v1/tasks/{id}/completed", completionOperation, []string{"completed"}, map[string]string{"completed": "boolean"})
	postBody := resolveOpenAPIObject(t, document, postOperation["requestBody"], "POST request body")
	postSchema := openAPIRequestSchema(t, document, postBody, "POST request body")
	postProperties := openAPIObject(t, postSchema, "properties")
	completedSchema := resolveOpenAPIObject(t, document, postProperties["completed"], "POST completed schema")
	assertOpenAPIDefault(t, "POST completed", completedSchema, false)

	components := openAPIObject(t, document, "components")
	schemas := openAPIObject(t, components, "schemas")
	taskSchema := resolveOpenAPIObject(t, document, schemas["Task"], "Task schema")
	taskProperties := openAPIObject(t, taskSchema, "properties")
	for name, wantType := range map[string]string{
		"id": "integer", "text": "string", "completed": "boolean", "createdAt": "string",
		"completedAt": "string", "deleted": "boolean", "deletedAt": "string",
	} {
		property, ok := taskProperties[name]
		if !ok {
			t.Errorf("Task schema is missing property %q", name)
			continue
		}
		propertySchema := resolveOpenAPIObject(t, document, property, "Task."+name+" schema")
		assertOpenAPIType(t, "Task."+name, propertySchema, wantType)
	}
	assertOpenAPIRequired(t, "Task", taskSchema, []string{"id", "text", "completed", "createdAt", "completedAt", "deleted", "deletedAt"})

	getResponseSchema := openAPIResponseSchema(t, document, getOperation, "200", "GET response")
	getProperties := openAPIObject(t, getResponseSchema, "properties")
	dataSchema := resolveOpenAPIObject(t, document, getProperties["data"], "GET data schema")
	assertOpenAPIType(t, "GET data", dataSchema, "array")
	items := resolveOpenAPIObject(t, document, dataSchema["items"], "GET data items schema")
	if ref, ok := items["$ref"].(string); !ok || !strings.HasSuffix(ref, "/Task") {
		t.Errorf("GET data items reference = %v, want Task schema reference", items["$ref"])
	}
	pagination := resolveOpenAPIObject(t, document, getProperties["pagination"], "pagination schema")
	paginationProperties := openAPIObject(t, pagination, "properties")
	for name, wantType := range map[string]string{"page": "integer", "perpage": "integer", "has_next": "boolean", "count": "integer"} {
		property, ok := paginationProperties[name]
		if !ok {
			t.Errorf("pagination schema is missing property %q", name)
			continue
		}
		assertOpenAPIType(t, "pagination."+name, resolveOpenAPIObject(t, document, property, "pagination."+name), wantType)
	}
	for _, operation := range []struct {
		name string
		op   map[string]any
		code string
	}{
		{"POST response", postOperation, "201"},
		{"PATCH response", patchOperation, "200"},
		{"DELETE response", deleteOperation, "200"},
		{"completion response", completionOperation, "200"},
	} {
		schema := openAPIResponseSchema(t, document, operation.op, operation.code, operation.name)
		properties := openAPIObject(t, schema, "properties")
		data := resolveOpenAPIObject(t, document, properties["data"], operation.name+" data schema")
		if ref, ok := data["$ref"].(string); !ok || !strings.HasSuffix(ref, "/Task") {
			t.Errorf("%s data reference = %v, want Task schema reference", operation.name, data["$ref"])
		}
	}
	for _, operation := range []struct {
		name        string
		op          map[string]any
		includes404 bool
	}{
		{"GET /api/v1/tasks", getOperation, false},
		{"POST /api/v1/tasks", postOperation, false},
		{"PATCH /api/v1/tasks/{id}", patchOperation, true},
		{"DELETE /api/v1/tasks/{id}", deleteOperation, true},
		{"PATCH /api/v1/tasks/{id}/completed", completionOperation, true},
	} {
		for _, code := range []string{"400", "404", "405", "500"} {
			if code == "404" && !operation.includes404 {
				continue
			}
			responses := openAPIObject(t, operation.op, "responses")
			if _, ok := responses[code]; !ok {
				continue
			}
			errorSchema := openAPIResponseSchema(t, document, operation.op, code, operation.name+" error")
			errorProperties := openAPIObject(t, errorSchema, "properties")
			errorProperty, ok := errorProperties["error"]
			if !ok {
				t.Errorf("%s %s error schema is missing error field", operation.name, code)
				continue
			}
			assertOpenAPIType(t, operation.name+" error field", resolveOpenAPIObject(t, document, errorProperty, operation.name+" error field"), "string")
		}
	}
}

func openAPIObject(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := parent[key]
	if !ok {
		t.Fatalf("OpenAPI object is missing %q", key)
	}
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI %q has type %T, want object", key, value)
	}
	return object
}

func resolveOpenAPIObject(t *testing.T, document map[string]any, value any, label string) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s has type %T, want object", label, value)
	}
	ref, hasRef := object["$ref"].(string)
	if !hasRef {
		return object
	}
	if !strings.HasPrefix(ref, "#/") {
		t.Fatalf("%s has unsupported reference %q", label, ref)
	}
	var current any = document
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		parent, ok := current.(map[string]any)
		if !ok {
			t.Fatalf("%s reference %q traverses non-object at %q", label, ref, part)
		}
		current, ok = parent[part]
		if !ok {
			t.Fatalf("%s reference %q has missing component %q", label, ref, part)
		}
	}
	resolved, ok := current.(map[string]any)
	if !ok {
		t.Fatalf("%s reference %q resolves to %T, want object", label, ref, current)
	}
	return resolved
}

func openAPIParameters(t *testing.T, document map[string]any, pathItem, operation map[string]any) []map[string]any {
	t.Helper()
	var parameters []map[string]any
	for _, value := range append(openAPIArray(t, pathItem["parameters"], "path parameters"), openAPIArray(t, operation["parameters"], "operation parameters")...) {
		parameters = append(parameters, resolveOpenAPIObject(t, document, value, "parameter"))
	}
	return parameters
}

func openAPIArray(t *testing.T, value any, label string) []any {
	t.Helper()
	if value == nil {
		return nil
	}
	array, ok := value.([]any)
	if !ok {
		t.Fatalf("%s has type %T, want array", label, value)
	}
	return array
}

func findOpenAPIParameter(t *testing.T, document map[string]any, pathItem, operation map[string]any, name, location string) map[string]any {
	t.Helper()
	for _, parameter := range openAPIParameters(t, document, pathItem, operation) {
		if parameter["name"] == name && parameter["in"] == location {
			return parameter
		}
	}
	t.Fatalf("OpenAPI parameter %s in %s not found", name, location)
	return nil
}

func assertOpenAPIStatuses(t *testing.T, document map[string]any, label string, operation map[string]any, codes []string) {
	t.Helper()
	responses := openAPIObject(t, operation, "responses")
	for _, code := range codes {
		response := resolveOpenAPIObject(t, document, responses[code], label+" response "+code)
		content := openAPIObject(t, response, "content")
		if _, ok := content["application/json"]; !ok {
			t.Errorf("%s response %s does not document application/json", label, code)
		}
	}
}

func assertOpenAPIType(t *testing.T, label string, schema map[string]any, want string) {
	t.Helper()
	if got := schema["type"]; got != want {
		t.Errorf("%s schema type = %v, want %s", label, got, want)
	}
}

func assertOpenAPIDefault(t *testing.T, label string, schema map[string]any, want any) {
	t.Helper()
	if got := schema["default"]; got != want {
		t.Errorf("%s default = %v, want %v", label, got, want)
	}
}

func assertOpenAPIRequestBody(t *testing.T, document map[string]any, label string, operation map[string]any, required []string, propertyTypes map[string]string) {
	t.Helper()
	body := resolveOpenAPIObject(t, document, operation["requestBody"], label+" request body")
	if body["required"] != true {
		t.Errorf("%s request body required = %v, want true", label, body["required"])
	}
	schema := openAPIRequestSchema(t, document, body, label+" request body")
	assertOpenAPIType(t, label+" request", schema, "object")
	properties := openAPIObject(t, schema, "properties")
	for name, wantType := range propertyTypes {
		property, ok := properties[name]
		if !ok {
			t.Errorf("%s request is missing property %q", label, name)
			continue
		}
		assertOpenAPIType(t, label+"."+name, resolveOpenAPIObject(t, document, property, label+"."+name), wantType)
	}
	if schema["additionalProperties"] != false {
		t.Errorf("%s additionalProperties = %v, want false", label, schema["additionalProperties"])
	}
	assertOpenAPIRequired(t, label, schema, required)
}

func openAPIRequestSchema(t *testing.T, document map[string]any, body map[string]any, label string) map[string]any {
	t.Helper()
	content := openAPIObject(t, body, "content")
	jsonContent := openAPIObject(t, content, "application/json")
	return resolveOpenAPIObject(t, document, jsonContent["schema"], label+" schema")
}

func openAPIResponseSchema(t *testing.T, document map[string]any, operation map[string]any, code, label string) map[string]any {
	t.Helper()
	responses := openAPIObject(t, operation, "responses")
	response := resolveOpenAPIObject(t, document, responses[code], label+" response")
	content := openAPIObject(t, response, "content")
	jsonContent := openAPIObject(t, content, "application/json")
	return resolveOpenAPIObject(t, document, jsonContent["schema"], label+" response schema")
}

func assertOpenAPIRequired(t *testing.T, label string, schema map[string]any, want []string) {
	t.Helper()
	got := map[string]bool{}
	for _, item := range openAPIArray(t, schema["required"], label+" required fields") {
		if name, ok := item.(string); ok {
			got[name] = true
		}
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("%s required fields %v do not include %q", label, got, name)
		}
	}
}

func openAPIDateFormats(schema map[string]any) (hasDate, hasDateTime bool) {
	format, _ := schema["format"].(string)
	if format == "date" {
		hasDate = true
	}
	if format == "date-time" {
		hasDateTime = true
	}
	for _, key := range []string{"oneOf", "anyOf", "allOf"} {
		children, _ := schema[key].([]any)
		for _, value := range children {
			if child, ok := value.(map[string]any); ok {
				childDate, childDateTime := openAPIDateFormats(child)
				hasDate = hasDate || childDate
				hasDateTime = hasDateTime || childDateTime
			}
		}
	}
	return hasDate, hasDateTime
}

func assertOpenAPIOptionalMinimum(t *testing.T, label string, parameter map[string]any, document map[string]any, want float64) {
	t.Helper()
	schema := resolveOpenAPIObject(t, document, parameter["schema"], label+" schema")
	minimum, ok := schema["minimum"].(float64)
	if !ok || minimum != want {
		t.Errorf("%s minimum = %v, want %v", label, schema["minimum"], want)
	}
}

// TestCompletionFilterAcceptsOnlyDocumentedValues describes: Completion filter accepts only documented values
//
// The completed query accepts only true, false, or null and OpenAPI describes these serialized values.
func TestCompletionFilterAcceptsOnlyDocumentedValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	writeAPIFixture(t, path, domain.Snapshot{
		Tasks: []domain.Task{
			{ID: 1, Text: "incomplete"},
			{ID: 2, Text: "complete", Completed: true},
		},
		NextID: 3,
	})
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	server := httptest.NewServer(api.New(task.New(store)))
	defer server.Close()

	cases := []struct {
		name       string
		query      string
		wantStatus int
		wantIDs    []int64
	}{
		{name: "true", query: "?completed=true", wantStatus: http.StatusOK, wantIDs: []int64{2}},
		{name: "false", query: "?completed=false", wantStatus: http.StatusOK, wantIDs: []int64{1}},
		{name: "null disables filter", query: "?completed=null", wantStatus: http.StatusOK, wantIDs: []int64{1, 2}},
		{name: "omitted disables filter", wantStatus: http.StatusOK, wantIDs: []int64{1, 2}},
		{name: "empty", query: "?completed=", wantStatus: http.StatusBadRequest},
		{name: "one", query: "?completed=1", wantStatus: http.StatusBadRequest},
		{name: "zero", query: "?completed=0", wantStatus: http.StatusBadRequest},
		{name: "uppercase initial", query: "?completed=T", wantStatus: http.StatusBadRequest},
		{name: "uppercase false", query: "?completed=FALSE", wantStatus: http.StatusBadRequest},
		{name: "uppercase true", query: "?completed=TRUE", wantStatus: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before, err := store.Read()
			if err != nil {
				t.Fatalf("read snapshot before query: %v", err)
			}
			response := doAPIRequest(t, server.Client(), http.MethodGet, server.URL+"/api/v1/tasks"+tc.query, "")
			if response.StatusCode != tc.wantStatus {
				response.Body.Close()
				t.Fatalf("GET completed filter %q status = %d, want %d", tc.query, response.StatusCode, tc.wantStatus)
			}
			assertJSONContentType(t, response)
			if tc.wantStatus == http.StatusOK {
				var envelope apiListEnvelope
				if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
					response.Body.Close()
					t.Fatalf("decode GET response: %v", err)
				}
				assertAPITaskIDs(t, tc.query, envelope.Data, tc.wantIDs)
			} else {
				var envelope apiErrorEnvelope
				if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
					response.Body.Close()
					t.Fatalf("decode error response: %v", err)
				}
				if strings.TrimSpace(envelope.Error) == "" {
					t.Error("invalid completed query returned an empty error")
				}
			}
			response.Body.Close()
			after, err := store.Read()
			if err != nil {
				t.Fatalf("read snapshot after query: %v", err)
			}
			if !reflect.DeepEqual(after, before) {
				t.Errorf("GET completed filter %q mutated snapshot: before %#v, after %#v", tc.query, before, after)
			}
		})
	}

	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "openapi.json"))
	if err != nil {
		t.Fatalf("read OpenAPI document: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode OpenAPI document JSON: %v", err)
	}
	paths := openAPIObject(t, document, "paths")
	collection := openAPIObject(t, paths, "/api/v1/tasks")
	getOperation := openAPIObject(t, collection, "get")
	parameter := findOpenAPIParameter(t, document, collection, getOperation, "completed", "query")
	schema := resolveOpenAPIObject(t, document, parameter["schema"], "completed filter schema")
	assertOpenAPIType(t, "completed filter", schema, "string")
	enum := openAPIArray(t, schema["enum"], "completed filter enum")
	values := map[string]bool{}
	for _, value := range enum {
		if text, ok := value.(string); ok {
			values[text] = true
		}
	}
	if len(enum) != 3 || len(values) != 3 || !values["true"] || !values["false"] || !values["null"] {
		t.Errorf("completed filter enum = %v, want exactly [true false null] as strings", schema["enum"])
	}
	if parameter["required"] == true {
		t.Errorf("completed filter required = true, want optional")
	}
}

// TestRejectMalformedAndDuplicateRESTQueries describes: Reject malformed and duplicate REST queries
//
// All REST routes reject malformed query encoding and repeated parameters without mutating stored data.
func TestRejectMalformedAndDuplicateRESTQueries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	fixture := domain.Snapshot{
		Tasks:  []domain.Task{{ID: 1, Text: "unchanged", CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}},
		NextID: 2,
	}
	writeAPIFixture(t, path, fixture)
	originalBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial fixture: %v", err)
	}
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	server := httptest.NewServer(api.New(task.New(store)))
	defer server.Close()

	cases := []struct {
		name       string
		method     string
		path       string
		rawQuery   string
		body       string
		wantStatus int
	}{
		{name: "malformed completed value", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "completed=%ZZ", wantStatus: http.StatusBadRequest},
		{name: "malformed createdFrom value", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "createdFrom=%ZZ", wantStatus: http.StatusBadRequest},
		{name: "malformed query key", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "%ZZ=value", wantStatus: http.StatusBadRequest},
		{name: "duplicate createdFrom", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "createdFrom=2025-01-01&createdFrom=2025-01-02", wantStatus: http.StatusBadRequest},
		{name: "duplicate createdTo", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "createdTo=2025-01-01&createdTo=2025-01-02", wantStatus: http.StatusBadRequest},
		{name: "duplicate completed", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "completed=true&completed=false", wantStatus: http.StatusBadRequest},
		{name: "duplicate page", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "page=1&page=2", wantStatus: http.StatusBadRequest},
		{name: "duplicate perpage", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "perpage=25&perpage=1", wantStatus: http.StatusBadRequest},
		{name: "duplicate unknown name", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "extra=one&extra=two", wantStatus: http.StatusBadRequest},
		{name: "duplicate query on POST", method: http.MethodPost, path: "/api/v1/tasks", rawQuery: "extra=one&extra=two", body: `{"text":"new"}`, wantStatus: http.StatusBadRequest},
		{name: "duplicate query on PATCH", method: http.MethodPatch, path: "/api/v1/tasks/1", rawQuery: "page=1&page=2", body: `{"text":"changed"}`, wantStatus: http.StatusBadRequest},
		{name: "duplicate query on DELETE", method: http.MethodDelete, path: "/api/v1/tasks/1", rawQuery: "extra=one&extra=two", wantStatus: http.StatusBadRequest},
		{name: "ordinary GET query", method: http.MethodGet, path: "/api/v1/tasks", rawQuery: "page=1", wantStatus: http.StatusOK},
		{name: "ordinary POST query", method: http.MethodPost, path: "/api/v1/tasks", rawQuery: "source=control", body: `{"text":"created"}`, wantStatus: http.StatusCreated},
		{name: "ordinary PATCH query", method: http.MethodPatch, path: "/api/v1/tasks/1", rawQuery: "source=control", body: `{"text":"changed"}`, wantStatus: http.StatusOK},
		{name: "ordinary DELETE query", method: http.MethodDelete, path: "/api/v1/tasks/1", rawQuery: "source=control", wantStatus: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, originalBytes, 0o600); err != nil {
				t.Fatalf("restore fixture before request: %v", err)
			}
			response := doRawQueryAPIRequest(t, server.Client(), tc.method, server.URL+tc.path, tc.rawQuery, tc.body)
			if tc.wantStatus == http.StatusBadRequest {
				assertAPIErrorResponse(t, response, tc.wantStatus)
			} else {
				if response.StatusCode != tc.wantStatus {
					t.Errorf("response status = %d, want %d", response.StatusCode, tc.wantStatus)
				}
				assertJSONContentType(t, response)
			}
			response.Body.Close()
			if tc.wantStatus == http.StatusBadRequest {
				gotBytes, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read storage after request: %v", err)
				}
				if !bytes.Equal(gotBytes, originalBytes) {
					t.Errorf("storage changed after %s: before %q, after %q", tc.name, originalBytes, gotBytes)
				}
			}
		})
	}
}

// TestRejectCaseVariantRESTBodyKeys describes: Reject case variant REST body keys
//
// POST and PATCH request bodies reject case variants of defined schema keys without changing stored data.
func TestRejectCaseVariantRESTBodyKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	fixture := domain.Snapshot{
		Tasks:  []domain.Task{{ID: 1, Text: "unchanged", CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}},
		NextID: 2,
	}
	writeAPIFixture(t, path, fixture)
	originalBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial fixture: %v", err)
	}
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open task store: %v", err)
	}
	server := httptest.NewServer(api.New(task.New(store)))
	defer server.Close()

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{name: "POST uppercase TEXT with valid key", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"valid","TEXT":"variant"}`, wantStatus: http.StatusBadRequest},
		{name: "POST mixed case Text", method: http.MethodPost, path: "/api/v1/tasks", body: `{"Text":"variant"}`, wantStatus: http.StatusBadRequest},
		{name: "POST uppercase COMPLETED", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"valid","COMPLETED":true}`, wantStatus: http.StatusBadRequest},
		{name: "POST mixed case Completed", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"valid","Completed":true}`, wantStatus: http.StatusBadRequest},
		{name: "PATCH uppercase TEXT with valid key", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"valid","TEXT":"variant"}`, wantStatus: http.StatusBadRequest},
		{name: "PATCH mixed case Text", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"Text":"variant"}`, wantStatus: http.StatusBadRequest},
		{name: "PATCH uppercase COMPLETED", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"valid","COMPLETED":true}`, wantStatus: http.StatusBadRequest},
		{name: "PATCH mixed case Completed", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"valid","Completed":true}`, wantStatus: http.StatusBadRequest},
		{name: "completion uppercase COMPLETED", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{"completed":true,"COMPLETED":false}`, wantStatus: http.StatusBadRequest},
		{name: "completion mixed case Completed", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{"Completed":true}`, wantStatus: http.StatusBadRequest},
		{name: "ordinary lowercase POST keys", method: http.MethodPost, path: "/api/v1/tasks", body: `{"text":"created","completed":false}`, wantStatus: http.StatusCreated},
		{name: "ordinary lowercase PATCH keys", method: http.MethodPatch, path: "/api/v1/tasks/1", body: `{"text":"changed","completed":false}`, wantStatus: http.StatusOK},
		{name: "ordinary lowercase completion key", method: http.MethodPatch, path: "/api/v1/tasks/1/completed", body: `{"completed":true}`, wantStatus: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, originalBytes, 0o600); err != nil {
				t.Fatalf("restore fixture before request: %v", err)
			}
			response := doJSONAPIRequest(t, server.Client(), tc.method, server.URL+tc.path, tc.body)
			if tc.wantStatus == http.StatusBadRequest {
				assertAPIErrorResponse(t, response, tc.wantStatus)
			} else {
				if response.StatusCode != tc.wantStatus {
					t.Errorf("response status = %d, want %d", response.StatusCode, tc.wantStatus)
				}
				assertJSONContentType(t, response)
			}
			response.Body.Close()
			if tc.wantStatus == http.StatusBadRequest {
				gotBytes, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read storage after request: %v", err)
				}
				if !bytes.Equal(gotBytes, originalBytes) {
					t.Errorf("storage changed after %s: before %q, after %q", tc.name, originalBytes, gotBytes)
				}
			}
		})
	}
}

func doRawQueryAPIRequest(t *testing.T, client *http.Client, method, target, rawQuery, body string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create %s request to %s: %v", method, target, err)
	}
	request.URL.RawQuery = rawQuery
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s?%s: %v", method, target, rawQuery, err)
	}
	return response
}
