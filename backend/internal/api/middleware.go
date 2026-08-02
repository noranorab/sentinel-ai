package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/noranorab/sentinel-ai/backend/internal/auth"
	"github.com/noranorab/sentinel-ai/backend/internal/domain"
	"github.com/noranorab/sentinel-ai/backend/internal/store"
)

type contextKey string

const userContextKey contextKey = "user"

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

// withOptionalAuth attaches the authenticated user to the request context when a
// valid session token is present, but never blocks the request — routes stay
// usable by anonymous/guest callers with no session at all.
func withOptionalAuth(users *store.UserStore, sessions *auth.SessionStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token := bearerToken(r); token != "" {
			if session, ok := sessions.Get(token); ok {
				if user, err := users.GetByID(session.UserID); err == nil {
					r = r.WithContext(context.WithValue(r.Context(), userContextKey, user))
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func userFromContext(ctx context.Context) (domain.User, bool) {
	user, ok := ctx.Value(userContextKey).(domain.User)
	return user, ok
}
