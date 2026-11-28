# Plan: gomake

## v0.1.0

1. Runner, results and summary, and the Cobra command tree.
2. Standard steps: gofmt, go test, golangci-lint, govulncheck, schemakit, generated files.
3. The installable `cmd/gomake` with the standard checks, used to check this repository.
4. README, specs, changelog and release notes.
5. Push, let CI pass, then tag `v0.1.0`.

## After v0.1.0

Adopt it in a few repositories with their own `cmd/gomake`, and add only what they need. Candidates are in [ROADMAP.md](ROADMAP.md), Phase 2.

## Verification

- `go run ./cmd/gomake check` passes: gofmt, tests, golangci-lint and govulncheck.
- CI (Go CI, Go Lint, CodeQL) passes before tagging.
