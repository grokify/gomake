package gomake

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrUnformatted is returned by GoFmt when files need formatting.
var ErrUnformatted = errors.New("files need gofmt")

// skipDirs are never searched for Go files, nor are directories starting with a dot.
var skipDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true}

// GoFmt checks that every Go file below dir is gofmt-formatted. It is done in
// process with go/format, so it needs no gofmt binary. Files are read through an
// os.Root, so symlinks cannot lead outside dir.
func GoFmt(dir string) Step {
	return Step{Name: "fmt", Short: "Check that Go files are gofmt-formatted", Run: func(_ context.Context, w io.Writer) error {
		root, err := os.OpenRoot(dir)
		if err != nil {
			return err
		}
		defer root.Close()
		fsys := root.FS()
		var bad []string
		err = fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != "." && (skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			src, err := fs.ReadFile(fsys, path)
			if err != nil {
				return err
			}
			out, err := format.Source(src)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if !bytes.Equal(src, out) {
				bad = append(bad, filepath.Join(dir, path))
			}
			return nil
		})
		if err != nil {
			return err
		}
		if len(bad) > 0 {
			fmt.Fprintf(w, "gofmt needed:\n  %s\n", strings.Join(bad, "\n  "))
			return fmt.Errorf("%w: %d", ErrUnformatted, len(bad))
		}
		fmt.Fprintln(w, "all Go files are formatted")
		return nil
	}}
}

// GoTest runs go test with args, or with -v ./... when none are given.
func GoTest(args ...string) Step {
	if len(args) == 0 {
		args = []string{"-v", "./..."}
	}
	return Step{Name: "test", Short: "Run go test " + strings.Join(args, " "), Run: func(ctx context.Context, w io.Writer) error {
		return Exec(ctx, w, "", "go", append([]string{"test"}, args...)...)
	}}
}

// GolangciLint runs golangci-lint with the repository's configuration.
func GolangciLint() Step {
	return Step{Name: "lint", Short: "Run golangci-lint", Run: func(ctx context.Context, w io.Writer) error {
		return Exec(ctx, w, "see https://golangci-lint.run/welcome/install/", "golangci-lint", "run")
	}}
}

// GoVulnCheck reports known vulnerabilities in code the module reaches.
func GoVulnCheck() Step {
	return Step{Name: "vuln", Short: "Run govulncheck", Run: func(ctx context.Context, w io.Writer) error {
		return Exec(ctx, w, "go install golang.org/x/vuln/cmd/govulncheck@latest", "govulncheck", "./...")
	}}
}

// SchemaKit lints the JSON Schemas matching glob with schemakit, for the given
// property case (camelCase, snake_case, …).
func SchemaKit(glob, propertyCase string) Step {
	return Step{Name: "schema-lint", Short: "Lint " + glob + " with schemakit", Run: func(ctx context.Context, w io.Writer) error {
		files, err := filepath.Glob(glob)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("no files match %s", glob)
		}
		for _, f := range files {
			if err := Exec(ctx, w, "go install github.com/grokify/schemakit/cmd/schemakit@latest", "schemakit", "lint", "--property-case", propertyCase, f); err != nil {
				return err
			}
		}
		return nil
	}}
}

// WriteFiles is a step that writes the files gen returns, keyed by name, into dir.
// Use it to regenerate files in process from the repository's own code, such as
// JSON Schemas generated from Go types.
func WriteFiles(name, short, dir string, gen func() (map[string][]byte, error)) Step {
	return Step{Name: name, Short: short, Run: func(_ context.Context, w io.Writer) error {
		files, err := gen()
		if err != nil {
			return err
		}
		names := make([]string, 0, len(files))
		for n := range files {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			path := filepath.Join(dir, n)
			if err := os.WriteFile(path, files[n], 0o644); err != nil { //nolint:gosec // generated files are committed, world-readable source files
				return fmt.Errorf("write %s: %w", path, err)
			}
			fmt.Fprintf(w, "wrote %s\n", path)
		}
		return nil
	}}
}
