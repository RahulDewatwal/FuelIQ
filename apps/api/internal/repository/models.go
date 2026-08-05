// Package repository defines interfaces and PostgreSQL implementations for all
// data access. Each type maps 1:1 to a database table.
// Handlers and services depend on interfaces, not concrete types, for testability.
package repository

import (
	"time"

	"github.com/google/uuid"
)

// User represents a registered application user.
// Firebase is the identity source (FirebaseUID). All other data lives here.
type User struct {
	ID           uuid.UUID
	FirebaseUID  string
	Email        *string
	Name         *string
	Phone        *string
	ProfilePhoto *string
	Role         string // "USER" | "ADMIN"
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// DeviceSession records an active login from a specific device.
type DeviceSession struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Platform   *string // "web" | "android" | "ios"
	UserAgent  *string
	IPAddress  *string // stored as TEXT; validated at app layer
	LastSeenAt time.Time
	CreatedAt  time.Time
}

// RefreshToken stores the SHA-256 hash of an issued refresh token.
// Plaintext is never persisted.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string // SHA-256 hex, 64 chars
	DeviceID  *uuid.UUID
	ExpiresAt time.Time
	RevokedAt *time.Time // nil = valid; non-nil = revoked
	CreatedAt time.Time
}
