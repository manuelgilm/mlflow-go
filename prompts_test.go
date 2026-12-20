package mlflow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParsePromptRef(t *testing.T) {
	tests := []struct {
		ref     string
		name    string
		alias   string
		version string
	}{
		{"name", "name", "", ""},
		{"name@alias", "name", "alias", ""},
		{"name@", "name", "", ""},
		{"prompts:/name@alias", "name", "alias", ""},
		{"prompts:/name/1", "name", "", "1"},
		{"name/1", "name", "", "1"},
	}
	for _, tt := range tests {
		name, alias, version := ParsePromptRef(tt.ref)
		if name != tt.name || alias != tt.alias || version != tt.version {
			t.Errorf("ParsePromptRef(%q) = (%q, %q, %q), want (%q, %q, %q)",
				tt.ref, name, alias, version, tt.name, tt.alias, tt.version)
		}
	}
}

func TestPromptsRegister(t *testing.T) {
	var modelBody CreateModelRequest
	var versionBody CreateModelVersionRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/2.0/mlflow/registered-models/create":
			_ = json.NewDecoder(r.Body).Decode(&modelBody)
			_, _ = io.WriteString(w, `{"registered_model":{"name":"p","latest_versions":[]}}`)
		case "/api/2.0/mlflow/model-versions/create":
			_ = json.NewDecoder(r.Body).Decode(&versionBody)
			_, _ = io.WriteString(w, `{"model_version":{"name":"p","version":"1"}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	pv, err := c.Prompts.Register(context.Background(), &RegisterPromptRequest{
		Name:     "p",
		Template: "Hello {{name}}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pv.Name != "p" || pv.Version != "1" || pv.Template != "Hello {{name}}" {
		t.Fatalf("pv = %+v", pv)
	}

	if !containsTag(modelBody.Tags, promptIsPromptTag, "true") {
		t.Fatalf("model tags = %v, want is_prompt", modelBody.Tags)
	}
	if versionBody.Source != "dummy-source" {
		t.Fatalf("version source = %q, want dummy-source", versionBody.Source)
	}
	if !containsTag(versionBody.Tags, promptIsPromptTag, "true") {
		t.Fatalf("version tags = %v, want is_prompt", versionBody.Tags)
	}
	if !containsTag(versionBody.Tags, promptTypeTag, "text") {
		t.Fatalf("version tags = %v, want prompt type text", versionBody.Tags)
	}
	if !containsTag(versionBody.Tags, promptTextTag, "Hello {{name}}") {
		t.Fatalf("version tags = %v, want prompt text", versionBody.Tags)
	}
}

func TestPromptsRegisterExistingNonPromptModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/2.0/mlflow/registered-models/create":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error_code":"RESOURCE_ALREADY_EXISTS","message":"already exists"}`)
		case "/api/2.0/mlflow/registered-models/get":
			// a model that is NOT a prompt (no is_prompt tag)
			_, _ = io.WriteString(w, `{"registered_model":{"name":"p","tags":[{"key":"other","value":"v"}]}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Prompts.Register(context.Background(), &RegisterPromptRequest{Name: "p", Template: "x"}); err == nil {
		t.Fatal("expected error for existing non-prompt model")
	}
}

func containsTag(tags []Tag, key, value string) bool {
	for _, t := range tags {
		if t.Key == key && t.Value == value {
			return true
		}
	}
	return false
}

func TestPromptsSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/registered-models/search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("filter"); got != "tag.mlflow.prompt.is_prompt = 'true'" {
			t.Errorf("filter = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"registered_models":[{"name":"p","description":"d"}]}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	prompts, err := c.Prompts.Search(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 1 || prompts[0].Name != "p" || prompts[0].Description != "d" {
		t.Fatalf("prompts = %+v", prompts)
	}
}

func TestPromptsLoadByNameAlias(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/registered-models/alias" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("alias"); got != "prod" {
			t.Errorf("alias = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model_version":{"name":"p","version":"1","tags":[{"key":"mlflow.prompt.text","value":"hi"}]}}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	text, err := c.Prompts.Load(context.Background(), "p@prod")
	if err != nil {
		t.Fatal(err)
	}
	if text != "hi" {
		t.Fatalf("text = %q, want hi", text)
	}
}
