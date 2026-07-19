package orchestrator

import (
	"context"
	"fmt"

	"github.com/noranorab/sentinel-ai/backend/internal/domain"
	"github.com/noranorab/sentinel-ai/backend/internal/llm"
	"github.com/noranorab/sentinel-ai/backend/internal/mcp"
)

type Investigator struct {
	Metrics mcp.Client
	GitHub  mcp.Client
	LLM     llm.Provider
}

func New(metrics, github mcp.Client, llmProvider llm.Provider) *Investigator {
	return &Investigator{Metrics: metrics, GitHub: github, LLM: llmProvider}
}

var _ Orchestrator = (*Investigator)(nil)

func (i *Investigator) Investigate(ctx context.Context, question string) (domain.Report, error) {
	evidence, err := i.collectEvidence(ctx)
	if err != nil {
		return domain.Report{}, err
	}

	summary, err := i.LLM.GenerateReport(ctx, question, evidence)
	if err != nil {
		return domain.Report{}, fmt.Errorf("generate report: %w", err)
	}

	return domain.Report{Summary: summary, Evidence: evidence}, nil
}

func (i *Investigator) collectEvidence(ctx context.Context) ([]domain.Evidence, error) {
	var evidence []domain.Evidence

	metricsEvidence, err := collectFromClient(ctx, i.Metrics, "metrics")
	if err != nil {
		return nil, err
	}
	evidence = append(evidence, metricsEvidence...)

	githubEvidence, err := collectFromClient(ctx, i.GitHub, "github")
	if err != nil {
		return nil, err
	}
	evidence = append(evidence, githubEvidence...)

	return evidence, nil
}

func collectFromClient(ctx context.Context, client mcp.Client, source string) ([]domain.Evidence, error) {
	tools, err := client.Discover(ctx)
	if err != nil {
		return nil, fmt.Errorf("discover %s tools: %w", source, err)
	}

	var evidence []domain.Evidence
	for _, tool := range tools {
		result, err := client.Execute(ctx, tool, nil)
		if err != nil {
			return nil, fmt.Errorf("execute %s tool %s: %w", source, tool.Name, err)
		}
		evidence = append(evidence, domain.Evidence{
			Source:      source,
			Description: fmt.Sprintf("%s: %+v", tool.Name, result.Content),
		})
	}

	return evidence, nil
}
