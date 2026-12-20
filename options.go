package mlflow

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// options is the unresolved client configuration; Option funcs mutate it.
type options struct {
	baseURL     string
	httpClient  *http.Client
	username    string
	password    string
	bearerToken string
	headers     http.Header
}

// Option configures a Client.
type Option func(*options) error

func defaultOptions() *options {
	return &options{
		baseURL:    "http://localhost:5000",
		httpClient: &http.Client{Timeout: 10 * time.Second},
		headers:    http.Header{},
	}
}

// WithTrackingURI sets the MLflow tracking server base URL. The scheme must be
// http or https; a trailing slash is removed.
func WithTrackingURI(raw string) Option {
	return func(o *options) error {
		u, err := url.Parse(raw)
		if err != nil {
			return fmt.Errorf("mlflow: invalid tracking URI %q: %w", raw, err)
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("mlflow: tracking URI must be http or https, got %q", raw)
		}
		if u.Host == "" {
			return fmt.Errorf("mlflow: tracking URI %q has no host", raw)
		}
		o.baseURL = strings.TrimRight(u.String(), "/")
		return nil
	}
}

// WithHTTPClient sets the underlying HTTP client used for requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(o *options) error {
		if hc == nil {
			return errors.New("mlflow: nil HTTP client")
		}
		o.httpClient = hc
		return nil
	}
}

// WithBasicAuth sets HTTP basic authentication. It is applied only when the
// username is non-empty.
func WithBasicAuth(username, password string) Option {
	return func(o *options) error {
		o.username = username
		o.password = password
		return nil
	}
}

// WithBearerToken sets a bearer token (for example a Databricks personal access
// token).
func WithBearerToken(token string) Option {
	return func(o *options) error {
		o.bearerToken = token
		return nil
	}
}

// WithHeader adds a header to every request.
func WithHeader(key, value string) Option {
	return func(o *options) error {
		if o.headers == nil {
			o.headers = http.Header{}
		}
		o.headers.Set(key, value)
		return nil
	}
}
