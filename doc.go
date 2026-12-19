// Package mlflow is a Go client library for the MLflow tracking and model
// registry REST API.
//
// It provides a single Client with typed request/response models and error
// handling, shared by the tubectl CLI and the mlflow-mcp-go MCP server. The
// client is consumer-agnostic: it is a plain HTTP client with no knowledge of
// CLI profile files or MCP tool schemas.
//
// See AGENTS.md for scope, design rules, and the endpoint contract.
package mlflow
