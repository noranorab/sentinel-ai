package githubmock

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
		{Name: "get_recent_deployments", Description: "Returns recent deployments"},
		{Name: "get_commits", Description: "Returns recent commits"},
		{Name: "get_pull_requests", Description: "Returns recent pull requests"},
	}, nil
}

func (c *Client) Execute(ctx context.Context, tool mcp.Tool, input map[string]any) (mcp.ToolResult, error) {
	switch tool.Name {
	case "get_recent_deployments":
		return mcp.ToolResult{Content: map[string]any{
			"deployments": []map[string]any{
				{"id": "84", "timestamp": "2026-07-19T08:00:00Z", "commit": "6d4af2", "author": "Alice"},
			},
		}}, nil
	case "get_commits":
		return mcp.ToolResult{Content: map[string]any{
			"commits": []map[string]any{
				{"sha": "6d4af2", "author": "Alice", "message": "Optimize checkout query"},
			},
		}}, nil
	case "get_pull_requests":
		return mcp.ToolResult{Content: map[string]any{
			"pull_requests": []map[string]any{
				{"number": 42, "author": "Alice", "title": "Optimize checkout query"},
			},
		}}, nil
	default:
		return mcp.ToolResult{}, fmt.Errorf("unknown tool: %s", tool.Name)
	}
}
