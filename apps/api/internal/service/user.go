package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/RahulDewatwal/fueliq/api/internal/repository"
)

// UserService handles user profile reads and updates.
type UserService struct {
	users repository.UserRepository
	log   *zap.Logger
}

// NewUserService creates a UserService.
func NewUserService(users repository.UserRepository, log *zap.Logger) *UserService {
	return &UserService{users: users, log: log}
}

// GetMe returns the profile for the authenticated user.
func (s *UserService) GetMe(ctx context.Context, userID uuid.UUID) (*repository.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("user service: get me: %w", err)
	}
	return user, nil
}

// UpdateMe updates the user's editable profile fields.
// A nil field in params means "leave unchanged".
func (s *UserService) UpdateMe(ctx context.Context, userID uuid.UUID, params repository.UpdateProfileParams) (*repository.User, error) {
	user, err := s.users.UpdateProfile(ctx, userID, params)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("user service: update me: %w", err)
	}

	s.log.Info("user profile updated", zap.String("user_id", userID.String()))
	return user, nil
}
