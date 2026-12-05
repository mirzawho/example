package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/mirzawho/example/internal/task"
)

type createRequest struct {
	Text      *string `json:"text"`
	Completed *bool   `json:"completed"`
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
		if r.URL.Path != "/api/v1/tasks" {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		switch r.Method {
		case http.MethodPost:
			createTask(w, r, service)
		case http.MethodGet:
			listTasks(w, r, service)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})
}

func createTask(w http.ResponseWriter, r *http.Request, service *task.Service) {
	var input createRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Text == nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	completed := false
	if input.Completed != nil {
		completed = *input.Completed
	}
	created, err := service.Create(*input.Text, completed)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, struct {
		Data any `json:"data"`
	}{Data: created})
}

func listTasks(w http.ResponseWriter, r *http.Request, service *task.Service) {
	query := r.URL.Query()
	filter := task.Filter{}
	if raw, present := query["completed"]; present && len(raw) != 0 && raw[0] != "" && raw[0] != "null" {
		completed, err := strconv.ParseBool(raw[0])
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid completed filter")
			return
		}
		filter.Completed = &completed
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
