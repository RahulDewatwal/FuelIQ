package repository

import "errors"

// Sentinel errors used by all repository implementations.
// Services and handlers check these with errors.Is.
var (
	// ErrNotFound is returned when a record matching the query does not exist.
	ErrNotFound = errors.New("record not found")

	// ErrConflict is returned when a unique constraint would be violated.
	ErrConflict = errors.New("record already exists")
)
