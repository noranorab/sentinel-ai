package store

import (
	"strconv"
	"sync"
	"time"

	"github.com/noranorab/sentinel-ai/backend/internal/domain"
)

type IncidentStore struct {
	mu        sync.Mutex
	incidents []domain.Incident
	nextID    int
}

func NewIncidentStore() *IncidentStore {
	return &IncidentStore{}
}

func (s *IncidentStore) Add(question string, report domain.Report) domain.Incident {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	incident := domain.Incident{
		ID:        strconv.Itoa(s.nextID),
		Question:  question,
		Report:    report,
		CreatedAt: time.Now().UTC(),
	}

	s.incidents = append(s.incidents, incident)
	return incident
}

func (s *IncidentStore) List() []domain.Incident {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]domain.Incident, len(s.incidents))
	copy(out, s.incidents)
	return out
}
