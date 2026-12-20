# AGENTS.md — mlflow-go

Project context for AI coding agents working in this repository. Keep changes
consistent with what's described here; when this file and the code disagree,
trust the code and update this file.

## What this is

A Go client library for the MLflow tracking/registry REST API: one HTTP client,
typed request/response models, and error handling, shared by two consumers:

- **`github.com/manuelgilm/tubectl`** — a CLI (experiments, prompts via the
  model registry, traces).
- **`github.com/manuelgilm/mlflow-mcp-go`** — an MCP server (experiments, runs).

- **Module:** `github.com/manuelgilm/mlflow-go`
- **Go:** 1.26 (matches both consumers, which are on 1.26.3)
- **Branches:** `dev` (integration) → `main` (release)
- **License:** MIT

## Why it exists

Both consumers carry a private `internal/mlflow` client with duplicated types and
ad-hoc error handling. This library is that shared core, factored out. It is
**consumer-agnostic**: it knows nothing about CLI profile files or MCP tool
schemas.

## Working agreements

- **The library stays a plain HTTP client.** No CLI profile storage, no MCP
  tool/summarization logic in the core.
- **Small, reviewable changes; one step per turn.** Do not chain refactors
  "while you're in there".
- **Do not guess the MLflow REST API.** Verify request/response shapes against a
  running server or committed fixtures before writing types.
- **`context.Context` is the first argument** on every I/O call.

### Branching model

Every change (story) lands via a PR:

```
feature/MLF-xx ──PR──▶ dev ──PR (CI gate)──▶ main ──(release)──▶ vX.Y.Z
```

- **`dev` is the integration branch**; every story targets it.
- **`main` is the release branch**; reached only by a `dev → main` PR. Merging
  that PR cuts the release (`release.yml` reads `VERSION` and tags on push to
  `main`).
- **Version bumps land in `dev` first**, so the `dev → main` PR carries the new
  version.
- **No hotfix branches**: a fix is just another feature branch through `dev`.

## Scope

| In scope (v0.x) | Out of scope |
| --- | --- |
| The 9 endpoints below | Logging metrics/params/tags from the agent |
| Typed errors, no panics | Creating/deleting experiments, runs, models |
| Pagination (raw page + iterator) | Artifact upload/download |
| Basic + bearer + custom auth | Auth profile storage (CLI-owned) |
| `httptest` unit tests | Full MLflow REST surface (~40 endpoints) |

**Rule of thumb:** an endpoint earns its place only if one of the two consumers
needs it.

## Design rules

1. **Single root package with service accessors** — `c.Experiments`, `c.Runs`,
   `c.Registry`, `c.Traces`. No stutter (`mlflow.Experiment`, not
   `mlflow.Experiments.Experiment`).
2. **`internal/transport` stays private.** Consumers depend on behavior, not on
   request plumbing.
3. **Typed errors.** `*APIError{StatusCode, Code, Message}` plus `IsNotFound` and
   `IsStatus` helpers. Error bodies are never decoded into domain models.
4. **Pagination.** Return the raw page + `next_page_token` for callers that want
   bounded pages; provide a `PageIter` for callers that want everything.
   `runs/search` keeps the `HasMore` behavior `mlflow-mcp-go` relies on.
5. **Loose JSON.** Use `json.RawMessage` where MLflow is free-form (trace
   metadata, span attributes); typed structs for stable fields.
6. **Path/query escaping** for IDs and names (experiment/model names may contain
   characters that need escaping).
7. **Auth is pluggable.** Basic, bearer, and a custom `http.RoundTripper`/header
   func. No profile files in core.
8. **No logging by default**; optional `*slog.Logger`.
9. **Retries only for idempotent reads**, off by default; respect `http.Client`
   timeouts.
10. **Wrap errors with `%w`** so callers preserve context
    (`fmt.Errorf("fetching run %q: %w", id, err)`).

## Architecture

```
mlflow-go/
├── go.mod                    # module github.com/manuelgilm/mlflow-go
├── doc.go                    # package documentation
├── client.go                 # Client, New, service accessors, Ping
├── options.go                # functional options: URI, auth, HTTP client, headers
├── errors.go                 # *APIError, IsNotFound, IsStatus
├── pagination.go             # pagination helper (collect)
│
├── experiments.go            # c.Experiments
├── runs.go                   # c.Runs (incl. Raw)
├── registry.go               # c.Registry (models, versions, aliases)
├── prompts.go                # c.Prompts (prompt registry)
├── traces.go                 # c.Traces (v3 get + search)
│
├── types.go                  # shared primitives: Tag, Param, Metric
├── types_experiments.go
├── types_runs.go
├── types_registry.go
├── types_traces.go
│
├── internal/
│   └── transport/            # request build, JSON, query encoding, auth, retry
│
└── mlflowtest/               # httptest fake MLflow server + fixtures (for consumers)
```

