# Contributing to go-doctor

The root package is `doctor`. Keep reports independent of presentation. Callers own check execution, synchronization, errors and exit codes. Keep text readable without color. Treat the documented JSON shape as a public interface.

## Compatibility

Keep `go 1.25.0` in go.mod without a toolchain directive. Support newer releases. Never raise the minimum for a routine dependency update. Evaluate security fixes separately. Any increase requires maintainer approval, documented justification and release notes before changing the compatibility check.

Use only golang.org/x/term v0.45.0 and github.com/rivo/uniseg v0.4.7 as direct runtime dependencies. Use the standard library for tests. Keep site dependencies and the npm lockfile under docs/.

## Before submitting

Read [.agents/workflow.md](.agents/workflow.md). Run `GOTOOLCHAIN=local go test ./...` while developing. Run `make verify` before submitting. CI tests Go 1.25.x, 1.26.x and 1.27.x with GOTOOLCHAIN=local on Linux, macOS and Windows.

Cover behavior changes with focused tests. Check output with a redirected writer and a narrow terminal. Update Go comments, executable examples and the relevant site guides together. Check the README example against real output. Address meaningful Vale findings. Require an independent review before merging.
