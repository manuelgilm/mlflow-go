# mlflow-go — Stories

**Source**: `AGENTS.md` (scope, design rules, endpoint contract)
**Date**: 2026-12-19

## How to use this file

* One card = one `###` heading. Copy **title** → card name, the text under it →
  description, `- [ ]` lines → checklist.
* **Lists (columns)**: `Backlog` → `Ready` → `In Progress` → `Review` → `Done`.
  Put every card in Backlog; move the cards in [Suggested first sprint](#suggested-first-sprint)
  to Ready.
* **Labels**: epic (`E0-Setup` … `E5-Release`), plus `security`, `spike`,
  `blocked`, `later` (post-v1).
* **Size**: S ≤ 0.5 day, M ≈ 1 day, L ≈ 2 days. Anything bigger was split.
* **Dep**: cards that must be Done first. **Plan**: the section of `AGENTS.md`
  the card implements.
* Card IDs (`MLF-nn`) are stable; use them in branch names and PR titles
  (`MLF-07-errors`).

### Card template

Every card below follows the same shape: **Why** (the reason it exists), **Work**
(what to do), **Decisions** (only if the implementer must choose something),
**Acceptance** (checklist), then the metadata line.

### Definition of Done (applies to every card)

- [ ] Code follows `AGENTS.md` (single root package + service accessors, typed
      `*APIError`, `context.Context` first, errors wrapped with `%w`, no consumer
      logic in core)
- [ ] Tests written (`httptest` only, no live MLflow); `go test ./... -race`,
      `go vet ./...`, `gofmt -l .` and `golangci-lint run` green
- [ ] No secrets in logs or error messages
- [ ] `AGENTS.md`/endpoint table updated if behavior changed
- [ ] PR reviewed and merged to `dev` (releases reach `main` only via a `dev → main` PR)

---

# Epic E0 — Setup

**Goal**: a module that builds, lints, tests and documents itself — the ground
every later card builds on.
**Exit criteria**: `go build ./...`, `go test ./... -race` and
`golangci-lint run` all green; `AGENTS.md` exists and reflects the code.

### MLF-01 · Module scaffold
**Why**: everything depends on a valid module and package identity. Empty repo
today (no `go.mod`).
**Work**
- `go mod init github.com/manuelgilm/mlflow-go`.
- Set `go 1.26` (matches both consumers, which are on 1.26.3).
- Add `doc.go` with package documentation (what the package is, the `Client` API
  sketch, and a link to `AGENTS.md`).
- Add a minimal `Client` struct and `New` placeholder so `go build` succeeds
  (real options/transport land in MLF-05/06).
**Acceptance**
- [ ] `go.mod` has module `github.com/manuelgilm/mlflow-go` and `go 1.26`
- [ ] `go build ./...` succeeds
- [ ] `go doc .` renders the package doc
**Size** S · **Labels** E0-Setup · **Plan** AGENTS.md §Architecture

### MLF-02 · AGENTS.md
**Why**: the working context file agents (and reviewers) rely on. Written first
so every later card is reviewed against it.
**Work**
- Author `AGENTS.md` from the scope, design rules, endpoint contract and
  non-negotiables (the sections already drafted).
- Keep it accurate: if a rule can't be stated truthfully yet, mark it
  "not yet implemented".
**Acceptance**
- [ ] Every design rule in `AGENTS.md` corresponds to real (or planned) code
- [ ] The endpoint table matches the 9 verified endpoints
- [ ] The "verified MLflow API facts" section is fact-checked against fixtures
**Size** S · **Labels** E0-Setup · **Plan** AGENTS.md

### MLF-03 · CI workflow
**Why**: red CI on a bad PR before it reaches review.
**Work**
- Add `.github/workflows/ci.yml` mirroring `mlflow-mcp-go`'s: trigger on `pull_request`
  and `push` to both `dev` and `main`; `actions/setup-go@v5` with `go-version-file: go.mod`;
  then `go build ./...`, `go vet ./...`, `test -z "$(gofmt -l .)"`, `go test ./... -race`.
- The `dev → main` release PR runs this same CI as its merge gate.
**Acceptance**
- [ ] CI runs on PRs and pushes to both `dev` and `main`
- [ ] A deliberately failing test fails CI; a green branch passes
**Size** S · **Labels** E0-Setup · **Plan** AGENTS.md §Dev loop

### MLF-04 · Repo hygiene
**Why**: consistent lint and ignore rules, and a license, before real code lands.
**Work**
- Add `.golangci.yml` (v2 config; enable the linters `sudops-service` uses:
  `errcheck`, `govet`, `staticcheck`, `unused`, `revive`, `gocritic`, `misspell`,
  `errorlint`, `bodyclose`, `unparam`; `gofmt`+`goimports` formatters).
- Add `.gitignore` (`.vscode/`, `.idea/`, `coverage.out`, `*.test`, `dist/`,
  `*.db`, `.env`).
- Add `LICENSE` (MIT).
**Acceptance**
- [ ] `golangci-lint run` exits clean on the scaffold
- [ ] `.gitignore` excludes build/test artifacts
- [ ] `LICENSE` is MIT
**Size** S · **Labels** E0-Setup · **Plan** AGENTS.md §Repo hygiene

---

# Epic E1 — Core client

**Goal**: a working client with options, transport, typed errors and pagination.
**Exit criteria**: `New` + `Ping` green against `httptest`; a 404 maps to
`*APIError`; pagination helper unit-tested.

### MLF-05 · Client and options
**Why**: the entry point every service hangs off.
**Work**
- Implement `Client` and `New(opts ...Option)`.
- Options: `WithTrackingURI`, `WithHTTPClient`, `WithBasicAuth(user, pass)`,
  `WithBearerToken(tok)`, `WithHeader(k, v)` / `WithRoundTripper`.
- Defaults: `http://localhost:5000`, a client with a sane timeout (10s), no auth.
- Reject a tracking URI that isn't `http(s)` (return an error, don't silently
  fall back).
