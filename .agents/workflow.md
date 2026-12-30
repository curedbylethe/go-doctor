## Tracker

- Forge: GitHub (`curedbylethe/go-doctor`)

## Verification

- Gate: `make verify` runs Go tests, race detection, vet, compatibility checks, documentation build, link checks and advisory Vale.
- Fast loop: `GOTOOLCHAIN=local go test ./...`
- CI tests Go 1.25.x, 1.26.x and 1.27.x on Linux, macOS and Windows with GOTOOLCHAIN=local.

## Review rules

- Keep Go 1.25.0 as the minimum. Omit the toolchain directive. Support newer releases.
- Raising the minimum requires maintainer approval, documented justification and release notes. Never raise it for routine dependency updates. Evaluate security fixes separately.
- Limit direct runtime dependencies to golang.org/x/term v0.45.0 and github.com/rivo/uniseg v0.4.7. Keep site tooling under docs/.
- Require independent review before merging.

## Docs

- Prose feedback: Vale, .vale.ini
- Update Go documentation, executable examples and the relevant guides with public behavior. Verify rendered output and internal links.
