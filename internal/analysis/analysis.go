// Package analysis compares observed Go test inputs without reading the workspace.
package analysis

import (
	"maps"
	"slices"
	"strings"
)

// Files maps module-relative paths to content fingerprints.
type Files map[string]string

type Package struct {
	Files, Tests         Files
	Imports, TestImports []string
}

// Snapshot contains only local packages. Config identifies the toolchain,
// target, build settings, test mode and module metadata.
type Snapshot struct {
	Complete bool
	Config   string
	Packages map[string]Package
}

type Result struct {
	Outcome   string // pass, fail or skip
	Execution string // executed, cached or unknown
	Partial   bool
}

type Check struct {
	ID            int
	Before, After Snapshot
	Results       map[string]Result
}

type Finding struct {
	Status, Reason string
	CheckID        int
}

type Report struct {
	Packages map[string]Finding
	Rerun    string
}

// Analyze expects checks in chronological order. Only a full, executed
// pass on stable inputs can clear a failure on those same inputs.
func Analyze(final Snapshot, history []Check) Report {
	report := Report{Packages: make(map[string]Finding)}
	full := !final.Complete || len(final.Packages) == 0
	var targets []string
	for _, name := range slices.Sorted(maps.Keys(final.Packages)) {
		f := assess(name, final, history)
		report.Packages[name] = f
		switch f.Status {
		case "unknown":
			full = true
		case "current", "no_tests":
		default:
			targets = append(targets, "./"+name)
		}
	}
	if full {
		targets = []string{"./..."}
	}
	if len(targets) > 0 {
		report.Rerun = "go test -count=1 " + strings.Join(targets, " ")
	}
	return report
}

func assess(name string, final Snapshot, history []Check) Finding {
	now, ok := inputs(final, name)
	if !ok {
		return Finding{"unknown", "incomplete final snapshot", 0}
	}
	if len(final.Packages[name].Tests) == 0 {
		return Finding{"no_tests", "no test files", 0}
	}
	f := Finding{"unverified", "no complete run", 0}
	for _, c := range history {
		r, found := c.Results[name]
		if !found {
			continue
		}
		before, bok := inputs(c.Before, name)
		after, aok := inputs(c.After, name)
		if !bok || !aok || difference(before, after) != "" {
			f = Finding{"unknown", "missing or changing inputs during check", c.ID}
			continue
		}
		why := difference(before, now)
		pass := r.Outcome == "pass" && !r.Partial && r.Execution == "executed"
		if why != "" {
			if pass && (f.Status == "unverified" || f.Status == "stale") {
				f = Finding{"stale", why, c.ID}
			}
			continue
		}
		switch {
		case r.Outcome == "fail":
			reason := "test failure"
			if f.Status == "current" {
				reason = "failed after a pass on identical inputs (possibly flaky)"
			}
			f = Finding{"failed", reason, c.ID}
		case pass:
			f = Finding{"current", "same observed inputs", c.ID}
		case r.Outcome == "pass" && r.Partial:
			if f.Status == "unverified" || f.Status == "stale" {
				f = Finding{"partial", "subset only", c.ID}
			}
		case r.Outcome == "pass" && r.Execution == "cached":
			if f.Status == "unverified" {
				f = Finding{"unverified", "cached result", c.ID}
			}
		default:
			if f.Status != "failed" {
				f = Finding{"unknown", "unconfirmed execution", c.ID}
			}
		}
	}
	return f
}

type inputSet struct {
	config string
	files  Files
	owners map[string]string
	edges  map[string]string
}

// Walk breadth first so each file has a short, deterministic explanation.
// Test-only edges and files belong exclusively to the package under test.
func inputs(s Snapshot, root string) (inputSet, bool) {
	in := inputSet{s.Config, Files{}, map[string]string{}, map[string]string{}}
	paths := map[string]string{root: root}
	if !s.Complete || s.Config == "" {
		return in, false
	}
	queue := []string{root}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		p, ok := s.Packages[name]
		if !ok || len(p.Files) == 0 {
			return in, false
		}
		deps := slices.Clone(p.Imports)
		files := maps.Clone(p.Files)
		if name == root {
			deps = append(deps, p.TestImports...)
			maps.Copy(files, p.Tests)
		}
		for file, hash := range files {
			if file == "" || hash == "" {
				return in, false
			}
			in.files[file] = hash
			in.owners[file] = paths[name]
		}
		slices.Sort(deps)
		deps = slices.Compact(deps)
		in.edges[name] = strings.Join(deps, "\x00")
		for _, dep := range deps {
			if _, seen := paths[dep]; !seen {
				paths[dep] = paths[name] + " -> " + dep
				queue = append(queue, dep)
			}
		}
	}
	return in, true
}

func difference(old, now inputSet) string {
	if old.config != now.config {
		return "configuration changed"
	}
	if maps.Equal(old.files, now.files) {
		if !maps.Equal(old.edges, now.edges) {
			return "dependency graph changed"
		}
		return ""
	}
	for _, pair := range [][2]inputSet{{old, now}, {now, old}} {
		a, b := pair[0], pair[1]
		for _, file := range slices.Sorted(maps.Keys(a.files)) {
			if a.files[file] != b.files[file] {
				return a.owners[file] + " (" + file + ")"
			}
		}
	}
	return ""
}
