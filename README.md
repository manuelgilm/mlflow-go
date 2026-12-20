# mlflow-go

A Go client library for the [MLflow](https://mlflow.org) tracking and model
registry REST API.

`mlflow-go` is a stdlib-only HTTP client with typed request/response models and
error handling. It is shared by
[`tubectl`](https://github.com/manuelgilm/tubectl) (CLI) and
[`mlflow-mcp-go`](https://github.com/manuelgilm/mlflow-mcp-go) (MCP server).

## Install

```sh
go get github.com/manuelgilm/mlflow-go
```

## Quick start

```go
c, err := mlflow.New(
    mlflow.WithTrackingURI("http://localhost:5000"),
    mlflow.WithBasicAuth("user", "pass"), // or mlflow.WithBearerToken
)
if err != nil {
    return err
}

if err := c.Ping(ctx); err != nil {
    return err
}

exps, err := c.Experiments.List(ctx, "ACTIVE_ONLY")
runs, err := c.Runs.Search(ctx, mlflow.RunSearchRequest{
    ExperimentIDs: []string{"0"},
    MaxResults:    50,
})
text, err := c.Prompts.Load(ctx, "my-prompt@prod")
```

## Services

| Service | Methods |
| --- | --- |
| `Experiments` | `Search`, `List`, `IDByName` |
| `Runs` | `Get`, `Raw`, `Search` |
| `Registry` | `Model`, `ModelByAlias`, `ModelVersion`, `ModelVersions`, `SearchModels`, `CreateModel`, `CreateModelVersion`, `SetModelVersionTag`, `SetModelAlias` |
| `Prompts` | `Register`, `Search`, `Load`, `ParsePromptRef` |
| `Traces` | `Get`, `List`, `LinkPrompts` |

Errors are typed: `mlflow.APIError`, with `mlflow.IsNotFound` and
`mlflow.IsStatus` helpers. Every call takes a `context.Context` as its first
argument.

## Development

```sh
go test ./... -race
golangci-lint run
```

Contract tests validate the client against a real MLflow server. They skip
unless `MLFLOW_TRACKING_URI` is set and expect a seeded server:

```sh
mlflow server --backend-store-uri sqlite:///mlflow.db --port 5000 &
python scripts/seed_mlflow.py
MLFLOW_TRACKING_URI=http://localhost:5000 go test . -run TestContract
```

See [`AGENTS.md`](AGENTS.md) for scope, design rules, and the endpoint contract.

## License

[MIT](LICENSE)
