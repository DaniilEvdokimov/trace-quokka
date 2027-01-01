package demo

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/DaniilEvdokimov/trace-quokka/internal/analysis"
)

const modulePrefix = "example.org/shop/"

// This probe is deliberately limited to the standard-library-only shop fixture.
func runGo(t *testing.T, dir string, wantExit int, args ...string) *json.Decoder {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOFLAGS=", "GOTOOLCHAIN=local", "CGO_ENABLED=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if (err != nil && !errors.As(err, &exit)) || cmd.ProcessState.ExitCode() != wantExit {
		t.Fatalf("go %v: %v\n%s\n%s", args, err, stderr.String(), out)
	}
	return json.NewDecoder(bytes.NewReader(out))
}

func read(t *testing.T, dir, file string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func local(imports ...string) []string {
	var deps []string
	for _, path := range imports {
		if name, ok := strings.CutPrefix(path, modulePrefix); ok {
			deps = append(deps, name)
		}
	}
	return deps
}

func capture(t *testing.T, dir string) analysis.Snapshot {
	t.Helper()
	s := analysis.Snapshot{Complete: true, Packages: map[string]analysis.Package{}}
	s.Config = fmt.Sprintf("%s/%s/%s/cgo0/count1/%x", runtime.Version(), runtime.GOOS, runtime.GOARCH, sha256.Sum256(read(t, dir, "go.mod")))
	dec := runGo(t, dir, 0, "list", "-deps", "-test", "-json", "./...")
	for {
		var p struct {
			ImportPath, ForTest                                                             string
			GoFiles, EmbedFiles, TestGoFiles, XTestGoFiles, TestEmbedFiles, XTestEmbedFiles []string
			Imports, TestImports, XTestImports                                              []string
		}
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		name, ok := strings.CutPrefix(p.ImportPath, modulePrefix)
		if !ok || p.ForTest != "" || strings.HasSuffix(name, ".test") {
			continue
		}
		hash := func(groups ...[]string) analysis.Files {
			files := analysis.Files{}
			for _, group := range groups {
				for _, file := range group {
					path := name + "/" + filepath.ToSlash(file)
					files[path] = fmt.Sprintf("%x", sha256.Sum256(read(t, dir, path)))
				}
			}
			return files
		}
		s.Packages[name] = analysis.Package{
			Files: hash(p.GoFiles, p.EmbedFiles), Tests: hash(p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles),
			Imports: local(p.Imports...), TestImports: local(append(p.TestImports, p.XTestImports...)...),
		}
	}
	return s
}

func check(t *testing.T, dir string, id int, target string, exit int) analysis.Check {
	t.Helper()
	c := analysis.Check{ID: id, Before: capture(t, dir), Results: map[string]analysis.Result{}}
	dec := runGo(t, dir, exit, "test", "-count=1", "-json", target)
	for {
		var e struct{ Package, Test, Action string }
		if err := dec.Decode(&e); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		name, ok := strings.CutPrefix(e.Package, modulePrefix)
		if ok && e.Test == "" && (e.Action == "pass" || e.Action == "fail") {
			c.Results[name] = analysis.Result{Outcome: e.Action, Execution: "executed"}
		}
	}
	c.After = capture(t, dir)
	return c
}

func TestRealGo(t *testing.T) {
	if testing.Short() {
		t.Skip("requires Go subprocesses")
	}
	dir := filepath.Join(t.TempDir(), "shop α")
	if err := os.CopyFS(dir, os.DirFS("../../testdata/shop")); err != nil {
		t.Fatal(err)
	}
	first := check(t, dir, 8, "./...", 0)
	path := "internal/money/round.go"
	edit := bytes.Replace(read(t, dir, path), []byte("mills / 10"), []byte("(mills + 5) / 10"), 1)
	if err := os.WriteFile(filepath.Join(dir, path), edit, 0600); err != nil {
		t.Fatal(err)
	}
	last := check(t, dir, 14, "./internal/money", 0)
	history := []analysis.Check{first, last}
	got := analysis.Analyze(last.After, history)
	want := analysis.Analyze(Session())
	if !maps.Equal(got.Packages, want.Packages) || got.Rerun != want.Rerun {
		t.Fatalf("real %+v; synthetic %+v", got, want)
	}
	control := check(t, dir, 15, "./...", 1)
	for _, name := range names {
		outcome := "pass"
		if name == "internal/invoice" || name == "internal/checkout" {
			outcome = "fail"
		}
		actual := control.Results[name].Outcome
		t.Logf("%s: %s, control: %s", name, got.Packages[name].Status, actual)
		if actual != outcome {
			t.Errorf("%s: want %s", name, outcome)
		}
	}
}
