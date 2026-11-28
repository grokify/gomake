# Roadmap: gomake

Work is reviewed and executed by phase. A phase's status is derived from its items: **Planned** while all are planned, **In progress** once any has started, **Done** when all are done.

## Phase 1: Core (v0.1.0)

| RMI | Item | Status |
|---|---|---|
| RMI-GOMAKE-001 | Step runner with results, summary and fail-fast | Done |
| RMI-GOMAKE-002 | Cobra command tree: a subcommand per step and `check` | Done |
| RMI-GOMAKE-003 | Standard steps: gofmt (in process), go test, golangci-lint, govulncheck | Done |
| RMI-GOMAKE-004 | Schema steps: schemakit lint and in-process generated files | Done |
| RMI-GOMAKE-005 | Installable `cmd/gomake` running the standard checks | Done |

## Phase 2: Adoption

Added as repositories using gomake need them.

| RMI | Item | Status |
|---|---|---|
| RMI-GOMAKE-006 | Coverage step: run tests with coverage and report or check a minimum | Planned |
| RMI-GOMAKE-007 | Stale-file check for generated files: fail when `WriteFiles` output differs from what is committed | Planned |
| RMI-GOMAKE-008 | Steps for repositories with a Node front end (`npm run <script>` in a directory) | Planned |
| RMI-GOMAKE-009 | `go mod tidy` check: fail when `go.mod` or `go.sum` would change | Planned |
| RMI-GOMAKE-010 | Machine-readable summary (JSON) for agents and scripts | Planned |
