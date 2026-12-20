package mlflow

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Runs provides access to the run endpoints.
type Runs struct {
	c *Client
}

// maxPageSize is the largest page every MLflow server must accept.
const maxPageSize = 1000

// Get returns a single run by ID.
func (s *Runs) Get(ctx context.Context, runID string) (*Run, error) {
	var out struct {
		Run Run `json:"run"`
	}
	if err := s.c.do(ctx, http.MethodGet, "/api/2.0/mlflow/runs/get", url.Values{"run_id": {runID}}, nil, &out); err != nil {
		return nil, err
	}
	return &out.Run, nil
}

// Raw returns the full, unshaped runs/get response for a run, exactly as MLflow
// returned it.
func (s *Runs) Raw(ctx context.Context, runID string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := s.c.do(ctx, http.MethodGet, "/api/2.0/mlflow/runs/get", url.Values{"run_id": {runID}}, nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// searchRunsBody is the wire shape of runs/search.
type searchRunsBody struct {
	ExperimentIDs []string `json:"experiment_ids"`
	Filter        string   `json:"filter,omitempty"`
	OrderBy       []string `json:"order_by,omitempty"`
	MaxResults    int      `json:"max_results,omitempty"`
	PageToken     string   `json:"page_token,omitempty"`
}

// Search returns up to req.MaxResults matching runs, following page tokens
// until it has that many or the server runs out. HasMore reports that more
// runs matched than were returned.
func (s *Runs) Search(ctx context.Context, req RunSearchRequest) (*RunSearchResponse, error) {
	want := req.MaxResults
	if want <= 0 {
		want = maxPageSize
	}

	var runs []Run
	token := ""
	hasMore := false

	for {
		pageSize := want - len(runs)
		if pageSize > maxPageSize {
			pageSize = maxPageSize
		}

		var page struct {
			Runs          []Run  `json:"runs"`
			NextPageToken string `json:"next_page_token"`
		}
		body := searchRunsBody{
			ExperimentIDs: req.ExperimentIDs,
			Filter:        req.Filter,
			OrderBy:       req.OrderBy,
			MaxResults:    pageSize,
			PageToken:     token,
		}
		if err := s.c.do(ctx, http.MethodPost, "/api/2.0/mlflow/runs/search", nil, body, &page); err != nil {
			return nil, err
		}
		runs = append(runs, page.Runs...)

		token = page.NextPageToken
		if token == "" {
			break
		}
		if len(page.Runs) == 0 {
			hasMore = true
			break
		}
		if len(runs) >= want {
			hasMore = true
			break
		}
	}

	if len(runs) > want {
		runs = runs[:want]
	}
	return &RunSearchResponse{Runs: runs, HasMore: hasMore}, nil
}