**Acceptance**
- [ ] `New` with no options gives working defaults
- [ ] Auth options set the expected request headers (tested via `httptest`)
- [ ] A non-http(s) URI returns an error
**Size** M · **Labels** E1-Core · **Dep** MLF-01 · **Plan** AGENTS.md §Design rules 7,8

### MLF-06 · `internal/transport`
**Why**: one `do()` helper so services never hand-roll requests.
**Work**
- `internal/transport`: build the URL (base + path), encode query params,
  marshal JSON bodies, set `Accept`/`Content-Type`, execute, read/decode.
- Signature roughly `do(ctx, method, path, query, body, out) error`.
- Decode non-2xx into `*APIError` (see MLF-07).
**Acceptance**
- [ ] GET/POST with/without body and query all round-trip through a fake server
- [ ] Non-2xx becomes `*APIError`, not a silent zero value
- [ ] Response body is closed on every path
**Size** M · **Labels** E1-Core · **Dep** MLF-05 · **Plan** AGENTS.md §Design rules 2,3

### MLF-07 · Errors
**Why**: callers (CLI and MCP) need to distinguish "not found" from "server down"
from "bad request".
**Work**
- `*APIError{StatusCode int, Code string, Message string}` with a clear
  `Error()`.
- Parse `{"error_code","message"}` JSON error bodies; fall back to trimmed text
  body or `http.StatusText`.
- `IsNotFound(err)` and `IsStatus(err, code)` helpers via `errors.As`.
**Acceptance**
- [ ] JSON error body → `Code`+`Message` populated
- [ ] Text error body and empty body → sane `Message`
- [ ] `IsNotFound`/`IsStatus` true for the expected statuses, false otherwise
**Size** S · **Labels** E1-Core · **Dep** MLF-06 · **Plan** AGENTS.md §Design rules 3

