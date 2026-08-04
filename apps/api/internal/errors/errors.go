package apierrors

import (
	"encoding/json"
	"net/http"
)

// ProblemDetail implements RFC 7807 — Problem Details for HTTP APIs.
// https://www.rfc-editor.org/rfc/rfc7807
type ProblemDetail struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
	TraceID  string `json:"trace_id,omitempty"`
}

// ValidationError extends ProblemDetail with a list of field-level errors.
type ValidationError struct {
	ProblemDetail
	Errors []FieldError `json:"errors"`
}

// FieldError describes a single validation failure on a specific field.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

const baseErrorURL = "https://api.fueliq.in/errors/"

// WriteError writes a RFC 7807 JSON error response.
func WriteError(w http.ResponseWriter, r *http.Request, status int, errType, title, detail string) {
	traceID := r.Header.Get("X-Request-ID")

	problem := ProblemDetail{
		Type:     baseErrorURL + errType,
		Title:    title,
		Status:   status,
		Detail:   detail,
		Instance: r.URL.Path,
		TraceID:  traceID,
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(problem)
}

// WriteValidationError writes a RFC 7807 validation error with field details.
func WriteValidationError(w http.ResponseWriter, r *http.Request, fieldErrors []FieldError) {
	traceID := r.Header.Get("X-Request-ID")

	verr := ValidationError{
		ProblemDetail: ProblemDetail{
			Type:     baseErrorURL + "validation",
			Title:    "Validation Error",
			Status:   http.StatusBadRequest,
			Instance: r.URL.Path,
			TraceID:  traceID,
		},
		Errors: fieldErrors,
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(verr)
}
