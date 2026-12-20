package mlflow

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestAPIErrorFromBodyJSON(t *testing.T) {
	e := apiErrorFromBody(http.StatusNotFound, []byte(`{"error_code":"RESOURCE_DOES_NOT_EXIST","message":"Run abc not found"}`))
	if e.StatusCode != http.StatusNotFound {
		t.Fatalf("StatusCode = %d, want %d", e.StatusCode, http.StatusNotFound)
	}
	if e.Code != "RESOURCE_DOES_NOT_EXIST" {
		t.Fatalf("Code = %q", e.Code)
	}
	if e.Message != "Run abc not found" {
		t.Fatalf("Message = %q", e.Message)
	}
	if !strings.Contains(e.Error(), "RESOURCE_DOES_NOT_EXIST") {
		t.Fatalf("Error() missing code: %s", e.Error())
	}
}

func TestAPIErrorFromBodyText(t *testing.T) {
	e := apiErrorFromBody(http.StatusBadGateway, []byte("upstream error"))
	if e.StatusCode != http.StatusBadGateway || e.Code != "" {
		t.Fatalf("unexpected APIError: %+v", e)
	}
	if e.Message != "upstream error" {
		t.Fatalf("Message = %q", e.Message)
	}
}

func TestAPIErrorFromBodyEmpty(t *testing.T) {
	e := apiErrorFromBody(http.StatusInternalServerError, nil)
	if e.Message != "" {
		t.Fatalf("Message = %q, want empty", e.Message)
	}
	if !strings.Contains(e.Error(), http.StatusText(http.StatusInternalServerError)) {
		t.Fatalf("Error() should fall back to status text: %s", e.Error())
	}
}

func TestAPIErrorFromBodyLong(t *testing.T) {
	body := strings.Repeat("x", 300)
	e := apiErrorFromBody(http.StatusBadRequest, []byte(body))
	if len(e.Message) > 203 {
		t.Fatalf("Message not truncated: len=%d", len(e.Message))
	}
	if !strings.HasSuffix(e.Message, "...") {
		t.Fatalf("Message should end with ...: %q", e.Message)
	}
}

func TestIsNotFoundAndIsStatus(t *testing.T) {
	notFound := &APIError{StatusCode: http.StatusNotFound, Code: "RESOURCE_DOES_NOT_EXIST"}
	wrapped := fmt.Errorf("fetching run: %w", notFound)

	if !IsNotFound(notFound) {
		t.Fatal("IsNotFound should be true for a 404 APIError")
	}
	if !IsNotFound(wrapped) {
		t.Fatal("IsNotFound should work through wrapping")
	}
	if !IsStatus(wrapped, http.StatusNotFound) {
		t.Fatal("IsStatus(404) should be true")
	}
	if IsStatus(wrapped, http.StatusInternalServerError) {
		t.Fatal("IsStatus(500) should be false")
	}
	if IsNotFound(errors.New("not an api error")) {
		t.Fatal("IsNotFound should be false for a plain error")
	}
}

func TestIsResourceAlreadyExists(t *testing.T) {
	already := &APIError{StatusCode: http.StatusBadRequest, Code: "RESOURCE_ALREADY_EXISTS"}
	if !IsResourceAlreadyExists(already) {
		t.Fatal("IsResourceAlreadyExists should be true")
	}
	if IsResourceAlreadyExists(&APIError{StatusCode: http.StatusBadRequest, Code: "OTHER"}) {
		t.Fatal("IsResourceAlreadyExists should be false for other codes")
	}
	if IsResourceAlreadyExists(errors.New("plain")) {
		t.Fatal("IsResourceAlreadyExists should be false for a plain error")
	}
}
