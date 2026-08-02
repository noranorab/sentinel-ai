package store

import (
	"sync"
	"testing"

	"github.com/noranorab/sentinel-ai/backend/internal/domain"
)

func TestIncidentStore_AddAndList(t *testing.T) {
	s := NewIncidentStore()

	first := s.Add("why is latency up?", domain.Report{Summary: "first"})
	second := s.Add("why did it spike again?", domain.Report{Summary: "second"})

	if first.ID == second.ID {
		t.Fatalf("expected distinct IDs, got %q twice", first.ID)
	}

	got := s.List()
	if len(got) != 2 {
		t.Fatalf("len(List()) = %d, want 2", len(got))
	}
	if got[0].Question != "why is latency up?" || got[1].Question != "why did it spike again?" {
		t.Errorf("unexpected order/content: %+v", got)
	}
}

func TestIncidentStore_ListReturnsCopy(t *testing.T) {
	s := NewIncidentStore()
	s.Add("q1", domain.Report{Summary: "s1"})

	got := s.List()
	got[0].Question = "mutated"

	fresh := s.List()
	if fresh[0].Question != "q1" {
		t.Errorf("List() leaked internal state: got %q, want %q", fresh[0].Question, "q1")
	}
}

func TestIncidentStore_ConcurrentAdd(t *testing.T) {
	s := NewIncidentStore()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Add("concurrent question", domain.Report{})
		}()
	}
	wg.Wait()

	got := s.List()
	if len(got) != 50 {
		t.Fatalf("len(List()) = %d, want 50", len(got))
	}

	seen := make(map[string]bool)
	for _, incident := range got {
		if seen[incident.ID] {
			t.Fatalf("duplicate ID %q", incident.ID)
		}
		seen[incident.ID] = true
	}
}
