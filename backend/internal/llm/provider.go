package llm

import (
	"context"

	"github.com/noranorab/sentinel-ai/backend/internal/domain"
)

type Provider interface {
	GenerateReport(ctx context.Context, question string, evidence []domain.Evidence) (string, error)
}
