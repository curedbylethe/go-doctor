---
title: Check compatibility before updating
description: Check the development version policy, the JSON schema contract, and the minimum Go version.
---

## Go module versions

`@main` tracks development. Before v1.0.0, the Go API and human-readable text can change, including in `v0.x.y` releases. For reproducible builds, pin a commit or a version when a tag is available. Release notes document breaking changes in tagged versions.

## JSON schema versions

The report's `version` field identifies the [JSON schema](../json-format/#report-object) independently of the Go module version. JSON version 1 can gain optional fields while preserving the names, types, and meanings of existing fields. Consumers should tolerate unfamiliar fields in a known schema version and check the version before decoding fields they depend on. Breaking schema changes require a new schema version.

## Minimum Go version

The minimum is Go 1.25.0. Newer Go releases are supported. Routine dependency updates keep the existing minimum. Security fixes are evaluated separately. An increase requires maintainer approval, a documented reason, and release notes before the compatibility check changes.
