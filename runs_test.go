package mlflow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunsGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/2.0/mlflow/runs/get" {
			t.Errorf("method=%q path=%q", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("run_id"); got != "abc" {
			t.Errorf("run_id=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"run":{"info":{"run_id":"abc","experiment_id":"0"},"data":{"metrics":[],"params":[],"tags":[]}}}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	run, err := c.Runs.Get(context.Background(), "abc")
	if err != nil {
		t.Fatal(err)
	}
	if run.Info.RunID != "abc" || run.Info.ExperimentID != "0" {
		t.Fatalf("run = %+v", run)
	}
}

func TestRunsRaw(t *testing.T) {
	const raw = `{"run":{"info":{"run_id":"abc"}}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, raw)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.Runs.Raw(context.Background(), "abc")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != raw {
		t.Fatalf("raw = %s, want %s", got, raw)
	}
}

func TestRunsSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b searchRunsBody
		_ = json.NewDecoder(r.Body).Decode(&b)
		w.Header().Set("Content-Type", "application/json")
		if b.PageToken == "" {
			_, _ = io.WriteString(w, `{"runs":[{"info":{"run_id":"r1"}}],"next_page_token":"p2"}`)
			return
		}
		_, _ = io.WriteString(w, `{"runs":[{"info":{"run_id":"r2"}}],"next_page_token":""}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.Runs.Search(context.Background(), RunSearchRequest{ExperimentIDs: []string{"0"}, MaxResults: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Runs) != 2 || resp.Runs[0].Info.RunID != "r1" || resp.Runs[1].Info.RunID != "r2" {
		t.Fatalf("runs = %+v", resp.Runs)
	}
	if resp.HasMore {
		t.Fatal("HasMore should be false when exhausted")
	}
}

func TestRunsSearchHasMore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b searchRunsBody
		_ = json.NewDecoder(r.Body).Decode(&b)
		w.Header().Set("Content-Type", "application/json")
		if b.PageToken == "" {
			_, _ = io.WriteString(w, `{"runs":[{"info":{"run_id":"r1"}}],"next_page_token":"p2"}`)
			return
		}
		_, _ = io.WriteString(w, `{"runs":[{"info":{"run_id":"r2"}}],"next_page_token":""}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.Runs.Search(context.Background(), RunSearchRequest{MaxResults: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Runs) != 1 || resp.Runs[0].Info.RunID != "r1" || !resp.HasMore {
		t.Fatalf("runs=%+v hasMore=%v", resp.Runs, resp.HasMore)
	}
}
