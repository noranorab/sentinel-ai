package metricsmock

import (
	"context"
	"testing"
)

func TestClient(t *testing.T) {
	ctx := context.Background()
	client := New()

	tools, err := client.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}
	t.Logf("discovered %d tools", len(tools))

	for _, tool := range tools {
		result, err := client.Execute(ctx, tool, nil)
		if err != nil {
			t.Fatalf("Execute(%s) failed: %v", tool.Name, err)
		}
		t.Logf("%s -> %+v", tool.Name, result.Content)
	}
}
