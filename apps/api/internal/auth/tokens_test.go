package auth_test

import (
	"testing"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
)

func TestGenerateRefreshToken_Format(t *testing.T) {
	plain, hash, err := auth.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}
	// Plaintext: 32 random bytes hex-encoded = 64 chars.
	if len(plain) != 64 {
		t.Errorf("plaintext length: want 64 got %d", len(plain))
	}
	// Hash: SHA-256 = 32 bytes = 64 hex chars.
	if len(hash) != 64 {
		t.Errorf("hash length: want 64 got %d", len(hash))
	}
	if plain == hash {
		t.Error("plaintext and hash must not be equal")
	}
}

func TestGenerateRefreshToken_Uniqueness(t *testing.T) {
	const n = 200
	seen := make(map[string]bool, n*2)

	for range n {
		plain, hash, err := auth.GenerateRefreshToken()
		if err != nil {
			t.Fatalf("GenerateRefreshToken: %v", err)
		}
		if seen[plain] {
			t.Fatal("duplicate plaintext token generated")
		}
		if seen[hash] {
			t.Fatal("duplicate hash generated")
		}
		seen[plain] = true
		seen[hash] = true
	}
}

func TestHashRefreshToken_Deterministic(t *testing.T) {
	const plain = "some-fixed-plaintext-token-for-determinism-test"

	h1 := auth.HashRefreshToken(plain)
	h2 := auth.HashRefreshToken(plain)

	if h1 != h2 {
		t.Fatalf("HashRefreshToken not deterministic: %q != %q", h1, h2)
	}
}

func TestHashRefreshToken_DifferentInputs(t *testing.T) {
	h1 := auth.HashRefreshToken("token-a")
	h2 := auth.HashRefreshToken("token-b")

	if h1 == h2 {
		t.Fatal("different inputs must produce different hashes")
	}
}

func TestGenerateAndHash_Consistent(t *testing.T) {
	plain, storedHash, err := auth.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}

	// Simulates what happens on token presentation: hash the plaintext and
	// compare with the stored hash.
	computed := auth.HashRefreshToken(plain)
	if computed != storedHash {
		t.Errorf("computed hash %q does not match stored hash %q", computed, storedHash)
	}
}
