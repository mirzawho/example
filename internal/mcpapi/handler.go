package mcpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/task"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	catalogDescription = "Lists the names and descriptions of MCP tools currently available on this server."
	createDescription  = "Creates a task while preserving its text and optional completion state."
	listDescription    = "Lists live tasks with optional creation-time and completion filters and pagination."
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

// New creates the MCP Streamable HTTP endpoint using the official MCP SDK.
func New(service *task.Service) http.Handler {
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

	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)
}

func registerCatalog(server *mcp.Server) {
	tools := []struct {
		name        string
		description string
	}{
		{name: "catalog", description: catalogDescription},
		{name: "create_task", description: createDescription},
		{name: "list_tasks", description: listDescription},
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
