package orchestrator

import (
	"context"

	"github.com/noranorab/sentinel-ai/backend/internal/domain"
)

type Orchestrator interface {
	Investigate(ctx context.Context, question string) (domain.Report, error)
}