# TRD: gomake

## Design

One package, `github.com/grokify/gomake`, and a command, `cmd/gomake`.

- **`Step`** is a name, a one-line description and `Run(ctx, w) error`. Steps write their output to `w`, so a run reads top to bottom and tests can capture it.
- **`RunSteps`** runs steps in order, records each `Result` (step, error, duration), prints a summary, and returns an error naming the failed steps. It continues after failures unless fail-fast is set or the context is cancelled.
- **`NewRoot`** builds a Cobra command: a subcommand per step and `check` with `--fail-fast`. Step names must be unique and non-empty; `check` is reserved; the check list may only name defined steps.
- **`Exec`** runs an external program with `exec.CommandContext`, passing output through and echoing the command line. A program not on the `PATH` yields an error with an install hint.

## Standard steps

| Function | Behavior |
|---|---|
| `GoFmt(dir)` | Walks `dir` through an `os.Root`, so symlinks cannot leave it, and compares each `.go` file with `go/format.Source`. Skips `vendor`, `testdata`, `node_modules` and dot directories. Unformatted files are listed and reported as `ErrUnformatted`; syntax errors are reported as such. |
| `GoTest(args...)` | `go test`, default arguments `-v ./...`. |
| `GolangciLint()` | `golangci-lint run`, using the repository's configuration. |
| `GoVulnCheck()` | `govulncheck ./...`. |
| `SchemaKit(glob, case)` | `schemakit lint --property-case <case>` per matching file; an empty match is an error. |
| `WriteFiles(name, short, dir, gen)` | Calls `gen` in process and writes its files to `dir` in name order. |

## Usage patterns

- **Standard checks:** `go install github.com/grokify/gomake/cmd/gomake@latest`, then `gomake check`.
- **Repository tasks:** a repository's `cmd/gomake/main.go` passes its own step list and check order to `NewRoot`, and runs with `go run ./cmd/gomake`.

## Dependencies

Cobra only. Requires Go 1.25 or later (uses `os.Root`).

## Testing

Unit tests cover step ordering, continue and fail-fast behavior, the summary, command construction and its validation, gofmt detection and skipping, missing and failing programs, and file generation. The repository checks itself with `go run ./cmd/gomake check`.
