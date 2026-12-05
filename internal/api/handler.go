package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mirzawho/example/internal/task"
)

type createRequest struct {
	Text      *string      `json:"text"`
	Completed optionalBool `json:"completed"`
}

type optionalBool struct {
	Value   bool
	Present bool
}

func (value *optionalBool) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return errors.New("null is not a boolean")
	}
	if err := json.Unmarshal(data, &value.Value); err != nil {
		return err
	}
	value.Present = true
	return nil
}

type paginationResponse struct {
	Page    int  `json:"page"`
	PerPage int  `json:"perpage"`
	HasNext bool `json:"has_next"`
	Count   int  `json:"count"`
}

type listResponse struct {
	Data       any                `json:"data"`
	Pagination paginationResponse `json:"pagination"`
}

// New exposes task creation and listing over HTTP using the shared Task SDK.
func New(service *task.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query, err := parseRESTQuery(r.URL.RawQuery)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid query parameters")
			return
		}
		const collectionPath = "/api/v1/tasks"
		if r.URL.Path == collectionPath {
			switch r.Method {
			case http.MethodPost:
				createTask(w, r, service)
			case http.MethodGet:
				listTasks(w, r, service, query)
			default:
				w.Header().Set("Allow", "GET, POST")
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if !strings.HasPrefix(r.URL.Path, collectionPath+"/") {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, collectionPath+"/"), "/")
		id, err := parseTaskID(parts[0])
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid task ID")
			return
		}
		if len(parts) == 1 {
			handleTaskMutation(w, r, service, id)
			return
		}
		if len(parts) == 2 && parts[1] == "completed" {
			handleCompletionMutation(w, r, service, id)
			return
		}
		writeError(w, http.StatusNotFound, "not found")
	})
}

func parseRESTQuery(raw string) (url.Values, error) {
	query, err := url.ParseQuery(raw)
	if err != nil {
		return nil, err
	}
	for _, values := range query {
		if len(values) > 1 {
			return nil, errors.New("duplicate query parameter")
		}
	}
	return query, nil
}

func handleTaskMutation(w http.ResponseWriter, r *http.Request, service *task.Service, id int64) {
	switch r.Method {
	case http.MethodPatch:
		var input createRequest
		if err := decodeJSONBody(r, &input, "text", "completed"); err != nil || input.Text == nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		var completed *bool
		if input.Completed.Present {
			completed = &input.Completed.Value
		}
		updated, err := service.Edit(id, *input.Text, completed)
		if err != nil {
			writeTaskError(w, err)
			return
		}
		writeData(w, http.StatusOK, updated)
	case http.MethodDelete:
		deleted, err := service.Delete(id)
		if err != nil {
			writeTaskError(w, err)
			return
		}
		writeData(w, http.StatusOK, deleted)
	default:
		w.Header().Set("Allow", "PATCH, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func handleCompletionMutation(w http.ResponseWriter, r *http.Request, service *task.Service, id int64) {
	if r.Method != http.MethodPatch {
		w.Header().Set("Allow", http.MethodPatch)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input struct {
		Completed optionalBool `json:"completed"`
	}
	if err := decodeJSONBody(r, &input, "completed"); err != nil || !input.Completed.Present {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	updated, err := service.SetCompleted(id, input.Completed.Value)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeData(w, http.StatusOK, updated)
}

func parseTaskID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("task ID must be a positive integer")
	}
	return id, nil
}

func writeTaskError(w http.ResponseWriter, err error) {
	if errors.Is(err, task.ErrNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if errors.Is(err, task.ErrInvalidArgument) {
		writeError(w, http.StatusBadRequest, "invalid task")
		return
	}
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func writeData(w http.ResponseWriter, status int, value any) {
	writeJSON(w, status, struct {
		Data any `json:"data"`
	}{Data: value})
}

func createTask(w http.ResponseWriter, r *http.Request, service *task.Service) {
	var input createRequest
	if err := decodeJSONBody(r, &input, "text", "completed"); err != nil || input.Text == nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	completed := false
	if input.Completed.Present {
		completed = input.Completed.Value
	}
	created, err := service.Create(*input.Text, completed)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeData(w, http.StatusCreated, created)
}

func listTasks(w http.ResponseWriter, r *http.Request, service *task.Service, query url.Values) {
	filter := task.Filter{}
	if raw, present := query["completed"]; present {
		if len(raw) != 1 {
			writeError(w, http.StatusBadRequest, "invalid completed filter")
			return
		}
		switch raw[0] {
		case "null":
			// The literal null disables the optional completion filter.
		case "true":
			completed := true
			filter.Completed = &completed
		case "false":
			completed := false
			filter.Completed = &completed
		default:
			writeError(w, http.StatusBadRequest, "invalid completed filter")
			return
		}
	}
	var err error
	if filter.CreatedFrom, err = parseTimeFilter(query, "createdFrom"); err != nil {
		writeError(w, http.StatusBadRequest, "invalid createdFrom filter")
		return
	}
	if filter.CreatedTo, err = parseTimeFilter(query, "createdTo"); err != nil {
		writeError(w, http.StatusBadRequest, "invalid createdTo filter")
		return
	}
	page, err := parsePage(query, "page", 1)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page")
		return
	}
	perPage, err := parsePage(query, "perpage", 25)
	if err != nil || perPage > 100 {
		writeError(w, http.StatusBadRequest, "invalid perpage")
		return
	}
	result, err := service.List(filter, page, perPage)
	if err != nil {
		if errors.Is(err, task.ErrInvalidArgument) {
			writeError(w, http.StatusBadRequest, "invalid list arguments")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, listResponse{
		Data: result.Tasks,
		Pagination: paginationResponse{
			Page: result.Page, PerPage: result.PerPage,
			HasNext: result.HasNext, Count: result.Count,
		},
	})
}

func parseTimeFilter(query url.Values, key string) (*time.Time, error) {
	raw, present := query[key]
	if !present || len(raw) == 0 {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw[0])
	if err != nil {
		parsed, err = time.Parse("2006-01-02", raw[0])
	}
	if err != nil {
		return nil, err
	}
	parsed = parsed.UTC()
	return &parsed, nil
}

func parsePage(query url.Values, key string, defaultValue int) (int, error) {
	raw, present := query[key]
	if !present {
		return defaultValue, nil
	}
	value, err := strconv.Atoi(raw[0])
	if err != nil || value <= 0 {
		return 0, errors.New("page must be a positive integer")
	}
	return value, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decodeJSONBody(r *http.Request, destination any, allowedKeys ...string) error {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields == nil {
		return errors.New("JSON body must be an object")
	}
	allowed := make(map[string]struct{}, len(allowedKeys))
	for _, key := range allowedKeys {
		allowed[key] = struct{}{}
	}
	for key := range fields {
		if _, ok := allowed[key]; !ok {
			return errors.New("unknown JSON field")
		}
	}
	return json.Unmarshal(data, destination)
}
