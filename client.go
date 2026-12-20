package mlflow

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/manuelgilm/mlflow-go/internal/transport"
)

// Client is an MLflow tracking and model registry REST client.
type Client struct {
	cfg         transport.Config
	Experiments *Experiments
	Runs        *Runs
	Registry    *Registry
	Traces      *Traces
	Prompts     *Prompts
}

// New constructs an MLflow Client from the given options.
func New(opts ...Option) (*Client, error) {
	o := defaultOptions()
	for _, opt := range opts {
		if err := opt(o); err != nil {
			return nil, err
		}
	}
	c := &Client{
		cfg: transport.Config{
			BaseURL:     o.baseURL,
			HTTPClient:  o.httpClient,
			Username:    o.username,
			Password:    o.password,
			BearerToken: o.bearerToken,
			Headers:     o.headers,
		},
	}
	c.Experiments = &Experiments{c: c}
	c.Runs = &Runs{c: c}
	c.Registry = &Registry{c: c}
	c.Traces = &Traces{c: c}
	c.Prompts = &Prompts{c: c}
	return c, nil
}

// do executes one JSON request and decodes a 2xx response into out. Non-2xx
// responses become *APIError.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	err := transport.Do(ctx, &c.cfg, method, path, query, body, out)
	var httpErr *transport.HTTPError
	if errors.As(err, &httpErr) {
		return apiErrorFromBody(httpErr.StatusCode, httpErr.Body)
	}
	return err
}

// Ping verifies the tracking server is reachable. MLflow's /health endpoint
// returns "OK" with status 200 and requires no authentication.
func (c *Client) Ping(ctx context.Context) error {
	u := strings.TrimRight(c.cfg.BaseURL, "/") + "/health"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return fmt.Errorf("mlflow: build health request: %w", err)
	}
	client := c.cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("mlflow: ping: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 128))
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "OK") {
		return fmt.Errorf("mlflow: server unhealthy (status %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}
