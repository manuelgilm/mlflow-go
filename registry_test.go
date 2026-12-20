package mlflow

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegistryModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/2.0/mlflow/registered-models/get" {
			t.Errorf("method=%q path=%q", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("name"); got != "my-model" {
			t.Errorf("name=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"registered_model":{"name":"my-model","latest_versions":[{"version":"1","tags":[{"key":"mlflow.prompt.text","value":"hello"}]}]}}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	m, err := c.Registry.Model(context.Background(), "my-model")
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "my-model" {
		t.Fatalf("Name = %q", m.Name)
	}
	if m.PromptText() != "hello" {
		t.Fatalf("PromptText = %q, want hello", m.PromptText())
	}
}

func TestRegistryModelByAlias(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/registered-models/alias" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("alias"); got != "prod" {
			t.Errorf("alias=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model_version":{"name":"my-model","version":"3","current_stage":"Production"}}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	mv, err := c.Registry.ModelByAlias(context.Background(), "my-model", "prod")
	if err != nil {
		t.Fatal(err)
	}
	if mv.Version != "3" || mv.CurrentStage != "Production" {
		t.Fatalf("mv = %+v", mv)
	}
}

func TestRegistryModelVersions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/model-versions/search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("filter"); got != `tag.mlflow.prompt.is_prompt = "true"` {
			t.Errorf("filter=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model_versions":[{"name":"m","version":"1"}],"next_page_token":"tok"}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.Registry.ModelVersions(context.Background(), ModelVersionSearchRequest{Filter: `tag.mlflow.prompt.is_prompt = "true"`})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.ModelVersions) != 1 || resp.ModelVersions[0].Name != "m" || resp.NextPageToken != "tok" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestSplitPromptRef(t *testing.T) {
	tests := []struct {
		ref       string
		wantName  string
		wantAlias string
	}{
		{"name", "name", ""},
		{"name@alias", "name", "alias"},
		{"name@", "name", ""},
		{"name@a@b", "name@a", "b"},
	}
	for _, tt := range tests {
		name, alias := SplitPromptRef(tt.ref)
		if name != tt.wantName || alias != tt.wantAlias {
			t.Errorf("SplitPromptRef(%q) = (%q, %q), want (%q, %q)", tt.ref, name, alias, tt.wantName, tt.wantAlias)
		}
	}
}

func TestPromptText(t *testing.T) {
	mv := ModelVersion{Tags: []Tag{{Key: "mlflow.prompt.text", Value: "hi"}}}
	if mv.PromptText() != "hi" {
		t.Fatalf("ModelVersion.PromptText = %q", mv.PromptText())
	}

	empty := ModelVersion{}
	if empty.PromptText() != "" {
		t.Fatalf("empty PromptText = %q", empty.PromptText())
	}

	rm := RegisteredModel{LatestVersions: []ModelVersion{mv}}
	if rm.PromptText() != "hi" {
		t.Fatalf("RegisteredModel.PromptText = %q", rm.PromptText())
	}

	emptyRM := RegisteredModel{}
	if emptyRM.PromptText() != "" {
		t.Fatalf("empty RegisteredModel.PromptText = %q", emptyRM.PromptText())
	}
}
