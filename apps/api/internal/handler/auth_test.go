package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
	"github.com/RahulDewatwal/fueliq/api/internal/handler"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
	"github.com/RahulDewatwal/fueliq/api/internal/repository"
	"github.com/RahulDewatwal/fueliq/api/internal/service"
)

// ─── Mock AuthService ─────────────────────────────────────────────────────────

type mockAuthSvc struct {
	googleLoginResult *service.LoginResult
	googleLoginErr    error
	refreshResult     *service.TokenPair
	refreshErr        error
	logoutErr         error
}

func (m *mockAuthSvc) GoogleLogin(_ context.Context, _ string, _ service.DeviceInfo) (*service.LoginResult, error) {
	return m.googleLoginResult, m.googleLoginErr
}
func (m *mockAuthSvc) RefreshTokens(_ context.Context, _ string) (*service.TokenPair, error) {
	return m.refreshResult, m.refreshErr
}
func (m *mockAuthSvc) Logout(_ context.Context, _ string) error {
	return m.logoutErr
}

// ─── Test fixtures ────────────────────────────────────────────────────────────

func stubUser() *repository.User {
	email := "user@fueliq.in"
	name := "Test User"
	return &repository.User{
		ID:          mustParseUUID("00000000-0000-0000-0000-000000000099"),
		FirebaseUID: "fb-uid-123",
		Email:       &email,
		Name:        &name,
		Role:        "USER",
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func stubTokenPair() *service.TokenPair {
	return &service.TokenPair{
		AccessToken:  "access.token.stub",
		RefreshToken: "refresh-token-stub",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(30 * 24 * time.Hour),
	}
}

func newAuthRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/v1/auth/google", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

// ─── GoogleLogin tests ────────────────────────────────────────────────────────

func TestAuthHandler_GoogleLogin_Success(t *testing.T) {
	pair := stubTokenPair()
	svc := &mockAuthSvc{
		googleLoginResult: &service.LoginResult{TokenPair: *pair, User: stubUser()},
	}
	h := handler.NewAuthHandler(svc)

	body := `{"id_token":"mock:fb-uid-123:user@fueliq.in:Test User","platform":"web"}`
	w := httptest.NewRecorder()
	h.GoogleLogin(w, newAuthRequest(t, body))

	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200 got %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["access_token"] != pair.AccessToken {
		t.Errorf("access_token: want %q got %q", pair.AccessToken, resp["access_token"])
	}
	if _, ok := resp["user"]; !ok {
		t.Error("response must contain 'user' field")
	}
}

func TestAuthHandler_GoogleLogin_MissingIDToken(t *testing.T) {
	h := handler.NewAuthHandler(&mockAuthSvc{})

	w := httptest.NewRecorder()
	h.GoogleLogin(w, newAuthRequest(t, `{"platform":"web"}`))

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: want 400 got %d", w.Code)
	}
}

func TestAuthHandler_GoogleLogin_InvalidFirebaseToken(t *testing.T) {
	svc := &mockAuthSvc{googleLoginErr: service.ErrUnauthenticated}
	h := handler.NewAuthHandler(svc)

	body := `{"id_token":"bad-token"}`
	w := httptest.NewRecorder()
	h.GoogleLogin(w, newAuthRequest(t, body))

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status: want 401 got %d", w.Code)
	}
}

func TestAuthHandler_GoogleLogin_EmptyBody(t *testing.T) {
	h := handler.NewAuthHandler(&mockAuthSvc{})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v1/auth/google", bytes.NewReader(nil))
	r.Header.Set("Content-Type", "application/json")
	h.GoogleLogin(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: want 400 got %d", w.Code)
	}
}

// ─── Refresh tests ────────────────────────────────────────────────────────────

func TestAuthHandler_Refresh_Success(t *testing.T) {
	pair := stubTokenPair()
	svc := &mockAuthSvc{refreshResult: pair}
	h := handler.NewAuthHandler(svc)

	body := `{"refresh_token":"some-valid-refresh-token"}`
	r := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Refresh(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200 got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestAuthHandler_Refresh_RevokedToken(t *testing.T) {
	svc := &mockAuthSvc{refreshErr: service.ErrUnauthenticated}
	h := handler.NewAuthHandler(svc)

	body := `{"refresh_token":"revoked-token"}`
	r := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Refresh(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status: want 401 got %d", w.Code)
	}
}

// ─── Logout tests ─────────────────────────────────────────────────────────────

func TestAuthHandler_Logout_Success(t *testing.T) {
	h := handler.NewAuthHandler(&mockAuthSvc{})

	jwtMgr, _ := auth.NewJWTManager(testJWTSecret, 15*time.Minute)
	token, _ := jwtMgr.GenerateAccessToken("user-id-1", "u@test.com", "USER", "")

	body := `{"refresh_token":"some-refresh-token"}`
	r := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	// Route through the real Authenticate middleware so claims are in context.
	middleware.Authenticate(jwtMgr)(http.HandlerFunc(h.Logout)).ServeHTTP(w, r)

	if w.Code != http.StatusNoContent {
		t.Errorf("status: want 204 got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestAuthHandler_Logout_NoAuth(t *testing.T) {
	h := handler.NewAuthHandler(&mockAuthSvc{})

	body := `{"refresh_token":"some-refresh-token"}`
	r := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Logout(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status: want 401 got %d", w.Code)
	}
}
