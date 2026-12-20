package mlflow

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Registry provides access to the model registry endpoints.
type Registry struct {
	c *Client
}

// Model returns a registered model by name.
func (s *Registry) Model(ctx context.Context, name string) (*RegisteredModel, error) {
	var out struct {
		RegisteredModel RegisteredModel `json:"registered_model"`
	}
	if err := s.c.do(ctx, http.MethodGet, "/api/2.0/mlflow/registered-models/get", url.Values{"name": {name}}, nil, &out); err != nil {
		return nil, err
	}
	return &out.RegisteredModel, nil
}

// ModelByAlias returns the model version an alias points to.
func (s *Registry) ModelByAlias(ctx context.Context, name, alias string) (*ModelVersion, error) {
	var out struct {
		ModelVersion ModelVersion `json:"model_version"`
	}
	q := url.Values{"name": {name}, "alias": {alias}}
	if err := s.c.do(ctx, http.MethodGet, "/api/2.0/mlflow/registered-models/alias", q, nil, &out); err != nil {
		return nil, err
	}
	return &out.ModelVersion, nil
}

// ModelVersions searches model versions, returning a single page.
func (s *Registry) ModelVersions(ctx context.Context, req ModelVersionSearchRequest) (*ModelVersionSearchResponse, error) {
	q := url.Values{}
	if req.Filter != "" {
		q.Set("filter", req.Filter)
	}
	if req.MaxResults > 0 {
		q.Set("max_results", strconv.Itoa(req.MaxResults))
	}
	for _, o := range req.OrderBy {
		q.Add("order_by", o)
	}
	if req.PageToken != "" {
		q.Set("page_token", req.PageToken)
	}

	var out ModelVersionSearchResponse
	if err := s.c.do(ctx, http.MethodGet, "/api/2.0/mlflow/model-versions/search", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SplitPromptRef splits an MLflow-style "name@alias" prompt reference on the
// last '@'. An empty alias part ("name@") is treated as no alias.
func SplitPromptRef(ref string) (name, alias string) {
	idx := strings.LastIndex(ref, "@")
	if idx < 0 {
		return ref, ""
	}
	return ref[:idx], ref[idx+1:]
}
