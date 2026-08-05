package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const refreshTokenBytes = 32 // 256 bits of entropy

// GenerateRefreshToken creates a cryptographically secure refresh token.
//
// Returns:
//   - plaintext: the 64-char hex token sent to the client and stored in cookies/localStorage
//   - hash: the SHA-256 hex digest of plaintext, stored in the database
//
// The plaintext is NEVER stored server-side. Only the hash is persisted, so a
// database breach does not expose usable tokens.
func GenerateRefreshToken() (plaintext, hash string, err error) {
	b := make([]byte, refreshTokenBytes)
	if _, readErr := rand.Read(b); readErr != nil {
		return "", "", fmt.Errorf("tokens: generate random bytes: %w", readErr)
	}
	plaintext = hex.EncodeToString(b)
	hash = HashRefreshToken(plaintext)
	return plaintext, hash, nil
}

// HashRefreshToken returns the SHA-256 hex digest of a plaintext refresh token.
// Used to look up a token presented by the client without storing it in plaintext.
func HashRefreshToken(plaintext string) string {
	h := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(h[:])
}
