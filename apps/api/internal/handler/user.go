package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/RahulDewatwal/fueliq/api/internal/repository"
	"github.com/RahulDewatwal/fueliq/api/internal/service"
	apierrors "github.com/RahulDewatwal/fueliq/api/internal/errors"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
	"github.com/RahulDewatwal/fueliq/api/internal/validator"
)

// ─── Service interface ────────────────────────────────────────────────────────

// UserServicer is the subset of service.UserService used by UserHandler.
type UserServicer interface {
	GetMe(ctx context.Context, userID uuid.UUID) (*repository.User, error)
	UpdateMe(ctx context.Context, userID uuid.UUID, params repository.UpdateProfileParams) (*repository.User, error)
}

// UserHandler handles user profile endpoints.
type UserHandler struct {
	svc UserServicer
}

// NewUserHandler creates a UserHandler.
func NewUserHandler(svc UserServicer) *UserHandler {
	return &UserHandler{svc: svc}
}

// ─── Request / Response types ─────────────────────────────────────────────────

// getMeResponse is the response for GET /v1/users/me.
type getMeResponse struct {
	ID           string    `json:"id"`
	Email        *string   `json:"email"`
	Name         *string   `json:"name"`
	Phone        *string   `json:"phone"`
	ProfilePhoto *string   `json:"profile_photo"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// updateMeRequest holds fields the user may update.
// All fields are optional — send only what you want to change.
type updateMeRequest struct {
	Name  *string `json:"name"  validate:"omitempty,min=1,max=100"`
	Phone *string `json:"phone" validate:"omitempty,phone_e164_in"`
}

func toGetMeResponse(u *repository.User) getMeResponse {
	return getMeResponse{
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

// GetMe handles GET /v1/users/me.
// Requires a valid JWT access token.
// Returns the authenticated user's full profile.
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		apierrors.WriteError(w, r, http.StatusUnauthorized, "missing-token",
			"Unauthorized", "Authentication required")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		apierrors.WriteError(w, r, http.StatusUnauthorized, "invalid-token",
			"Unauthorized", "Invalid user ID in token")
		return
	}

	user, err := h.svc.GetMe(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			apierrors.WriteError(w, r, http.StatusNotFound, "user-not-found",
				"Not Found", "User not found")
			return
		}
		apierrors.WriteError(w, r, http.StatusInternalServerError, "internal",
			"Internal Server Error", "Failed to retrieve user profile")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(toGetMeResponse(user))
}

// UpdateMe handles PATCH /v1/users/me.
// Requires a valid JWT access token.
// All fields are optional — only provided fields are updated.
//
// Request body (all optional): { "name": "...", "phone": "+91XXXXXXXXXX" }
// Response: updated user profile
func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		apierrors.WriteError(w, r, http.StatusUnauthorized, "missing-token",
			"Unauthorized", "Authentication required")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		apierrors.WriteError(w, r, http.StatusUnauthorized, "invalid-token",
			"Unauthorized", "Invalid user ID in token")
		return
	}

	var req updateMeRequest
	if fieldErrs := validator.DecodeAndValidate(r, &req); fieldErrs != nil {
		apierrors.WriteValidationError(w, r, fieldErrs)
		return
	}

	params := repository.UpdateProfileParams{
		Name:  req.Name,
		Phone: req.Phone,
	}

	user, err := h.svc.UpdateMe(r.Context(), userID, params)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			apierrors.WriteError(w, r, http.StatusNotFound, "user-not-found",
				"Not Found", "User not found")
			return
		}
		apierrors.WriteError(w, r, http.StatusInternalServerError, "internal",
			"Internal Server Error", "Failed to update user profile")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(toGetMeResponse(user))
}
