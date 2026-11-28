package gomake

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func step(name string, err error, ran *[]string) Step {
	return Step{Name: name, Run: func(context.Context, io.Writer) error {
		*ran = append(*ran, name)
		return err
	}}
}

func TestRunSteps(t *testing.T) {
	boom := errors.New("boom")
	var ran []string
	var out bytes.Buffer
	steps := []Step{step("a", nil, &ran), step("b", boom, &ran), step("c", nil, &ran)}
	if _, err := RunSteps(context.Background(), &out, steps, false); err == nil || !strings.Contains(err.Error(), "b") {
		t.Fatalf("want failure naming b, got %v", err)
	}
	if strings.Join(ran, "") != "abc" {
		t.Errorf("ran %v, want every step", ran)
	}
	ran = nil
	out.Reset()
	if _, err := RunSteps(context.Background(), &out, steps, true); err == nil {
		t.Fatal("failure not reported")
	}
	if strings.Join(ran, "") != "ab" {
		t.Errorf("ran %v with fail-fast", ran)
	}
	if !strings.Contains(out.String(), "skip c") {
		t.Errorf("summary does not show the skipped step:\n%s", out.String())
	}
}

func TestNewRoot(t *testing.T) {
	var ran []string
	steps := []Step{step("a", nil, &ran), step("b", nil, &ran)}
	root, err := NewRoot("x", "", steps, []string{"b", "a"})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"check"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Join(ran, "") != "ba" {
		t.Errorf("check ran %v, want b then a", ran)
	}
	ran = nil
	root.SetArgs([]string{"a"})
	if err := root.Execute(); err != nil || strings.Join(ran, "") != "a" {
		t.Errorf("a ran %v: %v", ran, err)
	}
	for name, tc := range map[string]struct {
		steps []Step
		check []string
	}{
		"unknown check step": {steps, []string{"c"}},
		"duplicate step":     {append(steps, steps[0]), nil},
		"reserved name":      {[]Step{step("check", nil, &ran)}, nil},
		"empty name":         {[]Step{step("", nil, &ran)}, nil},
	} {
		if _, err := NewRoot("x", "", tc.steps, tc.check); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func writeFile(t *testing.T, dir, name, src string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGoFmt(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "ok.go", "package x\n")
	writeFile(t, dir, "testdata/bad.go", "package  x\n") // skipped
	writeFile(t, dir, ".hidden/bad.go", "package  x\n")  // skipped
	if err := GoFmt(dir).Run(context.Background(), io.Discard); err != nil {
		t.Fatalf("formatted tree rejected: %v", err)
	}
	writeFile(t, dir, "sub/bad.go", "package  x\n")
	var out bytes.Buffer
	err := GoFmt(dir).Run(context.Background(), &out)
	if !errors.Is(err, ErrUnformatted) || !strings.Contains(out.String(), "bad.go") {
		t.Errorf("unformatted file not reported: %v\n%s", err, out.String())
	}
	writeFile(t, dir, "sub/bad.go", "package\n")
	if err := GoFmt(dir).Run(context.Background(), io.Discard); err == nil || errors.Is(err, ErrUnformatted) {
		t.Errorf("syntax error not reported as such: %v", err)
	}
}

func TestExecMissingProgram(t *testing.T) {
	err := Exec(context.Background(), io.Discard, "go install example.com/nope@latest", "gomake-no-such-program")
	if err == nil || !strings.Contains(err.Error(), "go install example.com/nope@latest") {
		t.Errorf("want install hint, got %v", err)
	}
}

func TestExec(t *testing.T) {
	var out bytes.Buffer
	if err := Exec(context.Background(), &out, "", "go", "env", "GOOS"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "$ go env GOOS") {
		t.Errorf("command not echoed:\n%s", out.String())
	}
	if err := Exec(context.Background(), io.Discard, "", "go", "no-such-subcommand"); err == nil {
		t.Error("failing command reported success")
	}
}

func TestWriteFiles(t *testing.T) {
	dir := t.TempDir()
	s := WriteFiles("gen", "Generate", dir, func() (map[string][]byte, error) {
		return map[string][]byte{"b.json": []byte("{}\n"), "a.json": []byte("[]\n")}, nil
	})
	var out bytes.Buffer
	if err := s.Run(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); strings.Index(got, "a.json") > strings.Index(got, "b.json") {
		t.Errorf("files not written in name order:\n%s", got)
	}
	b, err := os.ReadFile(filepath.Join(dir, "b.json"))
	if err != nil || string(b) != "{}\n" {
		t.Errorf("b.json = %q %v", b, err)
	}
	failing := WriteFiles("gen", "", dir, func() (map[string][]byte, error) { return nil, errors.New("boom") })
	if err := failing.Run(context.Background(), io.Discard); err == nil {
		t.Error("generator error not returned")
	}
}

func TestSchemaKitNoFiles(t *testing.T) {
	if err := SchemaKit(filepath.Join(t.TempDir(), "*.json"), "camelCase").Run(context.Background(), io.Discard); err == nil {
		t.Error("empty glob accepted")
	}
}
