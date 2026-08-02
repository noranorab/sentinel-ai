package main

import (
	"log"
	"net/http"
	"os"

	"github.com/noranorab/sentinel-ai/backend/internal/api"
	"github.com/noranorab/sentinel-ai/backend/internal/llm"
	"github.com/noranorab/sentinel-ai/backend/internal/mcp/githubmock"
	"github.com/noranorab/sentinel-ai/backend/internal/mcp/metricsmock"
	"github.com/noranorab/sentinel-ai/backend/internal/orchestrator"
	"github.com/noranorab/sentinel-ai/backend/internal/store"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	metricsClient := metricsmock.New()
	githubClient := githubmock.New()
	llmProvider := llm.NewOpenAIProvider(apiKey)

	orch := orchestrator.New(metricsClient, githubClient, llmProvider)
	incidents := store.NewIncidentStore()
	mux := api.NewRouter(orch, incidents)

	addr := ":8081"
	log.Printf("sentinel-ai backend listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
