package validator_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/RahulDewatwal/fueliq/api/internal/validator"
)

type loginReq struct {
	IDToken  string `json:"id_token" validate:"required"`
	Platform string `json:"platform"`
}

type profileReq struct {
	Name  *string `json:"name"  validate:"omitempty,min=1,max=100"`
	Phone *string `json:"phone" validate:"omitempty,phone_e164_in"`
}

func makeRequest(body string) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func TestDecodeAndValidate_ValidBody(t *testing.T) {
	r := makeRequest(`{"id_token":"firebase-id-token-here"}`)
	var dst loginReq
	errs := validator.DecodeAndValidate(r, &dst)
	if len(errs) != 0 {
		t.Fatalf("expected no errors, got %+v", errs)
	}
	if dst.IDToken != "firebase-id-token-here" {
		t.Errorf("IDToken: want %q got %q", "firebase-id-token-here", dst.IDToken)
	}
}

func TestDecodeAndValidate_MissingRequired(t *testing.T) {
	r := makeRequest(`{}`)
	var dst loginReq
	errs := validator.DecodeAndValidate(r, &dst)
	if len(errs) == 0 {
		t.Fatal("expected validation errors for missing required field")
	}
	if errs[0].Code != "REQUIRED" {
		t.Errorf("Code: want REQUIRED got %q", errs[0].Code)
	}
}

func TestDecodeAndValidate_InvalidJSON(t *testing.T) {
	r := makeRequest(`not-json`)
	var dst loginReq
	errs := validator.DecodeAndValidate(r, &dst)
	if len(errs) == 0 {
		t.Fatal("expected error for invalid JSON")
	}
	if errs[0].Code != "INVALID_JSON" {
		t.Errorf("Code: want INVALID_JSON got %q", errs[0].Code)
	}
}

func TestDecodeAndValidate_ValidPhone(t *testing.T) {
	phone := "+919876543210"
	r := makeRequest(`{"phone":"+919876543210"}`)
	var dst profileReq
	errs := validator.DecodeAndValidate(r, &dst)
	if len(errs) != 0 {
		t.Fatalf("expected no errors for valid phone, got %+v", errs)
	}
	if dst.Phone == nil || *dst.Phone != phone {
		t.Errorf("Phone: want %q got %v", phone, dst.Phone)
	}
}

func TestDecodeAndValidate_InvalidPhone(t *testing.T) {
	cases := []string{
		`{"phone":"9876543210"}`,    // missing +91
		`{"phone":"+91123456789"}`,  // starts with 1 (invalid Indian prefix)
		`{"phone":"+44987654321"}`,  // UK number
		`{"phone":"not-a-phone"}`,
	}

	for _, body := range cases {
		r := makeRequest(body)
		var dst profileReq
		errs := validator.DecodeAndValidate(r, &dst)
		if len(errs) == 0 {
			t.Errorf("body %q: expected validation error, got none", body)
		}
	}
}

func TestDecodeAndValidate_NameTooLong(t *testing.T) {
	long := strings.Repeat("x", 101)
	r := makeRequest(`{"name":"` + long + `"}`)
	var dst profileReq
	errs := validator.DecodeAndValidate(r, &dst)
	if len(errs) == 0 {
		t.Fatal("expected error for name > 100 chars")
	}
	if errs[0].Code != "TOO_LONG" {
		t.Errorf("Code: want TOO_LONG got %q", errs[0].Code)
	}
}

func TestDecodeAndValidate_OptionalFieldsOmitted(t *testing.T) {
	r := makeRequest(`{}`)
	var dst profileReq
	errs := validator.DecodeAndValidate(r, &dst)
	if len(errs) != 0 {
		t.Fatalf("expected no errors when all optional fields omitted, got %+v", errs)
	}
}
