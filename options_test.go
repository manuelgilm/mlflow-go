package mlflow

import (
	"net/http"
	"testing"
	"time"
)

func TestNewDefaults(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if c.cfg.BaseURL != "http://localhost:5000" {
		t.Fatalf("BaseURL = %q", c.cfg.BaseURL)
	}
	if c.cfg.HTTPClient == nil {
		t.Fatal("HTTPClient is nil")
	}
	if c.cfg.HTTPClient.Timeout != 10*time.Second {
		t.Fatalf("Timeout = %s, want 10s", c.cfg.HTTPClient.Timeout)
	}
}

func TestWithTrackingURI(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"plain", "http://localhost:5000", "http://localhost:5000", false},
		{"https", "https://mlflow.example.com", "https://mlflow.example.com", false},
		{"trailing slash", "http://localhost:5000/", "http://localhost:5000", false},
		{"path prefix", "https://host/mlflow", "https://host/mlflow", false},
		{"bad scheme", "ftp://localhost:5000", "", true},
		{"no host", "http://", "", true},
		{"malformed", "://bad", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := New(WithTrackingURI(tt.raw))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tt.raw)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c.cfg.BaseURL != tt.want {
				t.Fatalf("BaseURL = %q, want %q", c.cfg.BaseURL, tt.want)
			}
		})
	}
}

func TestWithHTTPClientNil(t *testing.T) {
	if _, err := New(WithHTTPClient(nil)); err == nil {
		t.Fatal("expected error for nil HTTP client")
	}
}

func TestWithHTTPClientCustom(t *testing.T) {
	hc := &http.Client{}
	c, err := New(WithHTTPClient(hc))
	if err != nil {
		t.Fatal(err)
	}
	if c.cfg.HTTPClient != hc {
		t.Fatal("HTTPClient not set to the custom client")
	}
}
