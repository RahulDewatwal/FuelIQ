package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/RahulDewatwal/fueliq/api/internal/repository"
	"github.com/RahulDewatwal/fueliq/api/internal/service"
	apierrors "github.com/RahulDewatwal/fueliq/api/internal/errors"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
	"github.com/RahulDewatwal/fueliq/api/internal/validator"
)

// ─── Service interface ────────────────────────────────────────────────────────

// AuthServicer is the subset of service.AuthService used by AuthHandler.
// Defining an interface (rather than a concrete type) enables mock injection
// in unit tests without a real database or Firebase project.
type AuthServicer interface {
	GoogleLogin(ctx context.Context, idToken string, device service.DeviceInfo) (*service.LoginResult, error)
	RefreshTokens(ctx context.Context, plainRefreshToken string) (*service.TokenPair, error)
	Logout(ctx context.Context, plainRefreshToken string) error
}

// AuthHandler handles all authentication endpoints.
type AuthHandler struct {
	svc AuthServicer
}

// NewAuthHandler creates an AuthHandler.
func NewAuthHandler(svc AuthServicer) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// ─── Request / Response types ─────────────────────────────────────────────────

type googleLoginRequest struct {
	IDToken  string `json:"id_token"  validate:"required"`
	Platform string `json:"platform"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// authResponse is the response body for successful login and token refresh.
type authResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	ExpiresAt    time.Time    `json:"expires_at"`
	User         *userProfile `json:"user,omitempty"`
}

// userProfile is the user object embedded in auth responses.
type userProfile struct {
	ID           string    `json:"id"`
	Email        *string   `json:"email"`
	Name         *string   `json:"name"`
	Phone        *string   `json:"phone"`
	ProfilePhoto *string   `json:"profile_photo"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func toUserProfile(u *repository.User) *userProfile {
	return &userProfile{
		ID:           u.ID.String(),
		Email:        u.Email,
		Name:         u.Name,
		Phone:        u.Phone,
		ProfilePhoto: u.ProfilePhoto,
		Role:         u.Role,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

// ─── Handlers ─────────────────────────────────────────────────────────────────

// GoogleLogin handles POST /v1/auth/google.
// The client authenticates with Firebase Google Sign-In, obtains a Firebase ID
// token, and sends it here. We verify it and issue our own JWT pair.
//
// Request body: { "id_token": "<firebase_id_token>", "platform": "web" }
// Response:     { "access_token", "refresh_token", "expires_at", "user" }
func (h *AuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	var req googleLoginRequest
	if fieldErrs := validator.DecodeAndValidate(r, &req); fieldErrs != nil {
		apierrors.WriteValidationError(w, r, fieldErrs)
		return
	}

	device := service.DeviceInfo{
		Platform:  req.Platform,
		UserAgent: r.Header.Get("User-Agent"),
		IPAddress: r.RemoteAddr,
	}

	result, err := h.svc.GoogleLogin(r.Context(), req.IDToken, device)
	if err != nil {
		if errors.Is(err, service.ErrUnauthenticated) {
			apierrors.WriteError(w, r, http.StatusUnauthorized, "invalid-firebase-token",
				"Unauthorized", "Firebase ID token is invalid or expired")
			return
		}
		apierrors.WriteError(w, r, http.StatusInternalServerError, "internal",
			"Internal Server Error", "Authentication failed")
		return
	}

	writeJSON(w, http.StatusOK, authResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		TokenType:    result.TokenType,
		ExpiresAt:    result.ExpiresAt,
		User:         toUserProfile(result.User),
	})
}

// Refresh handles POST /v1/auth/refresh.
// Accepts a plaintext refresh token and returns a new token pair (rotation).
//
// Request body: { "refresh_token": "<plaintext_token>" }
// Response:     { "access_token", "refresh_token", "expires_at" }
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if fieldErrs := validator.DecodeAndValidate(r, &req); fieldErrs != nil {
		apierrors.WriteValidationError(w, r, fieldErrs)
		return
	}

	pair, err := h.svc.RefreshTokens(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, service.ErrUnauthenticated) {
			apierrors.WriteError(w, r, http.StatusUnauthorized, "invalid-refresh-token",
				"Unauthorized", err.Error())
			return
		}
		apierrors.WriteError(w, r, http.StatusInternalServerError, "internal",
			"Internal Server Error", "Token refresh failed")
		return
	}

	writeJSON(w, http.StatusOK, authResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    pair.TokenType,
		ExpiresAt:    pair.ExpiresAt,
	})
}

// Logout handles POST /v1/auth/logout.
// Requires a valid JWT access token. Revokes the provided refresh token.
// Always returns 204 — callers must treat logout as idempotent.
//
// Request body: { "refresh_token": "<plaintext_token>" }
// Response:     204 No Content
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Require authentication to prevent anonymous token scanning.
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		apierrors.WriteError(w, r, http.StatusUnauthorized, "missing-token",
			"Unauthorized", "Authentication required")
		return
	}

	var req logoutRequest
	if fieldErrs := validator.DecodeAndValidate(r, &req); fieldErrs != nil {
		apierrors.WriteValidationError(w, r, fieldErrs)
		return
	}

	// Logout is always successful from the client's perspective.
	_ = h.svc.Logout(r.Context(), req.RefreshToken)

	w.WriteHeader(http.StatusNoContent)
}

// ─── Helper ───────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
