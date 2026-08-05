package service

import "errors"

// Service-layer sentinel errors.
// Handlers check these with errors.Is to map them to HTTP status codes.
var (
	// ErrUnauthenticated is returned when a credential is invalid or expired.
	ErrUnauthenticated = errors.New("unauthenticated")

	// ErrNotFound is returned when a requested resource does not exist.
	ErrNotFound = errors.New("not found")

	// ErrInvalid is returned when input data fails business-rule validation.
	ErrInvalid = errors.New("invalid")
)
