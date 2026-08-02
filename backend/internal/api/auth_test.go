package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noranorab/sentinel-ai/backend/internal/auth"
	"github.com/noranorab/sentinel-ai/backend/internal/store"
)

func signup(t *testing.T, mux http.Handler, email, password string) authResponse {
	t.Helper()

	body, _ := json.Marshal(authRequest{Email: email, Password: password})
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("signup status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp authResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal signup response: %v", err)
	}
	return resp
}

func TestSignupAndLogin(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	signedUp := signup(t, mux, "alice@example.com", "correcthorsebattery")
	if signedUp.Token == "" {
		t.Fatal("signup did not return a session token")
	}
	if signedUp.Email != "alice@example.com" {
		t.Errorf("email = %q, want %q", signedUp.Email, "alice@example.com")
	}

	body, _ := json.Marshal(authRequest{Email: "alice@example.com", Password: "correcthorsebattery"})
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var loggedIn authResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &loggedIn); err != nil {
		t.Fatalf("unmarshal login response: %v", err)
	}
	if loggedIn.Token == signedUp.Token {
		t.Error("login should issue a new session token, got the same one as signup")
	}
}

func TestSignup_DuplicateEmail(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	signup(t, mux, "bob@example.com", "correcthorsebattery")

	body, _ := json.Marshal(authRequest{Email: "bob@example.com", Password: "anotherpassword"})
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
	}
}

func TestSignup_PasswordTooShort(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	body, _ := json.Marshal(authRequest{Email: "carol@example.com", Password: "short"})
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())
	signup(t, mux, "dave@example.com", "correcthorsebattery")

	body, _ := json.Marshal(authRequest{Email: "dave@example.com", Password: "wrongpassword"})
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestMeHandler_RequiresAuth(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestMeHandler_WithValidSession(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())
	session := signup(t, mux, "erin@example.com", "correcthorsebattery")

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+session.Token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got authResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.Email != "erin@example.com" {
		t.Errorf("email = %q, want %q", got.Email, "erin@example.com")
	}
}

func TestLogout_InvalidatesSession(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())
	session := signup(t, mux, "frank@example.com", "correcthorsebattery")

	logoutReq := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer "+session.Token)
	logoutRec := httptest.NewRecorder()
	mux.ServeHTTP(logoutRec, logoutReq)

	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d", logoutRec.Code, http.StatusNoContent)
	}

	meReq := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+session.Token)
	meRec := httptest.NewRecorder()
	mux.ServeHTTP(meRec, meReq)

	if meRec.Code != http.StatusUnauthorized {
		t.Fatalf("status after logout = %d, want %d", meRec.Code, http.StatusUnauthorized)
	}
}

// Guest mode must keep working exactly as before — /investigate never requires
// a session, whether or not a valid one is attached to the request.
func TestInvestigate_WorksWithoutAuth(t *testing.T) {
	mux := newTestRouter(&fakeOrchestrator{}, store.NewIncidentStore())

	body, _ := json.Marshal(map[string]string{"question": "why?"})
	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("guest investigate status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestOptionalAuth_IgnoresInvalidToken(t *testing.T) {
	sessions := auth.NewSessionStore()
	mux := NewRouter(&fakeOrchestrator{}, store.NewIncidentStore(), store.NewUserStore(), sessions)

	body, _ := json.Marshal(map[string]string{"question": "why?"})
	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer not-a-real-token")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status with garbage token = %d, want %d (should be ignored, not rejected)", rec.Code, http.StatusOK)
	}
}
