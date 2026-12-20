package mlflow

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Experiments provides access to the experiment endpoints.
type Experiments struct {
	c *Client
}

// Search lists experiments using the canonical POST form. It returns a single
// page; use List to fetch all pages.
func (s *Experiments) Search(ctx context.Context, req ExperimentSearchRequest) (*ExperimentSearchResponse, error) {
	var out ExperimentSearchResponse
	if err := s.c.do(ctx, http.MethodPost, "/api/2.0/mlflow/experiments/search", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns every experiment matching viewType (the GET form, e.g.
// "ACTIVE_ONLY"), following page tokens until exhausted.
func (s *Experiments) List(ctx context.Context, viewType string) ([]Experiment, error) {
	return collect(ctx, func(ctx context.Context, token string) ([]Experiment, string, error) {
		q := url.Values{}
		q.Set("view_type", viewType)
		q.Set("max_results", strconv.Itoa(maxPageSize))
		if token != "" {
			q.Set("page_token", token)
		}
		var out ExperimentSearchResponse
		if err := s.c.do(ctx, http.MethodGet, "/api/2.0/mlflow/experiments/search", q, nil, &out); err != nil {
			return nil, "", err
		}
		return out.Experiments, out.NextPageToken, nil
	})
}

// IDByName resolves an experiment name to its ID, returning "" when no active
// experiment with that name exists.
func (s *Experiments) IDByName(ctx context.Context, name string) (string, error) {
	experiments, err := s.List(ctx, "ACTIVE_ONLY")
	if err != nil {
		return "", err
	}
	for _, e := range experiments {
		if e.Name == name {
			return e.ExperimentID, nil
		}
	}
	return "", nil
}
