package metricsmock

import (
	"context"
	"fmt"

	"github.com/noranorab/sentinel-ai/backend/internal/mcp"
)

type Client struct{}

func New() *Client {
	return &Client{}
}

var _ mcp.Client = (*Client)(nil)

func (c *Client) Discover(ctx context.Context) ([]mcp.Tool, error) {
	return []mcp.Tool{
		{Name: "get_latency", Description: "Returns recent latency metrics"},
		{Name: "get_cpu_usage", Description: "Returns recent CPU usage metrics"},
		{Name: "get_memory_usage", Description: "Returns recent memory usage metrics"},
		{Name: "get_request_count", Description: "Returns recent request count metrics"},
	}, nil
}

func (c *Client) Execute(ctx context.Context, tool mcp.Tool, input map[string]any) (mcp.ToolResult, error) {
	switch tool.Name {
	case "get_latency":
		return mcp.ToolResult{Content: map[string]any{"latency_ms": 850}}, nil
	case "get_cpu_usage":
		return mcp.ToolResult{Content: map[string]any{"cpu_percent": 72}}, nil
	case "get_memory_usage":
		return mcp.ToolResult{Content: map[string]any{"memory_percent": 68}}, nil
	case "get_request_count":
		return mcp.ToolResult{Content: map[string]any{"request_count": 1200}}, nil
	default:
		return mcp.ToolResult{}, fmt.Errorf("unknown tool: %s", tool.Name)
	}
}
