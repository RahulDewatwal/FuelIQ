// Package service contains business logic. Services depend on repository
// interfaces and auth primitives, never on HTTP or database drivers directly.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
	"github.com/RahulDewatwal/fueliq/api/internal/repository"
)

// TokenPair holds an access + refresh token pair returned after authentication.
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"` // plaintext — sent to client
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"` // refresh token expiry
}

// LoginResult bundles the token pair with the authenticated user's profile.
type LoginResult struct {
	TokenPair
	User *repository.User
}

// DeviceInfo contains metadata about the device making the request.
// All fields are optional; missing fields are stored as NULL.
type DeviceInfo struct {
	Platform  string // "web" | "android" | "ios"
	UserAgent string
	IPAddress string
}

// AuthService orchestrates the authentication lifecycle.
type AuthService struct {
	firebase      auth.FirebaseVerifier
	jwtManager    *auth.JWTManager
	users         repository.UserRepository
	tokens        repository.TokenRepository
	sessions      repository.SessionRepository
	refreshExpiry time.Duration
	log           *zap.Logger
}

// NewAuthService constructs an AuthService with all required dependencies.
func NewAuthService(
	fbVerifier auth.FirebaseVerifier,
	jwtManager *auth.JWTManager,
	users repository.UserRepository,
	tokens repository.TokenRepository,
	sessions repository.SessionRepository,
	refreshExpiry time.Duration,
	log *zap.Logger,
) *AuthService {
	return &AuthService{
		firebase:      fbVerifier,
		jwtManager:    jwtManager,
		users:         users,
		tokens:        tokens,
		sessions:      sessions,
		refreshExpiry: refreshExpiry,
		log:           log,
	}
}

// GoogleLogin verifies a Firebase ID token (from Google Sign-In) and returns
// a token pair + user profile. Creates the user record on first login.
func (s *AuthService) GoogleLogin(ctx context.Context, idToken string, device DeviceInfo) (*LoginResult, error) {
	// 1. Verify Firebase ID token — this is the only Firebase call.
	fbClaims, err := s.firebase.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnauthenticated, err)
	}

	// 2. Upsert user in our PostgreSQL database.
	upsertParams := repository.UpsertUserParams{
		FirebaseUID: fbClaims.UID,
	}
	if fbClaims.Email != "" {
		upsertParams.Email = &fbClaims.Email
	}
	if fbClaims.Name != "" {
		upsertParams.Name = &fbClaims.Name
	}
	if fbClaims.Picture != "" {
		upsertParams.ProfilePhoto = &fbClaims.Picture
	}

	user, err := s.users.UpsertByFirebaseUID(ctx, upsertParams)
	if err != nil {
		return nil, fmt.Errorf("auth: upsert user: %w", err)
	}

	// 3. Create a device session.
	sessionParams := repository.CreateSessionParams{UserID: user.ID}
	if device.Platform != "" {
		sessionParams.Platform = &device.Platform
	}
	if device.UserAgent != "" {
		sessionParams.UserAgent = &device.UserAgent
	}
	if device.IPAddress != "" {
		sessionParams.IPAddress = &device.IPAddress
	}

	session, err := s.sessions.Create(ctx, sessionParams)
	if err != nil {
		return nil, fmt.Errorf("auth: create session: %w", err)
	}

	// 4. Issue access + refresh token pair.
	pair, err := s.issueTokenPair(ctx, user, &session.ID)
	if err != nil {
		return nil, err
	}

	s.log.Info("user authenticated via google",
		zap.String("user_id", user.ID.String()),
		zap.String("platform", device.Platform),
	)

	return &LoginResult{TokenPair: *pair, User: user}, nil
}

// RefreshTokens rotates a refresh token.
// The presented token is revoked and a new pair is issued.
// If a revoked token is presented (possible token theft), ALL tokens for that
// user are immediately revoked as a security precaution.
func (s *AuthService) RefreshTokens(ctx context.Context, plainRefreshToken string) (*TokenPair, error) {
	hash := auth.HashRefreshToken(plainRefreshToken)

	stored, err := s.tokens.GetByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: token not found", ErrUnauthenticated)
		}
		return nil, fmt.Errorf("auth: refresh: %w", err)
	}

	// Detect revoked token re-use — possible replay attack.
	if stored.RevokedAt != nil {
		s.log.Warn("revoked refresh token presented — revoking all user tokens",
			zap.String("token_id", stored.ID.String()),
			zap.String("user_id", stored.UserID.String()),
		)
		_ = s.tokens.RevokeAllForUser(ctx, stored.UserID)
		return nil, fmt.Errorf("%w: token has been revoked", ErrUnauthenticated)
	}

	if time.Now().After(stored.ExpiresAt) {
		return nil, fmt.Errorf("%w: token has expired", ErrUnauthenticated)
	}

	// Revoke the old token (rotation — each token is single-use).
	if err := s.tokens.Revoke(ctx, stored.ID); err != nil {
		return nil, fmt.Errorf("auth: revoke old token: %w", err)
	}

	user, err := s.users.GetByID(ctx, stored.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: refresh: fetch user: %w", err)
	}

	return s.issueTokenPair(ctx, user, stored.DeviceID)
}

// Logout revokes the refresh token associated with the presented plaintext.
// If the token doesn't exist or is already revoked, the call is a no-op.
func (s *AuthService) Logout(ctx context.Context, plainRefreshToken string) error {
	hash := auth.HashRefreshToken(plainRefreshToken)

	stored, err := s.tokens.GetByHash(ctx, hash)
	if err != nil {
		return nil // already gone — treat as success
	}

	return s.tokens.Revoke(ctx, stored.ID)
}

// issueTokenPair generates a JWT access token and a new refresh token,
// stores the refresh token hash in the database, and returns both.
func (s *AuthService) issueTokenPair(ctx context.Context, user *repository.User, deviceID *uuid.UUID) (*TokenPair, error) {
	deviceIDStr := ""
	if deviceID != nil && *deviceID != uuid.Nil {
		deviceIDStr = deviceID.String()
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(
		user.ID.String(), safeDeref(user.Email), user.Role, deviceIDStr,
	)
	if err != nil {
		return nil, fmt.Errorf("auth: generate access token: %w", err)
	}

	plainRT, hashRT, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("auth: generate refresh token: %w", err)
	}

	expiresAt := time.Now().Add(s.refreshExpiry)
	tokenParams := repository.CreateTokenParams{
		UserID:    user.ID,
		TokenHash: hashRT,
		DeviceID:  deviceID,
		ExpiresAt: expiresAt,
	}

	if _, err := s.tokens.Create(ctx, tokenParams); err != nil {
		return nil, fmt.Errorf("auth: store refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: plainRT,
		TokenType:    "Bearer",
		ExpiresAt:    expiresAt,
	}, nil
}

func safeDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
