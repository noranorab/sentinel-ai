package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/noranorab/sentinel-ai/backend/internal/api"
	"github.com/noranorab/sentinel-ai/backend/internal/auth"
	"github.com/noranorab/sentinel-ai/backend/internal/llm"
	"github.com/noranorab/sentinel-ai/backend/internal/mcp/github"
	"github.com/noranorab/sentinel-ai/backend/internal/mcp/prometheus"
	"github.com/noranorab/sentinel-ai/backend/internal/orchestrator"
	"github.com/noranorab/sentinel-ai/backend/internal/store"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		log.Println("GITHUB_TOKEN not set — using unauthenticated GitHub API access (60 requests/hour, public repos only)")
	}

	repository := os.Getenv("GITHUB_REPOSITORY")
	if repository == "" {
		repository = "noranorab/sentinel-ai"
	}
	owner, repo, ok := strings.Cut(repository, "/")
	if !ok {
		log.Fatalf("GITHUB_REPOSITORY must be in owner/repo format, got %q", repository)
	}

	prometheusURL := os.Getenv("PROMETHEUS_URL")
	if prometheusURL == "" {
		prometheusURL = "https://demo.promlabs.com"
	}

	metricsClient := prometheus.New(prometheusURL)
	githubClient := github.New(owner, repo, githubToken)
	llmProvider := llm.NewOpenAIProvider(apiKey)

	orch := orchestrator.New(metricsClient, githubClient, llmProvider)
	incidents := store.NewIncidentStore()
	users := store.NewUserStore()
	sessions := auth.NewSessionStore()
	mux := api.NewRouter(orch, incidents, users, sessions)

	addr := ":8081"
	log.Printf("sentinel-ai backend listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
