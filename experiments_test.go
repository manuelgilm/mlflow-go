package mlflow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExperimentsSearch(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody ExperimentSearchRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"experiments":[{"experiment_id":"1","name":"exp1","lifecycle_stage":"active"}],"next_page_token":"tok"}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.Experiments.Search(context.Background(), ExperimentSearchRequest{ViewType: "ACTIVE_ONLY", MaxResults: 10})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/2.0/mlflow/experiments/search" {
		t.Fatalf("method=%q path=%q", gotMethod, gotPath)
	}
	if gotBody.ViewType != "ACTIVE_ONLY" || gotBody.MaxResults != 10 {
		t.Fatalf("body = %+v", gotBody)
	}
	if len(resp.Experiments) != 1 || resp.Experiments[0].Name != "exp1" || resp.NextPageToken != "tok" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestExperimentsList(t *testing.T) {
	page := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q", r.Method)
		}
		if got := r.URL.Query().Get("view_type"); got != "ACTIVE_ONLY" {
			t.Errorf("view_type = %q", got)
		}
		if got := r.URL.Query().Get("max_results"); got != "1000" {
			t.Errorf("max_results = %q, want 1000", got)
		}
		page++
		w.Header().Set("Content-Type", "application/json")
		if page == 1 {
			_, _ = io.WriteString(w, `{"experiments":[{"experiment_id":"1","name":"a"}],"next_page_token":"p2"}`)
			return
		}
		_, _ = io.WriteString(w, `{"experiments":[{"experiment_id":"2","name":"b"}],"next_page_token":""}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	exps, err := c.Experiments.List(context.Background(), "ACTIVE_ONLY")
	if err != nil {
		t.Fatal(err)
	}
	if len(exps) != 2 || exps[0].ExperimentID != "1" || exps[1].ExperimentID != "2" {
		t.Fatalf("exps = %+v", exps)
	}
}

func TestExperimentsIDByName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"experiments":[{"experiment_id":"7","name":"my-exp"}]}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	id, err := c.Experiments.IDByName(context.Background(), "my-exp")
	if err != nil {
		t.Fatal(err)
	}
	if id != "7" {
		t.Fatalf("id = %q, want 7", id)
	}

	id, err = c.Experiments.IDByName(context.Background(), "missing")
	if err != nil {
		t.Fatal(err)
	}
	if id != "" {
		t.Fatalf("id = %q, want empty", id)
	}
}
