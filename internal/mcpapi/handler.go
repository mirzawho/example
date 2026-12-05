package mcpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/task"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// DefaultSessionTimeout is the production idle-session duration.
	DefaultSessionTimeout = 30 * time.Minute

	catalogDescription   = "Lists the names and descriptions of MCP tools currently available on this server."
	createDescription    = "Creates a task while preserving its text and optional completion state."
	listDescription      = "Lists live tasks with optional creation-time and completion filters and pagination."
	deleteDescription    = "Soft-deletes a task and returns the retained task record."
	editDescription      = "Updates a task's text and optionally its completion state."
	completedDescription = "Sets a task's completion state and returns the updated task."
)

type createTaskInput struct {
	Text      string `json:"text" jsonschema:"Task text, preserved exactly as supplied."`
	Completed *bool  `json:"completed,omitempty" jsonschema:"Whether the task is complete; defaults to false."`
}

type createTaskOutput struct {
	Data domain.Task `json:"data"`
}

type listTasksInput struct {
	CreatedFrom *string `json:"createdFrom,omitempty" jsonschema:"Inclusive creation-time lower bound as RFC3339 or YYYY-MM-DD."`
	CreatedTo   *string `json:"createdTo,omitempty" jsonschema:"Inclusive creation-time upper bound as RFC3339 or YYYY-MM-DD."`
	Completed   *bool   `json:"completed,omitempty" jsonschema:"Filter by completion state; omitted or null disables this filter."`
	Page        int     `json:"page,omitempty" jsonschema:"Page number; defaults to 1."`
	PerPage     int     `json:"perpage,omitempty" jsonschema:"Page size; defaults to 25 and is limited to 100."`
}

type listTasksOutput struct {
	Data       []domain.Task `json:"data"`
	Pagination pagination    `json:"pagination"`
}

type pagination struct {
	Page    int  `json:"page"`
	PerPage int  `json:"perpage"`
	HasNext bool `json:"has_next"`
	Count   int  `json:"count"`
}

type editTaskInput struct {
	ID        int64  `json:"id" jsonschema:"Positive task ID."`
	Text      string `json:"text" jsonschema:"Replacement task text, preserved exactly as supplied."`
	Completed *bool  `json:"completed,omitempty" jsonschema:"Optional completion state."`
}

type setTaskCompletedInput struct {
	ID        int64 `json:"id" jsonschema:"Positive task ID."`
	Completed bool  `json:"completed" jsonschema:"Completion state to set."`
}

type deleteTaskInput struct {
	ID int64 `json:"id" jsonschema:"Positive task ID."`
}

type taskOutput struct {
	Data domain.Task `json:"data"`
}

// New creates the MCP Streamable HTTP endpoint using the official MCP SDK.
func New(service *task.Service) http.Handler {
	return NewWithSessionTimeout(service, DefaultSessionTimeout)
}

