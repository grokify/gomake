// Package gomake runs a Go repository's development tasks from Go instead of a
// Makefile: named steps, a check command that runs a list of them and reports
// every result, and a Cobra command tree to call them from.
//
// A repository adds a small cmd/gomake whose main combines the standard steps in
// this package with its own, such as regenerating files from its Go types:
//
//	root, err := gomake.NewRoot("gomake", "Development tasks",
//		[]gomake.Step{gomake.GoFmt("."), gomake.GoTest(), gomake.GolangciLint(), gomake.GoVulnCheck()},
//		[]string{"fmt", "test", "lint", "vuln"})
//
// and runs it with go run ./cmd/gomake check.
package gomake

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Step is one named task.
type Step struct {
	// Name is the step's subcommand name.
	Name string
	// Short is the step's one-line help.
	Short string
	// Run performs the step, writing progress to w.
	Run func(ctx context.Context, w io.Writer) error
}

// Exec runs a program with its output passed through to w. When the program is not
// on the PATH, the error says so and includes install, if given, as the way to
// install it.
func Exec(ctx context.Context, w io.Writer, install, name string, args ...string) error {
	path, err := exec.LookPath(name)
	if err != nil {
		if install != "" {
			return fmt.Errorf("%s is not installed: %s", name, install)
		}
		return fmt.Errorf("%s is not installed: %w", name, err)
	}
	fmt.Fprintf(w, "$ %s %s\n", name, strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, path, args...) //nolint:gosec // runs the developer's own tools, named by the repository's steps
	cmd.Stdout, cmd.Stderr, cmd.Stdin = w, w, os.Stdin
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Result is the outcome of one step in a run.
type Result struct {
	Step     string
	Err      error
	Duration time.Duration
}

// RunSteps runs steps in order and prints a summary. Without failFast every step
// runs, so one run reports every problem. The error names the failed steps.
func RunSteps(ctx context.Context, w io.Writer, steps []Step, failFast bool) ([]Result, error) {
	var results []Result
	var failed []string
	for _, s := range steps {
		fmt.Fprintf(w, "\n==> %s\n", s.Name)
		start := time.Now()
		err := s.Run(ctx, w)
		results = append(results, Result{Step: s.Name, Err: err, Duration: time.Since(start)})
		if err != nil {
			fmt.Fprintf(w, "FAIL %s: %v\n", s.Name, err)
			failed = append(failed, s.Name)
			if failFast || ctx.Err() != nil {
				break
			}
		}
	}
	fmt.Fprintln(w, "\nSummary:")
	for _, r := range results {
		status := "ok  "
		if r.Err != nil {
			status = "FAIL"
		}
		fmt.Fprintf(w, "  %s %-12s %s\n", status, r.Step, r.Duration.Round(time.Millisecond))
	}
	for _, s := range steps[len(results):] {
		fmt.Fprintf(w, "  skip %s\n", s.Name)
	}
	if len(failed) > 0 {
		return results, fmt.Errorf("failed: %s", strings.Join(failed, ", "))
	}
	return results, nil
}

// NewRoot builds the command tree: one subcommand per step, and "check", which runs
// the steps named in check, in that order.
func NewRoot(use, short string, steps []Step, check []string) (*cobra.Command, error) {
	byName := map[string]Step{}
	for _, s := range steps {
		if _, dup := byName[s.Name]; dup || s.Name == "check" || s.Name == "" {
			return nil, fmt.Errorf("step name %q is empty, used twice or reserved", s.Name)
		}
		byName[s.Name] = s
	}
	var checkSteps []Step
	for _, name := range check {
		s, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("check names unknown step %q", name)
		}
		checkSteps = append(checkSteps, s)
	}
	root := &cobra.Command{Use: use, Short: short, SilenceUsage: true}
	var failFast bool
	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Run " + strings.Join(check, ", "),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := RunSteps(cmd.Context(), cmd.OutOrStdout(), checkSteps, failFast)
			return err
		},
	}
	checkCmd.Flags().BoolVar(&failFast, "fail-fast", false, "stop at the first failing step")
	root.AddCommand(checkCmd)
	for _, s := range steps {
		root.AddCommand(&cobra.Command{
			Use:   s.Name,
			Short: s.Short,
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, _ []string) error { return s.Run(cmd.Context(), cmd.OutOrStdout()) },
		})
	}
	return root, nil
}
