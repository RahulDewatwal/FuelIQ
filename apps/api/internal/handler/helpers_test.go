package handler_test

import (
	"testing"

	"github.com/google/uuid"
)

// mustParseUUID parses a UUID string and panics if parsing fails.
// For test-only setup code.
func mustParseUUID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		panic("mustParseUUID: " + err.Error())
	}
	return id
}

// expectStatus checks the HTTP response status and fails the test if mismatched.
func expectStatus(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("HTTP status: want %d got %d", want, got)
	}
}

