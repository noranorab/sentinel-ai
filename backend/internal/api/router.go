package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/noranorab/sentinel-ai/backend/internal/auth"
	"github.com/noranorab/sentinel-ai/backend/internal/orchestrator"
	"github.com/noranorab/sentinel-ai/backend/internal/store"
)

func NewRouter(orch orchestrator.Orchestrator, incidents *store.IncidentStore, users *store.UserStore, sessions *auth.SessionStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/investigate", investigateHandler(orch, incidents))
	mux.HandleFunc("/incidents", incidentsHandler(incidents))
	mux.HandleFunc("/auth/signup", signupHandler(users, sessions))
	mux.HandleFunc("/auth/login", loginHandler(users, sessions))
	mux.HandleFunc("/auth/logout", logoutHandler(sessions))
	mux.HandleFunc("/auth/me", meHandler())
	return withLogging(withOptionalAuth(users, sessions, mux))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

type investigateRequest struct {
	Question string `json:"question"`
}

func investigateHandler(orch orchestrator.Orchestrator, incidents *store.IncidentStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req investigateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if req.Question == "" {
			http.Error(w, "question is required", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		report, err := orch.Investigate(ctx, req.Question)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		incidents.Add(req.Question, report)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(report)
	}
}

func incidentsHandler(incidents *store.IncidentStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(incidents.List())
	}
}
