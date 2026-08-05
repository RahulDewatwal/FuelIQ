// Package validator provides request body decoding and struct validation.
// It wraps go-playground/validator with FuelIQ-specific custom validators
// and maps validation errors to RFC 7807 FieldError format.
package validator

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"

	apierrors "github.com/RahulDewatwal/fueliq/api/internal/errors"
)

var (
	v           *validator.Validate
	phoneRegexp = regexp.MustCompile(`^\+91[6-9]\d{9}$`)
)

func init() {
	v = validator.New()

	// Use JSON tag names in error messages instead of Go struct field names.
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Custom: Indian mobile number in E.164 format (+91XXXXXXXXXX).
	_ = v.RegisterValidation("phone_e164_in", func(fl validator.FieldLevel) bool {
		return phoneRegexp.MatchString(fl.Field().String())
	})
}

// DecodeAndValidate decodes JSON from r.Body into dst and runs struct
// validation tags. Returns a non-nil slice of FieldError on failure.
func DecodeAndValidate(r *http.Request, dst any) []apierrors.FieldError {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return []apierrors.FieldError{{
			Field:   "body",
			Code:    "INVALID_JSON",
			Message: fmt.Sprintf("request body must be valid JSON: %v", err),
		}}
	}

	if err := v.Struct(dst); err != nil {
		var validationErrs validator.ValidationErrors
		if errors.As(err, &validationErrs) {
			return toFieldErrors(validationErrs)
		}
	}

	return nil
}

func toFieldErrors(errs validator.ValidationErrors) []apierrors.FieldError {
	out := make([]apierrors.FieldError, 0, len(errs))
	for _, e := range errs {
		out = append(out, apierrors.FieldError{
			Field:   e.Field(),
			Code:    tagToCode(e.Tag()),
			Message: humanMessage(e),
		})
	}
	return out
}

func tagToCode(tag string) string {
	switch tag {
	case "required":
		return "REQUIRED"
	case "email":
		return "INVALID_EMAIL"
	case "min":
		return "TOO_SHORT"
	case "max":
		return "TOO_LONG"
	case "phone_e164_in":
		return "INVALID_PHONE_FORMAT"
	default:
		return "INVALID_VALUE"
	}
}

func humanMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%q is required", e.Field())
	case "email":
		return fmt.Sprintf("%q must be a valid email address", e.Field())
	case "min":
		return fmt.Sprintf("%q must be at least %s characters long", e.Field(), e.Param())
	case "max":
		return fmt.Sprintf("%q must be at most %s characters long", e.Field(), e.Param())
	case "phone_e164_in":
		return "phone must be a valid Indian mobile number in E.164 format (e.g. +919876543210)"
	default:
		return fmt.Sprintf("%q has an invalid value", e.Field())
	}
}
