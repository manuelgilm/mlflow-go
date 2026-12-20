package mlflow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegistryCreateModel(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody CreateModelRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"registered_model":{"name":"m"}}`)
	}))
	defer srv.Close()

	c, _ := New(WithTrackingURI(srv.URL))
	m, err := c.Registry.CreateModel(context.Background(), CreateModelRequest{Name: "m", Tags: []Tag{{Key: "k", Value: "v"}}})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/2.0/mlflow/registered-models/create" {
		t.Fatalf("method=%q path=%q", gotMethod, gotPath)
	}
	if gotBody.Name != "m" || len(gotBody.Tags) != 1 || m.Name != "m" {
		t.Fatalf("body=%+v model=%+v", gotBody, m)
	}
}

func TestRegistryCreateModelVersion(t *testing.T) {
	var gotBody CreateModelVersionRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/model-versions/create" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model_version":{"name":"m","version":"2"}}`)
	}))
	defer srv.Close()

	c, _ := New(WithTrackingURI(srv.URL))
	mv, err := c.Registry.CreateModelVersion(context.Background(), &CreateModelVersionRequest{Name: "m", Source: "runs:/abc/model"})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody.Name != "m" || gotBody.Source != "runs:/abc/model" || mv.Version != "2" {
		t.Fatalf("body=%+v mv=%+v", gotBody, mv)
	}
}

func TestRegistrySetModelVersionTag(t *testing.T) {
	var gotBody map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, _ := New(WithTrackingURI(srv.URL))
	if err := c.Registry.SetModelVersionTag(context.Background(), "m", "1", "k", "v"); err != nil {
		t.Fatal(err)
	}
	if gotBody["name"] != "m" || gotBody["version"] != "1" || gotBody["key"] != "k" || gotBody["value"] != "v" {
		t.Fatalf("body = %+v", gotBody)
	}
}

func TestRegistrySetModelAlias(t *testing.T) {
	var gotBody map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/registered-models/alias" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, _ := New(WithTrackingURI(srv.URL))
	if err := c.Registry.SetModelAlias(context.Background(), "m", "prod", "2"); err != nil {
		t.Fatal(err)
	}
	if gotBody["name"] != "m" || gotBody["alias"] != "prod" || gotBody["version"] != "2" {
		t.Fatalf("body = %+v", gotBody)
	}
}

func TestRegistrySearchModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/registered-models/search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("filter"); got != "tag.x = 'true'" {
			t.Errorf("filter = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"registered_models":[{"name":"m","description":"d"}],"next_page_token":"tok"}`)
	}))
	defer srv.Close()

	c, _ := New(WithTrackingURI(srv.URL))
	resp, err := c.Registry.SearchModels(context.Background(), SearchModelsRequest{Filter: "tag.x = 'true'"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.RegisteredModels) != 1 || resp.RegisteredModels[0].Description != "d" || resp.NextPageToken != "tok" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestRegistryModelVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/model-versions/get" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("version"); got != "3" {
			t.Errorf("version = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model_version":{"name":"m","version":"3"}}`)
	}))
	defer srv.Close()

	c, _ := New(WithTrackingURI(srv.URL))
	mv, err := c.Registry.ModelVersion(context.Background(), "m", "3")
	if err != nil {
		t.Fatal(err)
	}
	if mv.Version != "3" {
		t.Fatalf("mv = %+v", mv)
	}
}
