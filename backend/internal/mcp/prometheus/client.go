package prometheus

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"

	"github.com/noranorab/sentinel-ai/backend/internal/mcp"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

var _ mcp.Client = (*Client)(nil)

var queries = map[string]string{
	"get_latency":       `1000 * sum(rate(demo_api_request_duration_seconds_sum{job="demo"}[5m])) / sum(rate(demo_api_request_duration_seconds_count{job="demo"}[5m]))`,
	"get_cpu_usage":     `100 * sum(rate(demo_cpu_usage_seconds_total{job="demo", mode!="idle"}[5m])) / sum(rate(demo_cpu_usage_seconds_total{job="demo"}[5m]))`,
	"get_memory_usage":  `100 * sum(demo_memory_usage_bytes{job="demo", type="used"}) / sum(demo_memory_usage_bytes{job="demo"})`,
	"get_request_count": `sum(increase(demo_api_request_duration_seconds_count{job="demo"}[5m]))`,
}

var resultKeys = map[string]string{
	"get_latency":       "latency_ms",
	"get_cpu_usage":     "cpu_percent",
	"get_memory_usage":  "memory_percent",
	"get_request_count": "request_count",
}

func (c *Client) Discover(ctx context.Context) ([]mcp.Tool, error) {
	return []mcp.Tool{
		{Name: "get_latency", Description: "Returns recent latency metrics"},
		{Name: "get_cpu_usage", Description: "Returns recent CPU usage metrics"},
		{Name: "get_memory_usage", Description: "Returns recent memory usage metrics"},
		{Name: "get_request_count", Description: "Returns recent request count metrics"},
	}, nil
}

func (c *Client) Execute(ctx context.Context, tool mcp.Tool, input map[string]any) (mcp.ToolResult, error) {
	query, ok := queries[tool.Name]
	if !ok {
		return mcp.ToolResult{}, fmt.Errorf("unknown tool: %s", tool.Name)
	}

	value, err := c.instantQuery(ctx, query)
	if err != nil {
		return mcp.ToolResult{}, err
	}

	key := resultKeys[tool.Name]
	rounded := math.Round(value*100) / 100
	return mcp.ToolResult{Content: map[string]any{key: rounded}}, nil
}

type queryResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Value [2]any `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func (c *Client) instantQuery(ctx context.Context, query string) (float64, error) {
	endpoint := c.baseURL + "/api/v1/query?" + url.Values{"query": {query}}.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("call prometheus: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("prometheus returned %d: %s", resp.StatusCode, string(body))
	}

	var parsed queryResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, fmt.Errorf("unmarshal response: %w", err)
	}

	if parsed.Status != "success" {
		return 0, fmt.Errorf("prometheus query failed: %s", parsed.Error)
	}
	if len(parsed.Data.Result) == 0 {
		return 0, fmt.Errorf("prometheus query returned no data")
	}

	strValue, ok := parsed.Data.Result[0].Value[1].(string)
	if !ok {
		return 0, fmt.Errorf("unexpected value type in prometheus response")
	}

	value, err := strconv.ParseFloat(strValue, 64)
	if err != nil {
		return 0, fmt.Errorf("parse value %q: %w", strValue, err)
	}

	return value, nil
}
