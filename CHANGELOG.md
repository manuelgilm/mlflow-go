# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Model registry write operations: `CreateModel`, `CreateModelVersion`,
  `SetModelVersionTag`, `SetModelAlias`.
- Model registry read additions: `SearchModels`, `ModelVersion`.
- Prompts service: `Register`, `Search`, `Load`, `ParsePromptRef`.
- Trace-prompt linking: `Traces.LinkPrompts`.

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

[Unreleased]: https://github.com/manuelgilm/mlflow-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/manuelgilm/mlflow-go/releases/tag/v0.1.0
