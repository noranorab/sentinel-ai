package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noranorab/sentinel-ai/backend/internal/auth"
	"github.com/noranorab/sentinel-ai/backend/internal/domain"
	"github.com/noranorab/sentinel-ai/backend/internal/store"
)

type fakeOrchestrator struct {
	report domain.Report
	err    error
}

func (f *fakeOrchestrator) Investigate(ctx context.Context, question string) (domain.Report, error) {
	return f.report, f.err
}

func newTestRouter(orch *fakeOrchestrator, incidents *store.IncidentStore) http.Handler {
	return NewRouter(orch, incidents, store.NewUserStore(), auth.NewSessionStore())
}

func TestHealthHandler(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != `{"status":"ok"}` {
		t.Errorf("body = %q", rec.Body.String())
	}
}

func TestInvestigateHandler_Success(t *testing.T) {
	report := domain.Report{
		Summary: "all good",
		Evidence: []domain.Evidence{
			{Source: "metrics", Tool: "get_latency", Data: map[string]any{"latency_ms": 100}},
		},
	}
	mux := newTestRouter(&fakeOrchestrator{report: report}, store.NewIncidentStore())

	body, _ := json.Marshal(map[string]string{"question": "why?"})
	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got domain.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.Summary != report.Summary {
		t.Errorf("summary = %q, want %q", got.Summary, report.Summary)
	}
}

func TestInvestigateHandler_MethodNotAllowed(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	req := httptest.NewRequest(http.MethodGet, "/investigate", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestInvestigateHandler_InvalidBody(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewReader([]byte("not json")))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestInvestigateHandler_EmptyQuestion(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	body, _ := json.Marshal(map[string]string{"question": ""})
	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestInvestigateHandler_OrchestratorError(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{err: errors.New("boom")}, store.NewIncidentStore())

	body, _ := json.Marshal(map[string]string{"question": "why?"})
	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestIncidentsHandler(t *testing.T) {
	incidents := store.NewIncidentStore()
	report := domain.Report{Summary: "test"}
	incidents.Add("why?", report)

	mux := newTestRouter(&fakeOrchestrator{report: report}, incidents)

	req := httptest.NewRequest(http.MethodGet, "/incidents", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []domain.Incident
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("incidents count = %d, want 1", len(got))
	}
	if got[0].Question != "why?" {
		t.Errorf("question = %q, want %q", got[0].Question, "why?")
	}
}

func TestIncidentsHandler_MethodNotAllowed(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	req := httptest.NewRequest(http.MethodPost, "/incidents", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
