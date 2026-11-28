// Command gomake runs the standard checks for a Go module: gofmt, go test,
// golangci-lint and govulncheck. Run it from the module root:
//
//	gomake check
//
// Repositories with their own steps write a small cmd/gomake of their own with
// package gomake instead.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/grokify/gomake"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx)
	stop()
	if err != nil {
		os.Exit(1) // cobra has printed the error
	}
}

func run(ctx context.Context) error {
	root, err := gomake.NewRoot("gomake", "Standard checks for a Go module",
		[]gomake.Step{gomake.GoFmt("."), gomake.GoTest(), gomake.GolangciLint(), gomake.GoVulnCheck()},
		[]string{"fmt", "test", "lint", "vuln"},
	)
	if err != nil {
		return err
	}
	return root.ExecuteContext(ctx)
}
