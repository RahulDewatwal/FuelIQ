package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
	"github.com/RahulDewatwal/fueliq/api/internal/handler"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
	"github.com/RahulDewatwal/fueliq/api/internal/repository"
	"github.com/RahulDewatwal/fueliq/api/internal/service"
)

// ─── Mock UserService ─────────────────────────────────────────────────────────

type mockUserSvc struct {
	getMeResult    *repository.User
	getMeErr       error
	updateMeResult *repository.User
	updateMeErr    error
}

func (m *mockUserSvc) GetMe(_ context.Context, _ uuid.UUID) (*repository.User, error) {
	return m.getMeResult, m.getMeErr
}
func (m *mockUserSvc) UpdateMe(_ context.Context, _ uuid.UUID, _ repository.UpdateProfileParams) (*repository.User, error) {
	return m.updateMeResult, m.updateMeErr
}

// ─── Shared JWT helpers ───────────────────────────────────────────────────────

const testJWTSecret = "test-secret-at-least-32-chars-long!"

func newAuthenticatedRequest(t *testing.T, method, path, body string) (*http.Request, *auth.JWTManager) {
	t.Helper()
	jwtMgr, err := auth.NewJWTManager(testJWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}

	token, err := jwtMgr.GenerateAccessToken(
		"00000000-0000-0000-0000-000000000099", "user@fueliq.in", "USER", "dev-1",
	)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}

	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+token)
	return r, jwtMgr
}

// ─── GetMe tests ──────────────────────────────────────────────────────────────

func TestUserHandler_GetMe_Success(t *testing.T) {
	email := "user@fueliq.in"
	name := "Test User"
	svc := &mockUserSvc{
		getMeResult: &repository.User{
			ID:        mustParseUUID("00000000-0000-0000-0000-000000000099"),
			Email:     &email,
			Name:      &name,
			Role:      "USER",
			IsActive:  true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
	h := handler.NewUserHandler(svc)

	r, jwtMgr := newAuthenticatedRequest(t, http.MethodGet, "/v1/users/me", "")
	w := httptest.NewRecorder()

	middleware.Authenticate(jwtMgr)(http.HandlerFunc(h.GetMe)).ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200 got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestUserHandler_GetMe_Unauthenticated(t *testing.T) {
	h := handler.NewUserHandler(&mockUserSvc{})

	r := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	w := httptest.NewRecorder()
	h.GetMe(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status: want 401 got %d", w.Code)
	}
}

func TestUserHandler_GetMe_NotFound(t *testing.T) {
	svc := &mockUserSvc{getMeErr: service.ErrNotFound}
	h := handler.NewUserHandler(svc)

	r, jwtMgr := newAuthenticatedRequest(t, http.MethodGet, "/v1/users/me", "")
	w := httptest.NewRecorder()

	middleware.Authenticate(jwtMgr)(http.HandlerFunc(h.GetMe)).ServeHTTP(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("status: want 404 got %d", w.Code)
	}
}

// ─── UpdateMe tests ───────────────────────────────────────────────────────────

func TestUserHandler_UpdateMe_Success(t *testing.T) {
	email := "user@fueliq.in"
	name := "Updated Name"
	phone := "+919876543210"
	svc := &mockUserSvc{
		updateMeResult: &repository.User{
			ID:        mustParseUUID("00000000-0000-0000-0000-000000000099"),
			Email:     &email,
			Name:      &name,
			Phone:     &phone,
			Role:      "USER",
			IsActive:  true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
	h := handler.NewUserHandler(svc)

	body := `{"name":"Updated Name","phone":"+919876543210"}`
	r, jwtMgr := newAuthenticatedRequest(t, http.MethodPatch, "/v1/users/me", body)
	w := httptest.NewRecorder()

	middleware.Authenticate(jwtMgr)(http.HandlerFunc(h.UpdateMe)).ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200 got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestUserHandler_UpdateMe_InvalidPhone(t *testing.T) {
	h := handler.NewUserHandler(&mockUserSvc{})

	body := `{"phone":"not-a-phone"}`
	r, jwtMgr := newAuthenticatedRequest(t, http.MethodPatch, "/v1/users/me", body)
	w := httptest.NewRecorder()

	middleware.Authenticate(jwtMgr)(http.HandlerFunc(h.UpdateMe)).ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: want 400 got %d", w.Code)
	}
}

func TestUserHandler_UpdateMe_Unauthenticated(t *testing.T) {
	h := handler.NewUserHandler(&mockUserSvc{})

	r := httptest.NewRequest(http.MethodPatch, "/v1/users/me", strings.NewReader(`{"name":"x"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.UpdateMe(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status: want 401 got %d", w.Code)
	}
}
