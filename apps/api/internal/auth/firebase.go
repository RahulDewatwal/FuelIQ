// Package auth provides Firebase token verification and related identity helpers.
// It intentionally has no dependencies on our own data layer — it is a pure
// identity adapter. All application state lives in PostgreSQL.
package auth

import (
	"context"
	"fmt"
	"strings"

	firebase "firebase.google.com/go/v4"
	firebaseauth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

// FirebaseClaims contains user identity information extracted from a verified
// Firebase ID token. Only fields that Firebase reliably populates for Google
// Sign-In are included.
type FirebaseClaims struct {
	UID     string
	Email   string
	Name    string
	Picture string
}

// FirebaseVerifier abstracts Firebase ID token verification.
// Two implementations exist:
//   - realFirebaseVerifier  — uses Firebase Admin SDK (production)
//   - MockFirebaseVerifier  — parses a structured string (development / CI)
type FirebaseVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (*FirebaseClaims, error)
}

// ─── Real implementation ──────────────────────────────────────────────────────

type realFirebaseVerifier struct {
	client *firebaseauth.Client
}

// NewFirebaseVerifier initialises the Firebase Admin SDK and returns a verifier.
// Exactly one of credentialsFile (path) or credentialsJSON (raw JSON bytes) must
// be non-empty.
func NewFirebaseVerifier(ctx context.Context, credentialsFile, credentialsJSON string) (FirebaseVerifier, error) {
	var opt option.ClientOption
	switch {
	case credentialsJSON != "":
		opt = option.WithCredentialsJSON([]byte(credentialsJSON))
	case credentialsFile != "":
		opt = option.WithCredentialsFile(credentialsFile)
	default:
		return nil, fmt.Errorf("firebase: no credentials provided — set FIREBASE_CREDENTIALS_FILE or FIREBASE_CREDENTIALS_JSON")
	}

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, fmt.Errorf("firebase: init app: %w", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("firebase: init auth client: %w", err)
	}

	return &realFirebaseVerifier{client: client}, nil
}

func (v *realFirebaseVerifier) VerifyIDToken(ctx context.Context, idToken string) (*FirebaseClaims, error) {
	token, err := v.client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, fmt.Errorf("firebase: verify token: %w", err)
	}

	claims := &FirebaseClaims{UID: token.UID}

	if email, ok := token.Claims["email"].(string); ok {
		claims.Email = email
	}
	if name, ok := token.Claims["name"].(string); ok {
		claims.Name = name
	}
	if picture, ok := token.Claims["picture"].(string); ok {
		claims.Picture = picture
	}

	return claims, nil
}

// ─── Mock implementation ──────────────────────────────────────────────────────

// MockFirebaseVerifier is used in development and CI when no Firebase project
// is available. It accepts tokens in the format:
//
//	mock:<uid>:<email>[:<name>[:<picture_url>]]
//
// Example:
//
//	mock:local-uid-001:dev@fueliq.in:Dev User:https://example.com/photo.jpg
//
// Set FIREBASE_MOCK_MODE=true (or leave credentials unset in non-production)
// to activate this verifier.
type MockFirebaseVerifier struct{}

// NewMockFirebaseVerifier returns a MockFirebaseVerifier.
func NewMockFirebaseVerifier() FirebaseVerifier {
	return &MockFirebaseVerifier{}
}

func (m *MockFirebaseVerifier) VerifyIDToken(_ context.Context, idToken string) (*FirebaseClaims, error) {
	if !strings.HasPrefix(idToken, "mock:") {
		return nil, fmt.Errorf(
			"firebase mock: token must start with 'mock:' in development mode. "+
				"Format: mock:<uid>:<email>[:<name>[:<picture>]]",
		)
	}

	raw := strings.TrimPrefix(idToken, "mock:")
	parts := strings.SplitN(raw, ":", 4)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("firebase mock: uid and email are required in mock token")
	}

	claims := &FirebaseClaims{
		UID:   parts[0],
		Email: parts[1],
	}
	if len(parts) > 2 {
		claims.Name = parts[2]
	}
	if len(parts) > 3 {
		claims.Picture = parts[3]
	}

	return claims, nil
}