### MLF-08 · Ping
**Why**: the health check tubectl already uses; a cheap way to validate a
tracking URI before doing real work.
**Work**
- `(*Client).Ping(ctx) error`: GET `/health`, expect 200 + body containing `OK`.
- No auth is sent (the endpoint requires none).
**Acceptance**
- [ ] 200/`OK` → nil error
- [ ] Non-200 or unreachable → error, no panic
**Size** S · **Labels** E1-Core · **Dep** MLF-06 · **Plan** AGENTS.md §Interface contract

### MLF-09 · Pagination
**Why**: MLflow pages most list endpoints via `next_page_token`; callers have
different needs (bounded page vs everything).
**Work**
- A `PageIter` (or `iter.Seq2`) that follows `next_page_token` until exhausted.
- Keep the raw page + token in response types so callers can page manually.
- Guard against an infinite loop on a token that returns no rows.
**Acceptance**
- [ ] Iterator drains a multi-page fake server
- [ ] A token returning zero rows terminates (no infinite loop)
- [ ] Callers can still request a single bounded page manually
**Size** M · **Labels** E1-Core · **Dep** MLF-06 · **Plan** AGENTS.md §Design rules 4

---

# Epic E2 — Experiments + Runs

**Goal**: the surface `mlflow-mcp-go` needs to replace its private client.
**Exit criteria**: `mlflow-mcp-go`'s `internal/mlflow` tests pass against this
library.

### MLF-10 · Experiments
**Why**: list experiments and resolve a name to an ID.
**Work**
- `c.Experiments.List(ctx, ExperimentListRequest)` — support both GET
  (`view_type`) and POST (JSON body) forms.
- `c.Experiments.IDByName(ctx, name)`.
- `Experiment` type (id, name, lifecycle stage) with JSON tags.
**Decisions**
- Normalize to POST internally but keep a `ViewType` convenience (settled in
  AGENTS.md); GET form exists for tubectl's call shape.
**Acceptance**
- [ ] GET `view_type=ACTIVE_ONLY` returns the expected experiments
- [ ] POST form returns the same result
- [ ] `IDByName` resolves a known name and returns `""`/error for unknown
**Size** M · **Labels** E2-Experiments-Runs · **Dep** MLF-09 · **Plan** AGENTS.md §Interface contract

### MLF-11 · Runs — Get and Raw
**Why**: read one run; the raw passthrough backs `mlflow-mcp-go`'s
`mlflow://runs/{id}/raw` resource.
**Work**
- `c.Runs.Get(ctx, runID)` → `*Run`.
- `c.Runs.Raw(ctx, runID)` → `json.RawMessage` of the full `runs/get` response.
- `Run`, `RunInfo`, `RunData`, `Metric`, `Param`, `Tag` types.
**Acceptance**
- [ ] `Get` decodes a fixture `{run: {...}}` into `Run`
- [ ] `Raw` returns the unshaped JSON exactly as sent
- [ ] Unknown run → `IsNotFound`
**Size** M · **Labels** E2-Experiments-Runs · **Dep** MLF-09 · **Plan** AGENTS.md §Interface contract

### MLF-12 · Runs — Search
**Why**: search runs with filters and pagination, preserving `mlflow-mcp-go`'s
`HasMore` semantics.
**Work**
- `c.Runs.Search(ctx, RunSearchRequest{ExperimentIDs, Filter, OrderBy, MaxResults})`
  → `RunSearchResponse{Runs, HasMore}`.
- Follow `page_token` up to `MaxResults` (cap per-page at 1000), set `HasMore`
  when more matched than returned.
- Respect `MaxResults <= 0` → default (1000).
**Acceptance**
- [ ] Multi-page fake server is merged into one result set
- [ ] `HasMore` true only when more rows matched than were returned
- [ ] `MaxResults` bounds the result, `MaxResults <= 0` uses the default
**Size** M · **Labels** E2-Experiments-Runs · **Dep** MLF-11 · **Plan** AGENTS.md §Design rules 4

