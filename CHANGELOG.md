# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-31

### Added

- Chain `ID("proxy.listener")` on a finding to include an optional `id` in JSON without changing its display name. ([#8](https://github.com/curedbylethe/go-doctor/pull/8)) by @curedbylethe
- Record inconclusive checks with `Unknown`, inspect them with `HasUnknowns`, and see them separately in text summaries and JSON. ([#9](https://github.com/curedbylethe/go-doctor/pull/9)) by @curedbylethe
- **Migration:** Before recording unknown outcomes, update JSON readers to check `version` and accept `unknown` in version 2. Reports without unknown outcomes keep version 1.

## [0.1.0] - 2026-12-31

### Added

- Build diagnostic reports for Go CLIs with grouped findings, suggested fixes, terminal-aware text and versioned JSON. ([#4](https://github.com/curedbylethe/go-doctor/pull/4)) by @curedbylethe

### Other Changes

- initialize go-doctor for Go 1.25.0 (`c3ec83b`) by Parsa