// NewWithSessionTimeout creates the MCP endpoint with an idle-session timeout.
func NewWithSessionTimeout(service *task.Service, timeout time.Duration) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "example", Version: "0.1.0"}, nil)
	registerCatalog(server)

	mcp.AddTool(server, &mcp.Tool{Name: "create_task", Description: createDescription}, func(_ context.Context, _ *mcp.CallToolRequest, input createTaskInput) (*mcp.CallToolResult, createTaskOutput, error) {
		completed := false
		if input.Completed != nil {
			completed = *input.Completed
		}
		created, err := service.Create(input.Text, completed)
		if err != nil {
			return nil, createTaskOutput{}, toolError("unable to create task")
		}
		return nil, createTaskOutput{Data: created}, nil
	})

	mcp.AddTool(server, &mcp.Tool{Name: "list_tasks", Description: listDescription}, func(_ context.Context, _ *mcp.CallToolRequest, input listTasksInput) (*mcp.CallToolResult, listTasksOutput, error) {
		filter := task.Filter{Completed: input.Completed}
		if input.CreatedFrom != nil {
			parsed, err := parseTimeBound(*input.CreatedFrom)
			if err != nil {
				return nil, listTasksOutput{}, toolError("invalid task filters or pagination")
			}
			filter.CreatedFrom = &parsed
		}
		if input.CreatedTo != nil {
			parsed, err := parseTimeBound(*input.CreatedTo)
			if err != nil {
				return nil, listTasksOutput{}, toolError("invalid task filters or pagination")
			}
			filter.CreatedTo = &parsed
		}
		page, err := service.List(filter, input.Page, input.PerPage)
		if err != nil {
			return nil, listTasksOutput{}, toolError("unable to list tasks")
		}
		return nil, listTasksOutput{
			Data: page.Tasks,
			Pagination: pagination{
				Page:    page.Page,
				PerPage: page.PerPage,
				HasNext: page.HasNext,
				Count:   page.Count,
			},
		}, nil
	})

	mcp.AddTool(server, &mcp.Tool{Name: "edit_task", Description: editDescription}, func(_ context.Context, _ *mcp.CallToolRequest, input editTaskInput) (*mcp.CallToolResult, taskOutput, error) {
		updated, err := service.Edit(input.ID, input.Text, input.Completed)
		if err != nil {
			return nil, taskOutput{}, mutationError(err)
		}
		return nil, taskOutput{Data: updated}, nil
	})

	mcp.AddTool(server, &mcp.Tool{Name: "set_task_completed", Description: completedDescription}, func(_ context.Context, _ *mcp.CallToolRequest, input setTaskCompletedInput) (*mcp.CallToolResult, taskOutput, error) {
		updated, err := service.SetCompleted(input.ID, input.Completed)
		if err != nil {
			return nil, taskOutput{}, mutationError(err)
		}
		return nil, taskOutput{Data: updated}, nil
	})

	mcp.AddTool(server, &mcp.Tool{Name: "delete_task", Description: deleteDescription}, func(_ context.Context, _ *mcp.CallToolRequest, input deleteTaskInput) (*mcp.CallToolResult, taskOutput, error) {
		deleted, err := service.Delete(input.ID)
		if err != nil {
			return nil, taskOutput{}, mutationError(err)
		}
		return nil, taskOutput{Data: deleted}, nil
	})

	streamableHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{SessionTimeout: timeout})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !validOrigin(r) {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		streamableHandler.ServeHTTP(w, r)
	})
}

func registerCatalog(server *mcp.Server) {
	tools := []struct {
		name        string
		description string
	}{
		{name: "catalog", description: catalogDescription},
		{name: "create_task", description: createDescription},
		{name: "list_tasks", description: listDescription},
		{name: "delete_task", description: deleteDescription},
		{name: "edit_task", description: editDescription},
		{name: "set_task_completed", description: completedDescription},
	}
	text := "Available MCP tools:"
	for _, tool := range tools {
		text += "\n- " + tool.name + ": " + tool.description
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "catalog",
		Description: catalogDescription,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ map[string]any) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})
}

func parseTimeBound(value string) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC(), nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func toolError(message string) error { return errors.New(message) }

func mutationError(err error) error {
	if errors.Is(err, task.ErrNotFound) {
		return toolError("task not found")
	}
	return toolError("unable to update task")
}

func validOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return true
	}
	if len(origins) != 1 {
		return false
	}
	value := origins[0]
	if strings.ContainsAny(value, ",?#") {
		return false
	}
	origin, err := url.Parse(value)
	if err != nil || origin.Opaque != "" || origin.User != nil || origin.Host == "" || origin.Hostname() == "" || origin.Path != "" || origin.RawPath != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return false
	}
	if !strings.EqualFold(origin.Scheme, "http") && !strings.EqualFold(origin.Scheme, "https") {
		return false
	}
	requestScheme := "http"
	if r.TLS != nil {
		requestScheme = "https"
	}
	return strings.EqualFold(origin.Scheme, requestScheme) && strings.EqualFold(origin.Host, r.Host)
}
