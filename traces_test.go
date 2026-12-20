package mlflow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTracesGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/3.0/mlflow/traces/get" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("trace_id"); got != "tr-1" {
			t.Errorf("trace_id=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"trace":{"trace_info":{"trace_id":"tr-1","experiment_id":"0"},"spans":[{"name":"s","span_id":"s1"}]}}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	tr, err := c.Traces.Get(context.Background(), "tr-1")
	if err != nil {
		t.Fatal(err)
	}
	if tr.TraceInfo.TraceID != "tr-1" || len(tr.Spans) != 1 || tr.Spans[0].SpanID != "s1" {
		t.Fatalf("trace = %+v", tr)
	}
}

func TestTracesGetDecodesSpanStatusAndAttributes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"trace":{"trace_info":{"trace_id":"tr-1"},"spans":[
			{"name":"s","span_id":"c2k=","status":{"code":"STATUS_CODE_OK"},
			 "attributes":[{"key":"k","value":{"string_value":"v"}},
			               {"key":"n","value":{"int_value":7}}]}
		]}}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	tr, err := c.Traces.Get(context.Background(), "tr-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Spans) != 1 {
		t.Fatalf("spans = %d, want 1", len(tr.Spans))
	}
	s := tr.Spans[0]
	if s.Status == nil || s.Status.Code != "STATUS_CODE_OK" {
		t.Fatalf("status = %+v, want STATUS_CODE_OK", s.Status)
	}
	if len(s.Attributes) != 2 {
		t.Fatalf("attributes = %d, want 2", len(s.Attributes))
	}
	if got := s.Attributes[0].Value.String(); got != "v" {
		t.Fatalf("string attr = %q, want v", got)
	}
	if got := s.Attributes[1].Value.String(); got != "7" {
		t.Fatalf("int attr = %q, want 7", got)
	}
}

func TestTracesGetNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"trace":{"trace_info":{},"spans":[]}}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Traces.Get(context.Background(), "missing"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestTracesSearch(t *testing.T) {
	var gotBody TraceSearchRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/3.0/mlflow/traces/search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"traces":[{"trace_id":"tr-1"}],"next_page_token":"tok"}`)
	}))
	defer srv.Close()

	c, err := New(WithTrackingURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.Traces.Search(context.Background(), &TraceSearchRequest{
		Locations:  []TraceLocation{{Type: "MLFLOW_EXPERIMENT", MlflowExperiment: TraceLocationExperiment{ExperimentID: "0"}}},
		MaxResults: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(gotBody.Locations) != 1 || gotBody.Locations[0].MlflowExperiment.ExperimentID != "0" {
		t.Fatalf("body = %+v", gotBody)
	}
	if len(resp.Traces) != 1 || resp.Traces[0].TraceID != "tr-1" || resp.NextPageToken != "tok" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestSpanValueString(t *testing.T) {
	str := "hello"
	i := int64(42)
	d := 3.14
	b := true

	tests := []struct {
		v    SpanValue
		want string
	}{
		{SpanValue{StringValue: &str}, "hello"},
		{SpanValue{IntValue: &i}, "42"},
		{SpanValue{DoubleValue: &d}, "3.14"},
		{SpanValue{BoolValue: &b}, "true"},
		{SpanValue{ArrayValue: &SpanArrayValue{Values: []SpanValue{{StringValue: &str}, {IntValue: &i}}}}, "[hello, 42]"},
		{SpanValue{}, ""},
	}
	for _, tt := range tests {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("SpanValue.String() = %q, want %q", got, tt.want)
		}
	}
}

func TestTracesLinkPrompts(t *testing.T) {
	var gotBody struct {
		TraceID        string             `json:"trace_id"`
		PromptVersions []PromptVersionRef `json:"prompt_versions"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/2.0/mlflow/traces/link-prompts" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, _ := New(WithTrackingURI(srv.URL))
	err := c.Traces.LinkPrompts(context.Background(), "tr-1", []PromptVersionRef{{Name: "p", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody.TraceID != "tr-1" || len(gotBody.PromptVersions) != 1 || gotBody.PromptVersions[0].Version != "1" {
		t.Fatalf("body = %+v", gotBody)
	}
}
