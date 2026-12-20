package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestDoBuildsURLAndQuery(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := Do(context.Background(), &Config{BaseURL: srv.URL}, http.MethodGet, "/runs/get", url.Values{"run_id": {"abc"}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/runs/get" {
		t.Fatalf("path = %q, want /runs/get", gotPath)
	}
	if gotQuery != "run_id=abc" {
		t.Fatalf("query = %q, want run_id=abc", gotQuery)
	}
}

func TestDoJSONBodyAndDecode(t *testing.T) {
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"experiments":[]}`)
	}))
	defer srv.Close()

	reqBody := map[string]any{"max_results": 10}
	var out struct {
		Experiments []string `json:"experiments"`
	}
	err := Do(context.Background(), &Config{BaseURL: srv.URL}, http.MethodPost, "/experiments/search", nil, reqBody, &out)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"max_results":10}`
	if string(gotBody) != want {
		t.Fatalf("body = %s, want %s", gotBody, want)
	}
}

func TestDoBasicAuth(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &Config{BaseURL: srv.URL, Username: "user", Password: "pass"}
	if err := Do(context.Background(), cfg, http.MethodGet, "/x", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	// base64 encoding of "user:pass"
	want := "Basic dXNlcjpwYXNz"
	if gotAuth != want {
		t.Fatalf("Authorization = %q, want %q", gotAuth, want)
	}
}

func TestDoBearerToken(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &Config{BaseURL: srv.URL, BearerToken: "tok"}
	if err := Do(context.Background(), cfg, http.MethodGet, "/x", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer tok" {
		t.Fatalf("Authorization = %q, want %q", gotAuth, "Bearer tok")
	}
}

func TestDoCustomHeader(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Custom")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &Config{BaseURL: srv.URL, Headers: http.Header{"X-Custom": {"v"}}}
	if err := Do(context.Background(), cfg, http.MethodGet, "/x", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got != "v" {
		t.Fatalf("X-Custom = %q, want v", got)
	}
}

func TestDoHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error_code":"RESOURCE_DOES_NOT_EXIST","message":"nope"}`)
	}))
	defer srv.Close()

	err := Do(context.Background(), &Config{BaseURL: srv.URL}, http.MethodGet, "/runs/get", nil, nil, nil)
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("err = %T (%v), want *HTTPError", err, err)
	}
	if httpErr.StatusCode != http.StatusNotFound {
		t.Fatalf("StatusCode = %d", httpErr.StatusCode)
	}
	if !json.Valid(httpErr.Body) {
		t.Fatalf("Body should carry the raw JSON error: %s", httpErr.Body)
	}
}