```go
c, err := mlflow.New(
    mlflow.WithTrackingURI("http://localhost:5000"),
    mlflow.WithBasicAuth(user, pass),
    // or mlflow.WithBearerToken(token),
)

c.Ping(ctx)                                  // /health
c.Experiments.List(ctx, "ACTIVE_ONLY")
c.Experiments.IDByName(ctx, name)
c.Runs.Get(ctx, runID)
c.Runs.Raw(ctx, runID)                       // json.RawMessage passthrough
c.Runs.Search(ctx, mlflow.RunSearchRequest{...})
c.Registry.Model(ctx, name)
c.Registry.ModelByAlias(ctx, name, alias)
c.Registry.ModelVersion(ctx, name, version)
c.Registry.ModelVersions(ctx, mlflow.ModelVersionSearchRequest{Filter: ...})
c.Registry.SearchModels(ctx, mlflow.SearchModelsRequest{Filter: ...})
c.Registry.CreateModel(ctx, mlflow.CreateModelRequest{Name: ...})
c.Registry.CreateModelVersion(ctx, &mlflow.CreateModelVersionRequest{...})
c.Registry.SetModelVersionTag(ctx, name, version, key, value)
c.Registry.SetModelAlias(ctx, name, alias, version)
c.Prompts.Register(ctx, &mlflow.RegisterPromptRequest{Name: "...", Template: "..."})
c.Prompts.Search(ctx)
c.Prompts.Load(ctx, "name@alias")              // or "prompts:/name/version"
c.Traces.Get(ctx, traceID)                     // /api/3.0 .../traces/get
c.Traces.Search(ctx, &mlflow.TraceSearchRequest{Locations: ...})
c.Traces.LinkPrompts(ctx, traceID, versions)
```

## Interface contract

### Endpoints

| Endpoint | Method | Consumer | Notes |
| --- | --- | --- | --- |
| `/health` | GET | tubectl | returns `text/plain` `OK`, no auth |
| `/api/2.0/mlflow/experiments/search` | GET/POST | both | tubectl: GET `view_type`; MCP: POST JSON body |
| `/api/2.0/mlflow/runs/get` | GET | MCP | `?run_id=`, also raw passthrough |
| `/api/2.0/mlflow/runs/search` | POST | MCP | `{experiment_ids, filter, order_by, max_results, page_token}` |
| `/api/2.0/mlflow/registered-models/get` | GET | tubectl | `?name=` |
| `/api/2.0/mlflow/registered-models/search` | GET | prompt | `?filter=&max_results=&page_token=` |
| `/api/2.0/mlflow/registered-models/create` | POST | prompt | `{name, tags, description}` |
| `/api/2.0/mlflow/registered-models/alias` | GET/POST | tubectl/prompt | GET: `?name=&alias=`; POST: `{name, alias, version}` |
| `/api/2.0/mlflow/model-versions/get` | GET | prompt | `?name=&version=` |
| `/api/2.0/mlflow/model-versions/search` | GET | tubectl | `?filter=` (tag filter) |
| `/api/2.0/mlflow/model-versions/create` | POST | prompt | `{name, source, run_id, tags}` |
| `/api/2.0/mlflow/model-versions/set-tag` | POST | prompt | `{name, version, key, value}` |
| `/api/3.0/mlflow/traces/get` | GET | tubectl | `?trace_id=&allow_partial=true` |
| `/api/3.0/mlflow/traces/search` | POST | tubectl | `{locations, filter, max_results, order_by, page_token}` |
| `/api/2.0/mlflow/traces/link-prompts` | POST | prompt | `{trace_id, prompt_versions: [{name, version}]}` |

### Verified MLflow API facts (do not re-derive)

- `experiments/search` is POST with a JSON body; MLflow also accepts GET with a
  `view_type` query param (tubectl relies on the GET form).
- `runs/search` is POST; response is `{runs: [...], next_page_token}`.
- `runs/get` and the registry endpoints are GET with query params.
- The V3 traces search (`/api/3.0/mlflow/traces/search`) is a POST carrying a
  `locations` array (e.g. `{"type":"MLFLOW_EXPERIMENT","mlflow_experiment":{"experiment_id":"..."}}`),
  not a simple `experiment_ids` query; `trace_metadata` and `tags` serialize as
  JSON maps.
