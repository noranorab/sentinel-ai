package mcp

import "context"

type Tool struct {
	Name        string
	Description string
}

type ToolResult struct {
	Content map[string]any
}

type Client interface {
	Discover(ctx context.Context) ([]Tool, error)
	Execute(ctx context.Context, tool Tool, input map[string]any) (ToolResult, error)
}