---

# Epic E3 — Registry + Traces

**Goal**: the surface `tubectl` needs to replace its private client.
**Exit criteria**: `tubectl`'s `internal/mlflow` tests pass against this library.

### MLF-13 · Registry (models, versions, aliases)
**Why**: prompts are stored as registered models; tubectl reads them by name,
alias, or `name@alias`, and lists them by a tag filter.
**Work**
- `c.Registry.Model(ctx, name)`, `c.Registry.ModelByAlias(ctx, name, alias)`,
  `c.Registry.ModelVersions(ctx, ModelVersionSearchRequest)`.
- `RegisteredModel`, `ModelVersion`, `Tag` types.
- `PromptText()` helper (`mlflow.prompt.text` tag) and `name@alias` parsing
  (split on the last `@`).
**Acceptance**
- [ ] `Model`/`ModelByAlias`/`ModelVersions` decode fixtures
- [ ] `PromptText` returns the tag value or `""`
- [ ] `name@alias` parsing handles `name`, `name@alias`, `name@` correctly
**Size** M · **Labels** E3-Registry-Traces · **Dep** MLF-09 · **Plan** AGENTS.md §Decisions

### MLF-14 · Traces — Get (v3)
**Why**: full trace + spans (tubectl's trace view), on the v3 endpoint.
**Work**
- `c.Traces.Get(ctx, traceID)` → `*Trace` (trace info + spans).
- `Trace`, `TraceInfo`, `Span`, `Attribute`, `SpanValue` types; keep free-form
  values as `json.RawMessage`/pointer fields.
- Use `/api/3.0/mlflow/traces/get` with `allow_partial=true`.
**Acceptance**
- [ ] Decodes a v3 fixture (`{trace: {trace_info, spans}}`)
- [ ] Empty `trace_id` → not-found error
- [ ] Span attribute values decode correctly (string/int/double/bool/array)
**Size** M · **Labels** E3-Registry-Traces · **Dep** MLF-09 · **Plan** AGENTS.md §Interface contract

### MLF-15 · Traces — List (v2)
**Why**: list recent trace infos for experiment IDs (tubectl's trace list).
**Work**
- `c.Traces.List(ctx, TraceListRequest{ExperimentIDs, MaxResults})`.
- Use `/api/2.0/mlflow/traces` (query params: `experiment_ids`, `max_results`,
  `order_by=timestamp_ms DESC`).
- Default experiment `0` and cap `max_results` (≤ 500) as tubectl does.
**Acceptance**
- [ ] Empty `ExperimentIDs` defaults to `["0"]`
- [ ] `max_results` is capped; `<= 0` uses the default
- [ ] Decodes the `{traces: [...]}` fixture
**Size** S · **Labels** E3-Registry-Traces · **Dep** MLF-14 · **Plan** AGENTS.md §Interface contract

---

# Epic E4 — Supporting packages + migration

**Goal**: a shared fake server, and both consumers swapped onto the library.
**Exit criteria**: both `tubectl` and `mlflow-mcp-go` build and test green using
`github.com/manuelgilm/mlflow-go`, with their private `internal/mlflow` deleted.

### MLF-16 · `mlflowtest`
**Why**: consumers need to test against MLflow without a live server; today each
would hand-roll a fake.
**Work**
- `mlflowtest` package: an `httptest`-backed fake tracking server.
- Configurable fixtures/responses and failure modes (404, 500, text error body).
- Golden JSON fixtures for the 9 endpoints.
**Acceptance**
- [ ] A consumer can mount the fake server and hit every endpoint
- [ ] Failure modes are injectable (not-found, server error, bad body)
- [ ] No live server needed in consumer tests
**Size** M · **Labels** E4-Migration · **Dep** MLF-12, MLF-15 · **Plan** AGENTS.md §Architecture

### MLF-17 · Migrate `mlflow-mcp-go`
**Why**: remove the duplicated client and errors from the MCP server.
**Work**
- Replace `internal/mlflow` with the library (runs get/raw, runs search,
  experiments search).
- Keep `HasMore` semantics; re-point resources/tools at the library client.
- Delete the old `internal/mlflow` package.
**Acceptance**
- [ ] `mlflow-mcp-go` builds and its existing tests stay green
- [ ] No remaining `internal/mlflow` import
**Size** M · **Labels** E4-Migration · **Dep** MLF-16 · **Plan** AGENTS.md §Why it exists

### MLF-18 · Migrate `tubectl`
**Why**: remove the duplicated client, credentials client and types from the CLI.
**Work**
- Replace `internal/mlflow` with the library (experiments, registry/prompts,
  traces, Ping).
- Keep credentials/profile storage in tubectl; feed the library via
  `WithBasicAuth`/`WithTrackingURI`.
- Delete the old `internal/mlflow` package.
**Acceptance**
- [ ] `tubectl` builds and its existing tests stay green
- [ ] No remaining `internal/mlflow` import
**Size** M · **Labels** E4-Migration · **Dep** MLF-16 · **Plan** AGENTS.md §Why it exists

---

# Epic E5 — Release

**Goal**: stable, tagged releases that `pkg.go.dev` and the Go module proxy serve.
**Exit criteria**: a push that bumps `VERSION` produces a `vX.Y.Z` tag and GitHub
release, and `pkg.go.dev/github.com/manuelgilm/mlflow-go` resolves it.

### MLF-19 · Versioning
**Why**: a single source of truth for the next release, and a changelog consumers
can read.
**Work**
- Add a `VERSION` file (`0.1.0`, no `v` prefix).
- Add `CHANGELOG.md` (conventional commits: `feat`, `fix`, `docs`, `chore`).
- Document the bump workflow: bump `VERSION` + changelog in a story PR that
  merges into `dev`; the `dev → main` PR then carries the new version and cuts
  the release.
**Acceptance**
- [ ] `VERSION` contains a valid semver without `v`
- [ ] `CHANGELOG.md` has an `Unreleased` section
- [ ] The bump workflow is documented in `AGENTS.md`/README
**Size** S · **Labels** E5-Release · **Dep** MLF-01 · **Plan** AGENTS.md §Decisions

### MLF-20 · Release workflow
**Why**: turn a `VERSION` bump into a tag + GitHub release automatically (Option A).
**Work**
- Add `.github/workflows/release.yml` mirroring `mlflow-mcp-go`'s: on push to
  `main`, `fetch-depth: 0`, read `VERSION`, if `v<VERSION>` doesn't exist then
  `git tag` + `git push origin` + `gh release create --generate-notes`.
- `permissions: contents: write`; `GH_TOKEN: ${{ github.token }}`.
- The release fires when the `dev → main` PR is merged (tag-on-merge-to-`main`).
- Confirm `pkg.go.dev` resolves the tag after a release.
**Acceptance**
- [ ] An existing tag no-ops cleanly
- [ ] A new `VERSION` produces a tag + release
- [ ] `pkg.go.dev/github.com/manuelgilm/mlflow-go` renders the released version
**Size** S · **Labels** E5-Release · **Dep** MLF-19 · **Plan** AGENTS.md §Decisions

### MLF-21 · Release hardening (deferred)
**Why**: supply-chain attestation and an auto-generated changelog are nice-to-haves,
not needed by either consumer today.
**Work** (only if a requirement appears)
- Optionally add `git-cliff` for generated changelogs, or `goreleaser` for
  checksums/SBOM/provenance.
- Revisit before the first `v2` (module path becomes
  `github.com/manuelgilm/mlflow-go/v2`).
**Acceptance**
- [ ] Deferred — no acceptance criteria until reactivated
**Size** S · **Labels** E5-Release, later · **Plan** AGENTS.md §Open questions

### MLF-22 · Contract tests against a real MLflow server
**Why**: the unit suite runs against `httptest` fixtures, so a field-name or
endpoint-shape mistake only surfaces against a real server. This proves the
client against the actual MLflow it will talk to.
**Work**
- `contract_test.go` (root, `package mlflow_test`): skips unless
  `MLFLOW_TRACKING_URI` is set; asserts the seeded data (experiments, runs,
  registry, traces) and error mapping (`IsNotFound`).
- `scripts/seed_mlflow.py`: seeds an experiment, a run (metrics/params/tags), a
  registered model + version (with `mlflow.prompt.text` tag and a `prod` alias),
  and a best-effort trace.
- `ci.yml`: add a `contract` job that starts `ghcr.io/mlflow/mlflow:v3.18.0`
  (pinned), waits for `/health`, installs `mlflow==3.18.0`, seeds, then runs the
  contract tests.
- `AGENTS.md` §Dev loop: document the local run.
**Decisions**
- Pin MLflow **3.18.0** (matches the version installed locally); do not use
  `:latest` so CI and local dev agree and the seed client matches the server.
- `List` (GET `experiments/search`) must send `max_results` — MLflow 3.18
  rejects a missing/zero value (surfaced by this test).
**Acceptance**
- [ ] Contract tests pass against a real MLflow 3.18.0 server
- [ ] `go test ./...` still skips them without `MLFLOW_TRACKING_URI`
- [ ] The `contract` job in CI is green
**Size** M · **Labels** E6-Contract · **Dep** MLF-13, MLF-15 · **Plan** AGENTS.md §Dev loop

---

# Epic E7 — Prompt registry

**Goal**: make prompts a first-class, read **and** write concern. Today the
library reads prompts (via `Registry` + `mlflow.prompt.*` tags) but cannot
register, search, load by `prompts:/` URI, or link prompts to traces.
**Exit criteria**: a consumer can register a prompt, search prompts, load one by
`name@alias`, and link prompt versions to a trace — validated against a real
MLflow 3.18.0 server in the contract suite.

**Facts (verified against MLflow 3.18.0):** a prompt **is** a registered model
tagged with MLflow's own constants (`mlflow/prompt/constants.py`):
`mlflow.prompt.is_prompt`, `mlflow.prompt.text`,
`mlflow.prompt.associatedRunIds`. The `prompts:/name/version` and
`prompts:/name@alias` URIs resolve back to the registry — there is no separate
prompt store in OSS MLflow. The only prompt-specific REST endpoint is
`POST /mlflow/traces/link-prompts`.

### MLF-23 · Registry write operations
**Why**: `register_prompt` needs create-registered-model, create-model-version,
set-model-version-tag and set-registered-model-alias. `Registry` is read-only
today, so prompts can be fetched but not created.
**Work**
- `Registry.CreateModel(ctx, name, …)`, `Registry.CreateModelVersion(ctx, name, source, …)`,
  `Registry.SetModelVersionTag(ctx, name, version, key, value)`,
  `Registry.SetModelAlias(ctx, name, alias, version)`.
- Endpoints: `POST …/registered-models/create`, `POST …/model-versions/create`,
  `POST …/model-versions/set-tag`, `POST …/registered-models/set-alias`.
- Verify exact request/response shapes against MLflow 3.18.0 (do not guess).
**Acceptance**
- [ ] Create model → create version → set `mlflow.prompt.*` tags → set alias,
      each verified against a real server in the contract suite
- [ ] Non-2xx map to `*APIError` (e.g. duplicate model name)
**Size** M · **Labels** E7-Prompts · **Dep** MLF-13 · **Plan** AGENTS.md §Interface contract

### MLF-24 · Registry read additions
**Why**: `search_prompts` lists **registered models** (name, description, tags,
creation time) filtered by `mlflow.prompt.is_prompt=true` — not versions — and
`load_prompt("prompts:/name/1")` fetches a version by name+version. Both
endpoints are missing.
**Work**
- `Registry.SearchModels(ctx, req)` → `POST …/registered-models/search`
  (filter/max_results/order_by/page_token).
- `Registry.ModelVersion(ctx, name, version)` → `GET …/model-versions/get`.
- `RegisteredModel` gains the fields `search_prompts` exposes (description, tags).
**Acceptance**
- [ ] `SearchModels` with `tag.mlflow.prompt.is_prompt = "true"` returns the
      seeded prompt; `ModelVersion("name", 1)` returns the seeded version
**Size** S · **Labels** E7-Prompts · **Dep** MLF-13 · **Plan** AGENTS.md §Interface contract

### MLF-25 · `Prompts` service
**Why**: the client-side prompt API over the registry — the analog of
`mlflow.register_prompt` / `search_prompts` / `load_prompt` — using MLflow's
official tag constants.
**Work**
- `c.Prompts` accessor with `Register(ctx, name, template, …)`,
  `Search(ctx, req)`, `Load(ctx, nameOrURI)`.
- `Prompt` and `PromptVersion` types (template, response_format, tags).
- Extend `SplitPromptRef`/add `PromptRef` to parse `prompts:/name@alias` and
  `prompts:/name/version` in addition to `name@alias`.
- Reuse the official tag keys (`mlflow.prompt.is_prompt`, `mlflow.prompt.text`,
  `mlflow.prompt.associatedRunIds`) — extract them into constants.
**Decisions**
- **Content storage = the `mlflow.prompt.text` tag** (consistent with tubectl and
  the existing `PromptText()`), **not** the `promptlab` model artifact that
  `register_prompt` logs — artifact upload is out of scope for v0.x. Record this
  so it's a conscious divergence from `mlflow.register_prompt`.
**Acceptance**
- [ ] Register a prompt, then `Search` finds it and `Load("name@alias")` returns
      its text — end-to-end in the contract suite
- [ ] `PromptText()` and `Load` agree on the same tag
**Size** M · **Labels** E7-Prompts · **Dep** MLF-23, MLF-24 · **Plan** AGENTS.md §Decisions

### MLF-26 · Trace ↔ prompt linking
**Why**: `POST /mlflow/traces/link-prompts` associates prompt versions with a
trace; without it a consumer cannot record "this run used prompt X".
**Work**
- `Traces.LinkPrompts(ctx, traceID string, versions []PromptVersionRef)`.
- Wire body `{"trace_id": "...", "prompt_versions": [{"name": "...", "version": 1}]}`
  (verify field names against 3.18.0).
**Acceptance**
- [ ] Linking a seeded prompt version to a seeded trace succeeds against a real
      server (contract suite)
- [ ] Invalid trace id maps to `IsNotFound`
**Size** S · **Labels** E7-Prompts · **Dep** MLF-15 · **Plan** AGENTS.md §Interface contract

---

## Deferred / Later

- **`mlflowconfig`** — tracking-URI/env/profile resolution for the CLI. Deferred;
  tubectl keeps its credentials handling. Reactivate if a third consumer needs it
  or tubectl wants it factored out.
- **`Traces.Search` (v3)** — `POST /api/3.0/mlflow/traces/search` (filtered trace
  search). Not needed while trace listing uses the v2 `List`; add when
  implementing automatic prompt-to-trace linking (locating a trace via
  `mlflow.gateway.caller` metadata).

## Suggested first sprint

Move these cards to `Ready` (in dependency order):

1. MLF-01, MLF-02, MLF-03, MLF-04 (E0)
2. MLF-05 → MLF-06 → MLF-07 → MLF-08 (E1 core)
3. MLF-09 → MLF-10 → MLF-11 → MLF-12 (E2, unblocks mlflow-mcp-go)
4. MLF-13 → MLF-14 → MLF-15 (E3, unblocks tubectl)
5. MLF-16 → MLF-17, MLF-18 (E4)
6. MLF-19 → MLF-20 (E5)
7. MLF-22 (E6 contract), MLF-23 → MLF-24 → MLF-25 → MLF-26 (E7 prompts)
