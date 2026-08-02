package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/noranorab/sentinel-ai/backend/internal/mcp"
)

type Client struct {
	owner      string
	repo       string
	token      string
	httpClient *http.Client
}

func New(owner, repo, token string) *Client {
	return &Client{
		owner:      owner,
		repo:       repo,
		token:      token,
		httpClient: &http.Client{},
	}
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
		return c.getRecentDeployments(ctx)
	case "get_commits":
		return c.getCommits(ctx)
	case "get_pull_requests":
		return c.getPullRequests(ctx)
	default:
		return mcp.ToolResult{}, fmt.Errorf("unknown tool: %s", tool.Name)
	}
}

func (c *Client) getCommits(ctx context.Context) (mcp.ToolResult, error) {
	body, err := c.get(ctx, fmt.Sprintf("/repos/%s/%s/commits?per_page=5", c.owner, c.repo))
	if err != nil {
		return mcp.ToolResult{}, err
	}

	var raw []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
			Author  struct {
				Name string `json:"name"`
			} `json:"author"`
		} `json:"commit"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return mcp.ToolResult{}, fmt.Errorf("unmarshal commits: %w", err)
	}

	commits := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		commits = append(commits, map[string]any{
			"sha":     item.SHA,
			"author":  item.Commit.Author.Name,
			"message": item.Commit.Message,
		})
	}

	return mcp.ToolResult{Content: map[string]any{"commits": commits}}, nil
}

func (c *Client) getPullRequests(ctx context.Context) (mcp.ToolResult, error) {
	body, err := c.get(ctx, fmt.Sprintf("/repos/%s/%s/pulls?state=all&per_page=5&sort=updated&direction=desc", c.owner, c.repo))
	if err != nil {
		return mcp.ToolResult{}, err
	}

	var raw []struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return mcp.ToolResult{}, fmt.Errorf("unmarshal pull requests: %w", err)
	}

	pulls := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		pulls = append(pulls, map[string]any{
			"number": item.Number,
			"title":  item.Title,
			"author": item.User.Login,
		})
	}

	return mcp.ToolResult{Content: map[string]any{"pull_requests": pulls}}, nil
}

func (c *Client) getRecentDeployments(ctx context.Context) (mcp.ToolResult, error) {
	body, err := c.get(ctx, fmt.Sprintf("/repos/%s/%s/deployments?per_page=5", c.owner, c.repo))
	if err != nil {
		return mcp.ToolResult{}, err
	}

	var raw []struct {
		ID        int64  `json:"id"`
		SHA       string `json:"sha"`
		CreatedAt string `json:"created_at"`
		Creator   struct {
			Login string `json:"login"`
		} `json:"creator"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return mcp.ToolResult{}, fmt.Errorf("unmarshal deployments: %w", err)
	}

	deployments := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		deployments = append(deployments, map[string]any{
			"id":        item.ID,
			"commit":    item.SHA,
			"author":    item.Creator.Login,
			"timestamp": item.CreatedAt,
		})
	}

	return mcp.ToolResult{Content: map[string]any{"deployments": deployments}}, nil
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com"+path, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call github: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github returned %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
