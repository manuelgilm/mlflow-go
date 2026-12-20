package mlflow

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Traces provides access to the trace endpoints.
type Traces struct {
	c *Client
}

// Get fetches a single trace (info + spans) by its request id (e.g. "tr-...").
// It uses the V3 trace API because that endpoint returns full span data plus
// request/response previews and tags.
func (s *Traces) Get(ctx context.Context, traceID string) (*Trace, error) {
	q := url.Values{"trace_id": {traceID}, "allow_partial": {"true"}}
	var out struct {
		Trace Trace `json:"trace"`
	}
	if err := s.c.do(ctx, http.MethodGet, "/api/3.0/mlflow/traces/get", q, nil, &out); err != nil {
		return nil, err
	}
	if out.Trace.TraceInfo.TraceID == "" {
		return nil, fmt.Errorf("mlflow: trace %q not found", traceID)
	}
	return &out.Trace, nil
}

// LinkPrompts associates prompt versions with a trace, so a consumer can
// record "this run used prompt X".
func (s *Traces) LinkPrompts(ctx context.Context, traceID string, versions []PromptVersionRef) error {
	body := struct {
		TraceID        string             `json:"trace_id"`
		PromptVersions []PromptVersionRef `json:"prompt_versions"`
	}{TraceID: traceID, PromptVersions: versions}
	return s.c.do(ctx, http.MethodPost, "/api/2.0/mlflow/traces/link-prompts", nil, body, nil)
}

// List returns trace info records for the given experiment IDs, most recent
// first, up to req.MaxResults. It uses the legacy V2 search API.
func (s *Traces) List(ctx context.Context, req TraceListRequest) ([]TraceListItem, error) {
	ids := req.ExperimentIDs
	if len(ids) == 0 {
		ids = []string{"0"}
	}
	maxResults := req.MaxResults
	if maxResults <= 0 {
		maxResults = 20
	}
	if maxResults > 500 {
		maxResults = 500
	}

	q := url.Values{}
	for _, id := range ids {
		q.Add("experiment_ids", id)
	}
	q.Set("max_results", strconv.Itoa(maxResults))
	q.Add("order_by", "timestamp_ms DESC")

	var out struct {
		Traces []TraceListItem `json:"traces"`
	}
	if err := s.c.do(ctx, http.MethodGet, "/api/2.0/mlflow/traces", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Traces, nil
}
