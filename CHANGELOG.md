# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.1] - 2026-12-20

### Fixed

- `Traces.Get` span decoding: MLflow serializes span attribute values in
  snake_case (`string_value`, `int_value`, …) and the span status code as its
  enum name (`"STATUS_CODE_OK"`), not an integer. The `SpanValue` JSON tags and
  `SpanStatus.Code` type now match the wire format.

## [0.5.0] - 2026-12-19

### Added

- `Traces.Search` (V3 `/api/3.0/mlflow/traces/search`) — filtered trace search
  by typed location.

### Removed

- `Traces.List` (the legacy V2 list endpoint) and its `TraceListItem` and
  `TraceListRequest` types.

## [0.4.1] - 2026-12-19

### Fixed

- `Prompts.Register` now sets `mlflow.prompt.is_prompt`, `_mlflow_prompt_type`
  (`text`/`chat`) and `mlflow.prompt.text` on the version, uses the `dummy-source`
  placeholder (no run or artifact required), and rejects registering a prompt
  under an existing non-prompt model.

## [0.4.0] - 2026-12-19

### Changed

- Restructured the changelog (added 0.2.0 and 0.3.0 sections).

## [0.3.0] - 2026-12-19

### Documentation

- Rewrote the README as a general-purpose guide with a compilable quick start
  and per-service examples.
- Added a release checklist to `AGENTS.md`.

## [0.2.0] - 2026-12-19

### Added

- Model registry write operations: `CreateModel`, `CreateModelVersion`,
  `SetModelVersionTag`, `SetModelAlias`.
- Model registry read additions: `SearchModels`, `ModelVersion`.
- Prompts service: `Register`, `Search`, `Load`, `ParsePromptRef`.
- Trace-prompt linking: `Traces.LinkPrompts`.
- `IsResourceAlreadyExists` error helper.

## [0.1.0] - 2026-12-19

### Added

- Core client with options (`WithTrackingURI`, `WithHTTPClient`, `WithBasicAuth`,
  `WithBearerToken`, `WithHeader`) and `Ping`.
- Typed `APIError` with `IsNotFound`/`IsStatus` helpers.
- Experiments: `Search`, `List`, `IDByName`.
- Runs: `Get`, `Raw`, `Search` (with pagination and `HasMore`).
- Model registry: `Model`, `ModelByAlias`, `ModelVersions`, `PromptText`,
  `SplitPromptRef`.
- Traces: `Get` (V3) and `List` (V2).
- `mlflowtest` fake server for consumer tests.

[Unreleased]: https://github.com/manuelgilm/mlflow-go/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/manuelgilm/mlflow-go/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/manuelgilm/mlflow-go/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/manuelgilm/mlflow-go/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/manuelgilm/mlflow-go/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/manuelgilm/mlflow-go/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/manuelgilm/mlflow-go/releases/tag/v0.1.0
