package mlflow

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestDoMapsHTTPErrorToAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error_code":"RESOURCE_DOES_NOT_EXIST","message":"Run abc not found"}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	err = c.do(context.Background(), http.MethodGet, "/runs/get", url.Values{"run_id": {"abc"}}, nil, nil)
	if !IsNotFound(err) {
		t.Fatalf("expected IsNotFound, got %v", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Code != "RESOURCE_DOES_NOT_EXIST" {
		t.Fatalf("Code = %q", apiErr.Code)
	}
}

func TestBasicAuthSent(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL), WithBasicAuth("user", "pass"))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.do(context.Background(), http.MethodGet, "/x", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Basic dXNlcjpwYXNz" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
}

func TestPing(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" {
				t.Errorf("path = %q, want /health", r.URL.Path)
			}
			_, _ = io.WriteString(w, "OK")
		}))
		defer srv.Close()

		c, err := New(WithTrackingURI(srv.URL))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Ping(context.Background()); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("unhealthy status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		c, err := New(WithTrackingURI(srv.URL))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Ping(context.Background()); err == nil {
			t.Fatal("expected error for 500")
		}
	})

	t.Run("unhealthy body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "down")
		}))
		defer srv.Close()

		c, err := New(WithTrackingURI(srv.URL))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Ping(context.Background()); err == nil {
			t.Fatal("expected error for non-OK body")
		}
	})
}
