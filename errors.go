package mlflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// APIError is a non-2xx response from the MLflow server.
type APIError struct {
	StatusCode int
	Code       string // MLflow error_code, when the body carries one.
	Message    string
}

func (e *APIError) Error() string {
	switch {
	case e.Code != "":
		return fmt.Sprintf("mlflow: %s (HTTP %d): %s", e.Code, e.StatusCode, e.Message)
	case e.Message != "":
		return fmt.Sprintf("mlflow: HTTP %d: %s", e.StatusCode, e.Message)
	default:
		return fmt.Sprintf("mlflow: HTTP %d: %s", e.StatusCode, http.StatusText(e.StatusCode))
	}
}

// apiErrorFromBody decodes an MLflow error body. The canonical shape is
// {"error_code": "...", "message": "..."}, but not every endpoint returns JSON;
// fall back to the raw text.
func apiErrorFromBody(status int, body []byte) *APIError {
	var payload struct {
		Code    string `json:"error_code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && payload.Code != "" {
		return &APIError{StatusCode: status, Code: payload.Code, Message: payload.Message}
	}
	msg := strings.TrimSpace(string(body))
	if r := []rune(msg); len(r) > 200 {
		msg = string(r[:200]) + "..."
	}
	return &APIError{StatusCode: status, Message: msg}
}

// IsNotFound reports whether err is an *APIError with HTTP status 404.
func IsNotFound(err error) bool {
	return IsStatus(err, http.StatusNotFound)
}

// IsResourceAlreadyExists reports whether err is an *APIError with MLflow's
// RESOURCE_ALREADY_EXISTS error code.
func IsResourceAlreadyExists(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == "RESOURCE_ALREADY_EXISTS"
}

// IsStatus reports whether err is an *APIError with the given HTTP status code.
func IsStatus(err error, code int) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == code
}
