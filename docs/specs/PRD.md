# PRD: gomake

## Problem

Go repositories run the same development checks before pushing: gofmt, tests, golangci-lint and govulncheck, plus tasks of their own such as regenerating JSON Schemas from Go types and linting them. Today these live in Makefiles or are typed by hand. Makefiles are another language, behave differently across platforms, stop at the first failure, and cannot call the repository's Go code without a separate `go run` entry point. Repositories that keep CI off (private ones, to save Actions minutes) need a local pipeline that is just as complete.

## Goals

1. One command runs a repository's checks and reports every result, with a summary.
2. Tasks are written in Go and can call the repository's own packages.
3. Standard steps are shared; a repository adds its own in a few lines.
4. A repository with no tasks of its own needs only an installed command.

## Non-goals

- A general build system: dependency graphs between tasks, caching, file timestamps.
- Replacing CI. A CI workflow can run the same command.
- Installing the tools steps call.

## Users

| User | Needs |
|---|---|
| Developer | Runs all checks before pushing and sees every failure at once. |
| Repository maintainer | Defines the repository's tasks once, in Go, next to the code. |
| Agent working in a repository | One discoverable command (`gomake --help`) to verify changes. |

## Requirements

| ID | Requirement |
|---|---|
| R1 | `check` runs a configured list of steps in order, continues after failures by default, prints each step's output and a summary with durations, and exits non-zero if any failed. |
| R2 | `--fail-fast` stops at the first failure and shows the remaining steps as skipped. |
| R3 | Every step is also its own subcommand. |
| R4 | Standard steps: gofmt check (in process), go test, golangci-lint, govulncheck, schemakit, and writing generated files from a Go function. |
| R5 | A step whose external tool is missing reports how to install it. |
| R6 | Interrupting the command cancels the running step. |
| R7 | An installable command runs the standard checks for modules with no tasks of their own. |
