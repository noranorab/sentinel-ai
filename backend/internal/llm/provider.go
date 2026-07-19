package llm

import (
	"context"
)

type Provider interface {
	GenerateReport(ctx context.Context, input string) (string, error)
}
