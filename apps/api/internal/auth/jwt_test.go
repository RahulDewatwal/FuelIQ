package auth_test

import (
	"testing"
	"time"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
)

const validSecret = "a-test-secret-that-is-definitely-long-enough-32ch"

func TestNewJWTManager_ShortSecret(t *testing.T) {
	_, err := auth.NewJWTManager("tooshort", 15*time.Minute)
	if err == nil {
		t.Fatal("expected error for secret shorter than 32 chars, got nil")
	}
}

func TestJWTManager_GenerateAndParse_RoundTrip(t *testing.T) {
	mgr, err := auth.NewJWTManager(validSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}

	token, err := mgr.GenerateAccessToken("user-uuid-123", "test@fueliq.in", "USER", "device-abc")
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := mgr.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}

	if claims.UserID != "user-uuid-123" {
		t.Errorf("UserID: want %q got %q", "user-uuid-123", claims.UserID)
	}
	if claims.Email != "test@fueliq.in" {
		t.Errorf("Email: want %q got %q", "test@fueliq.in", claims.Email)
	}
	if claims.Role != "USER" {
		t.Errorf("Role: want %q got %q", "USER", claims.Role)
	}
	if claims.DeviceID != "device-abc" {
		t.Errorf("DeviceID: want %q got %q", "device-abc", claims.DeviceID)
	}
}

func TestJWTManager_ExpiredToken(t *testing.T) {
	// Negative expiry causes the token to be expired immediately.
	mgr, err := auth.NewJWTManager(validSecret, -time.Second)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}

	token, err := mgr.GenerateAccessToken("u1", "u@test.com", "USER", "")
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}

	_, err = mgr.ParseAccessToken(token)
	if err == nil {
		t.Fatal("expected error parsing expired token, got nil")
	}
}

func TestJWTManager_WrongSecret(t *testing.T) {
	mgr1, _ := auth.NewJWTManager("secret-one-which-is-long-enough-for-test", 15*time.Minute)
	mgr2, _ := auth.NewJWTManager("secret-two-which-is-long-enough-for-test", 15*time.Minute)

	token, _ := mgr1.GenerateAccessToken("u1", "u@test.com", "USER", "")

	_, err := mgr2.ParseAccessToken(token)
	if err == nil {
		t.Fatal("expected error for token signed with different secret, got nil")
	}
}

func TestJWTManager_TamperedSignature(t *testing.T) {
	mgr, _ := auth.NewJWTManager(validSecret, 15*time.Minute)
	token, _ := mgr.GenerateAccessToken("u1", "u@test.com", "USER", "")

	_, err := mgr.ParseAccessToken(token + "corrupted")
	if err == nil {
		t.Fatal("expected error for tampered token, got nil")
	}
}

func TestJWTManager_EmptyToken(t *testing.T) {
	mgr, _ := auth.NewJWTManager(validSecret, 15*time.Minute)
	_, err := mgr.ParseAccessToken("")
	if err == nil {
		t.Fatal("expected error for empty token, got nil")
	}
}
