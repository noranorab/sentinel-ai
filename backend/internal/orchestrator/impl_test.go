package orchestrator

import (
	"context"
	"errors"
	"testing"

	"github.com/noranorab/sentinel-ai/backend/internal/domain"
	"github.com/noranorab/sentinel-ai/backend/internal/mcp"
)

type fakeMCPClient struct {
	tools       []mcp.Tool
	result      mcp.ToolResult
	discoverErr error
	executeErr  error
}

func (f *fakeMCPClient) Discover(ctx context.Context) ([]mcp.Tool, error) {
	return f.tools, f.discoverErr
}

func (f *fakeMCPClient) Execute(ctx context.Context, tool mcp.Tool, input map[string]any) (mcp.ToolResult, error) {
	return f.result, f.executeErr
}

type fakeLLMProvider struct {
	summary string
	err     error
}

func (f *fakeLLMProvider) GenerateReport(ctx context.Context, question string, evidence []domain.Evidence) (string, error) {
	return f.summary, f.err
}

func TestInvestigate_Success(t *testing.T) {
	metrics := &fakeMCPClient{
		tools:  []mcp.Tool{{Name: "get_latency"}},
		result: mcp.ToolResult{Content: map[string]any{"latency_ms": 850}},
	}
	github := &fakeMCPClient{
		tools:  []mcp.Tool{{Name: "get_commits"}},
		result: mcp.ToolResult{Content: map[string]any{"sha": "abc123"}},
	}
	llm := &fakeLLMProvider{summary: "checkout is slow because of X"}

	inv := New(metrics, github, llm)

	report, err := inv.Investigate(context.Background(), "why is checkout slow?")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.Summary != "checkout is slow because of X" {
		t.Errorf("summary = %q, want %q", report.Summary, "checkout is slow because of X")
	}

	if len(report.Evidence) != 2 {
		t.Fatalf("evidence count = %d, want 2", len(report.Evidence))
	}
	if report.Evidence[0].Source != "metrics" || report.Evidence[0].Tool != "get_latency" {
		t.Errorf("unexpected metrics evidence: %+v", report.Evidence[0])
	}
	if report.Evidence[1].Source != "github" || report.Evidence[1].Tool != "get_commits" {
		t.Errorf("unexpected github evidence: %+v", report.Evidence[1])
	}
}

func TestInvestigate_DiscoverError(t *testing.T) {
	metrics := &fakeMCPClient{discoverErr: errors.New("boom")}
	github := &fakeMCPClient{}
	llm := &fakeLLMProvider{}

	inv := New(metrics, github, llm)

	if _, err := inv.Investigate(context.Background(), "why?"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestInvestigate_ExecuteError(t *testing.T) {
	metrics := &fakeMCPClient{
		tools:      []mcp.Tool{{Name: "get_latency"}},
		executeErr: errors.New("boom"),
	}
	github := &fakeMCPClient{}
	llm := &fakeLLMProvider{}

	inv := New(metrics, github, llm)

	if _, err := inv.Investigate(context.Background(), "why?"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestInvestigate_LLMError(t *testing.T) {
	metrics := &fakeMCPClient{}
	github := &fakeMCPClient{}
	llm := &fakeLLMProvider{err: errors.New("llm down")}

	inv := New(metrics, github, llm)

	if _, err := inv.Investigate(context.Background(), "why?"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
