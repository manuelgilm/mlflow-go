# mlflow-go

A Go client for the [MLflow](https://mlflow.org) tracking and model registry
REST API. `mlflow-go` is stdlib-only, with typed request/response models and
error handling — no framework or heavy dependencies.

## Install

```sh
go get github.com/manuelgilm/mlflow-go
```

## Quick start

```go
package main

import (
	"context"
	"log"

	"github.com/manuelgilm/mlflow-go"
)

func main() {
	ctx := context.Background()

	c, err := mlflow.New(
		mlflow.WithTrackingURI("http://localhost:5000"),
		mlflow.WithBasicAuth("user", "pass"), // or mlflow.WithBearerToken(token)
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := c.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	experiments, err := c.Experiments.List(ctx, "ACTIVE_ONLY")
	if err != nil {
		log.Fatal(err)
	}
	_ = experiments
}
```

## Services

| Service | Methods |
| --- | --- |
| `Experiments` | `Search`, `List`, `IDByName` |
| `Runs` | `Get`, `Raw`, `Search` |
| `Registry` | `Model`, `ModelByAlias`, `ModelVersion`, `ModelVersions`, `SearchModels`, `CreateModel`, `CreateModelVersion`, `SetModelVersionTag`, `SetModelAlias` |
| `Prompts` | `Register`, `Search`, `Load` |
| `Traces` | `Get`, `Search`, `LinkPrompts` |

## Examples

Each service in brief; the snippets assume `ctx` and `c` from the quick start.
Full documentation is on
[pkg.go.dev](https://pkg.go.dev/github.com/manuelgilm/mlflow-go).

### Experiments

```go
experiments, err := c.Experiments.List(ctx, "ACTIVE_ONLY")
id, err := c.Experiments.IDByName(ctx, "my-experiment")
```

### Runs

```go
run, err := c.Runs.Get(ctx, "run-id")
runs, err := c.Runs.Search(ctx, mlflow.RunSearchRequest{
	ExperimentIDs: []string{"0"},
	MaxResults:    50,
})
```

### Registry

```go
model, err := c.Registry.Model(ctx, "my-model")
version, err := c.Registry.ModelByAlias(ctx, "my-model", "production")
```

### Prompts

```go
_, err := c.Prompts.Register(ctx, &mlflow.RegisterPromptRequest{
	Name:     "my-prompt",
	Template: "Summarize: {{text}}",
})
text, err := c.Prompts.Load(ctx, "my-prompt@production")
```

### Traces

```go
trace, err := c.Traces.Get(ctx, "tr-...")
resp, err := c.Traces.Search(ctx, &mlflow.TraceSearchRequest{
	Locations:  []mlflow.TraceLocation{{Type: "MLFLOW_EXPERIMENT", MlflowExperiment: mlflow.TraceLocationExperiment{ExperimentID: "0"}}},
	MaxResults: 50,
})
```

## Error handling

Errors are typed: `mlflow.APIError`, with `mlflow.IsNotFound`,
`mlflow.IsStatus`, and `mlflow.IsResourceAlreadyExists` helpers. Every call
takes a `context.Context` as its first argument.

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
