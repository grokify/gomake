# gomake

[![Go CI][go-ci-svg]][go-ci-url]
[![Go Lint][go-lint-svg]][go-lint-url]
[![Go SAST][go-sast-svg]][go-sast-url]
[![Docs][docs-godoc-svg]][docs-godoc-url]
[![License][license-svg]][license-url]
![coverage](https://img.shields.io/badge/coverage-84.2%25-green)

 [go-ci-svg]: https://github.com/grokify/gomake/actions/workflows/go-ci.yaml/badge.svg?branch=main
 [go-ci-url]: https://github.com/grokify/gomake/actions/workflows/go-ci.yaml
 [go-lint-svg]: https://github.com/grokify/gomake/actions/workflows/go-lint.yaml/badge.svg?branch=main
 [go-lint-url]: https://github.com/grokify/gomake/actions/workflows/go-lint.yaml
 [go-sast-svg]: https://github.com/grokify/gomake/actions/workflows/go-sast-codeql.yaml/badge.svg?branch=main
 [go-sast-url]: https://github.com/grokify/gomake/actions/workflows/go-sast-codeql.yaml
 [docs-godoc-svg]: https://pkg.go.dev/badge/github.com/grokify/gomake
 [docs-godoc-url]: https://pkg.go.dev/github.com/grokify/gomake
 [license-svg]: https://img.shields.io/badge/license-MIT-blue.svg
 [license-url]: https://github.com/grokify/gomake/blob/main/LICENSE

Development tasks for Go repositories, written in Go instead of a Makefile.

`gomake check` runs gofmt, `go test`, golangci-lint and govulncheck, keeps going after a failure so one run reports every problem, and ends with a summary:

```
Summary:
  ok   fmt          7ms
  ok   test         466ms
  FAIL lint         735ms
  ok   vuln         1.9s
Error: failed: lint
```

Each step is also its own command (`gomake test`, `gomake lint`, …), and `--fail-fast` stops at the first failure.

## Why Go instead of Make

- **Nothing extra to install.** A repository's tasks run with `go run ./cmd/gomake`, on any OS Go runs on.
- **Tasks can call the repository's own code.** Regenerating JSON Schemas from Go types is a function call, not a `go run` of a separate generator.
- **Checks done in process.** Formatting is checked with `go/format`; no `gofmt` binary is needed.
- **Missing tools explain themselves.** A step whose tool is not installed says how to install it.

## Standard checks

For a module with no tasks of its own, install the command:

```sh
go install github.com/grokify/gomake/cmd/gomake@latest
gomake check   # fmt, test, lint, vuln
```

## Repository tasks

To add a repository's own steps, write a small `cmd/gomake/main.go` with package `gomake`:

```go
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/grokify/gomake"

	"example.com/mymodule/schema"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	root, err := gomake.NewRoot("gomake", "Development tasks",
		[]gomake.Step{
			gomake.GoFmt("."),
			gomake.GoTest(),
			gomake.GolangciLint(),
			gomake.GoVulnCheck(),
			gomake.WriteFiles("schema", "Regenerate the JSON Schemas", "schema", schema.Generate),
			gomake.SchemaKit("schema/*.schema.json", "camelCase"),
		},
		[]string{"fmt", "test", "lint", "vuln", "schema-lint"}, // what check runs, in order
	)
	if err == nil {
		err = root.ExecuteContext(ctx)
	}
	if err != nil {
		stop()
		os.Exit(1)
	}
}
```

Then:

```sh
go run ./cmd/gomake check
go run ./cmd/gomake schema
go run ./cmd/gomake --help
```

## Steps

| Step | Name | Runs |
|---|---|---|
| `GoFmt(dir)` | `fmt` | Checks Go files below `dir` with `go/format`, skipping `vendor`, `testdata`, `node_modules` and dot directories |
| `GoTest(args...)` | `test` | `go test -v ./...`, or `go test` with the given arguments |
| `GolangciLint()` | `lint` | `golangci-lint run` |
| `GoVulnCheck()` | `vuln` | `govulncheck ./...` |
| `SchemaKit(glob, case)` | `schema-lint` | `schemakit lint --property-case <case>` on each matching file |
| `WriteFiles(name, short, dir, gen)` | `name` | Writes the files `gen` returns into `dir` |

Any other task is a `gomake.Step`: a name, a one-line description and a `Run(ctx, w)` function. `gomake.Exec` runs an external program with its output passed through.

## License

MIT. See [LICENSE](LICENSE).
