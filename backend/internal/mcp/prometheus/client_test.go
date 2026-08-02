package prometheus

import (
	"context"
	"os"
	"testing"
)

func TestClient_RealAPI(t *testing.T) {
	if os.Getenv("PROMETHEUS_SMOKE") == "" {
		t.Skip("set PROMETHEUS_SMOKE=1 to run this test against the real Prometheus demo instance")
	}

	client := New("https://demo.promlabs.com")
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