- Timestamps (`start_time`, `end_time`, `timestamp`, `timestamp_ms`) are
  **milliseconds since epoch**.
- `experiment_id` is a **string**, even though it looks numeric.
- `max_results` defaults to 1000; pagination uses `page_token`/`next_page_token`.
- Error bodies are `{"error_code": "...", "message": "..."}` — but not every
  endpoint returns JSON errors; handle plain-text bodies too.
- A **prompt is a registered model**: the model carries `mlflow.prompt.is_prompt`;
  each version carries `mlflow.prompt.is_prompt`, `_mlflow_prompt_type`
  (`text`/`chat`) and `mlflow.prompt.text` (MLflow's own tag constants).
- Prompt versions use source `dummy-source` — the only value
  `_validate_prompt_source` accepts; no run or artifact is needed.
- `link-prompts` `prompt_versions[].version` is a **string** on the wire (not an
  int); `trace_id` is the trace's request id (`tr-...`).

## Milestones

| # | Deliverable | Done when |
| --- | --- | --- |
| 1 | Core client + errors + Ping | Green against `httptest`; 404 → `*APIError` |
| 2 | Experiments + Runs | `mlflow-mcp-go` can swap in the library and stay green |
| 3 | Registry + Traces | `tubectl` can swap in the library and stay green |
| 4 | `mlflowtest` fake server | Both consumers' tests run without a live server |
| 5 | Release pipeline | Tag `vX.Y.Z` + GitHub release + `pkg.go.dev` resolves |

## Non-negotiables for agents

- No third-party dependencies without asking (stdlib-first).
- No abstraction before the second caller (no interfaces/generics/option structs
  until two consumers actually need them).
- No consumer-specific logic in the core (CLI profiles, MCP summaries).
- Do not silence errors (`_ = err`) or convert them to empty results.
- Do not write a README that claims more than the tests prove.
- `context.Context` first; never `panic` in a method that returns an error.
- Keep commits single-purpose.

## Dev loop

```bash
go build ./...
go vet ./...
test -z "$(gofmt -l .)"
go test ./... -race
golangci-lint run     # config in .golangci.yml
```

Unit tests must never need a live MLflow server. Anything requiring one goes
behind an env var (e.g. `MLFLOW_TRACKING_URI`) and is skipped otherwise.

Contract tests (`contract_test.go`) validate the client against a real MLflow
server. They skip unless `MLFLOW_TRACKING_URI` is set and expect the server to
be seeded by `scripts/seed_mlflow.py`:

```bash
# one-off local server (any MLflow 3.x install works)
mlflow server --backend-store-uri sqlite:///mlflow.db --port 5000 &
python scripts/seed_mlflow.py                        # MLFLOW_TRACKING_URI defaults to localhost:5000
MLFLOW_TRACKING_URI=http://localhost:5000 go test . -run TestContract
```

The `contract` job in `ci.yml` runs this automatically against a pinned
`ghcr.io/mlflow/mlflow:v3.18.0` Docker image.

## Repo hygiene

- Never commit compiled binaries, `*.db`, `.venv/`, or local configs.
- `VERSION` file holds the next release (no `v` prefix); tags are `v<VERSION>`.
- `CHANGELOG.md` follows conventional commits.
- License: MIT.

## Releasing

1. **Bump `VERSION` and update `CHANGELOG.md`** in a PR to `dev`: move the
   `[Unreleased]` entries under a new `[vX.Y.Z]` heading and add a comparison
   link.
2. Merge the `dev → main` PR. `release.yml` tags `v<VERSION>`, pushes it, and
   creates the GitHub release; `pkg.go.dev` indexes the tag automatically.
3. **Immediately after the release, bump `VERSION` again** (the next version) so
   the following `dev → main` PR does not no-op on an already-existing tag.

## Decisions (settled)

- **`name@alias` parsing and `PromptText()` live in the library** (both consumers
  touch prompts conceptually).
- **`experiments/search` exposes both GET (view_type) and POST**.
- **Per-method API-version prefixes** (`/api/2.0/mlflow/...`,
  `/api/3.0/mlflow/...`); no configurable base prefix in v1.
- **No retries in v1**; add when a caller needs them.
- **`mlflowconfig` is deferred** (env/profile resolution stays in tubectl for now).
- **Release tooling is Option A**: `VERSION` + `gh release create`, no
  goreleaser/release-please.

## Open questions

- Which MLflow version(s) to target for trace/span shapes (2.x vs 3.x).
- Whether `mlflowtest` stays a subpackage of this module or becomes its own module.
- Major-version policy: before any breaking `v2`, the module path must become
  `github.com/manuelgilm/mlflow-go/v2`.
