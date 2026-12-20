// Package mlflowtest provides an in-process fake MLflow tracking server for
// consumer tests. It serves default JSON fixtures for every endpoint the
// library implements, and lets a test override handlers or inject failures.
package mlflowtest

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Server is a fake MLflow tracking server backed by httptest.
type Server struct {
	mu       sync.Mutex
	handlers map[string]http.HandlerFunc
	srv      *httptest.Server
}

// New starts a fake MLflow server serving default fixtures for every
// implemented endpoint. The server is closed when the test ends.
func New(t *testing.T) *Server {
	s := &Server{handlers: defaultHandlers()}
	s.srv = httptest.NewServer(s)
	t.Cleanup(s.srv.Close)
	return s
}

// URL returns the fake server's base URL, suitable for mlflow.WithTrackingURI.
func (s *Server) URL() string {
	return s.srv.URL
}

// ServeHTTP dispatches to the handler registered for the request path, or 404.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	h, ok := s.handlers[r.URL.Path]
	s.mu.Unlock()
	if ok {
		h(w, r)
		return
	}
	http.NotFound(w, r)
}

// Handle registers a handler for a path, overriding the default fixture. Paths
// are matched exactly (e.g. "/api/2.0/mlflow/runs/get").
func (s *Server) Handle(path string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[path] = h
}

// Fail makes an endpoint return a non-2xx response with the given body.
func (s *Server) Fail(path string, status int, body string) {
	s.Handle(path, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func defaultHandlers() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"/health": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("OK"))
		},
		"/api/2.0/mlflow/experiments/search": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"experiments":[{"experiment_id":"0","name":"Default","lifecycle_stage":"active"}],"next_page_token":""}`)
		},
		"/api/2.0/mlflow/runs/get": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"run":{"info":{"run_id":"run-1","experiment_id":"0","status":"FINISHED","lifecycle_stage":"active"},"data":{"metrics":[],"params":[],"tags":[]}}}`)
		},
		"/api/2.0/mlflow/runs/search": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"runs":[{"info":{"run_id":"run-1"}}],"next_page_token":""}`)
		},
		"/api/2.0/mlflow/registered-models/get": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"registered_model":{"name":"model","latest_versions":[]}}`)
		},
		"/api/2.0/mlflow/registered-models/alias": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"model_version":{"name":"model","version":"1"}}`)
		},
		"/api/2.0/mlflow/model-versions/search": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"model_versions":[]}`)
		},
		"/api/3.0/mlflow/traces/get": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"trace":{"trace_info":{"trace_id":"tr-1"},"spans":[]}}`)
		},
		"/api/3.0/mlflow/traces/search": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"traces":[]}`)
		},
	}
}
