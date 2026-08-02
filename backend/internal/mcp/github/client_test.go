package github

import (
	"context"
	"os"
	"testing"
)

func TestClient_RealAPI(t *testing.T) {
	if os.Getenv("GITHUB_SMOKE") == "" {
		t.Skip("set GITHUB_SMOKE=1 to run this test against the real GitHub API")
	}

	client := New("noranorab", "sentinel-ai", os.Getenv("GITHUB_TOKEN"))
	ctx := context.Background()

	tools, err := client.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}

	for _, tool := range tools {
		result, err := client.Execute(ctx, tool, nil)
		if err != nil {
			t.Fatalf("Execute(%s) failed: %v", tool.Name, err)
		}
		t.Logf("%s -> %+v", tool.Name, result.Content)
	}
}
