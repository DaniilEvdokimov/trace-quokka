package analysis_test

import (
	"strings"
	"testing"

	"github.com/DaniilEvdokimov/trace-quokka/internal/analysis"
	"github.com/DaniilEvdokimov/trace-quokka/internal/demo"
)

const (
	money    = "internal/money"
	invoice  = "internal/invoice"
	checkout = "internal/checkout"
	notify   = "internal/notify"
)

func baseline() analysis.Snapshot {
	_, h := demo.Session()
	return h[0].Before
}

func TestFreshness(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(analysis.Snapshot)
		stale string
	}{
		{"independent", func(s analysis.Snapshot) { s.Packages[notify].Files[notify+"/notify.go"] = "new" }, notify},
		{"tests only", func(s analysis.Snapshot) { s.Packages[money].Tests[money+"/round_test.go"] = "new" }, money},
		{"transitive", func(s analysis.Snapshot) { s.Packages[money].Files[money+"/round.go"] = "new" }, money + " " + invoice + " " + checkout},
		{"added", func(s analysis.Snapshot) { s.Packages[invoice].Files[invoice+"/extra.go"] = "new" }, invoice + " " + checkout},
		{"deleted", func(s analysis.Snapshot) { delete(s.Packages[notify].Files, notify+"/template.txt") }, notify},
		{"embed", func(s analysis.Snapshot) { s.Packages[notify].Files[notify+"/template.txt"] = "changed" }, notify},
		{"test dependency", func(s analysis.Snapshot) { s.Packages[notify].Files[notify+"/notify.go"] = "changed" }, notify + " " + money},
		{"graph only", func(s analysis.Snapshot) {
			p := s.Packages[checkout]
			p.Imports = append(p.Imports, money)
			s.Packages[checkout] = p
		}, checkout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, h := demo.Session()
			final := baseline()
			for _, s := range []analysis.Snapshot{h[0].Before, final} {
				s.Packages[notify].Files[notify+"/template.txt"] = "v1"
				if tc.name == "test dependency" {
					p := s.Packages[money]
					p.TestImports = []string{notify}
					s.Packages[money] = p
				}
			}
			tc.edit(final)
			r := analysis.Analyze(final, h[:1])
			for name := range final.Packages {
				want := "current"
				if strings.Contains(tc.stale, name) {
					want = "stale"
				}
				if f := r.Packages[name]; f.Status != want {
					t.Errorf("%s: got %+v, want %s", name, f, want)
				}
			}
		})
	}
}

func TestRollback(t *testing.T) {
	_, h := demo.Session()
	r := analysis.Analyze(baseline(), h)
	if r.Rerun != "" {
		t.Fatal(r)
	}
	for _, f := range r.Packages {
		if f.CheckID != 8 || f.Status != "current" {
			t.Fatal(f)
		}
	}
}

func TestDuplicateTestImport(t *testing.T) {
	s := baseline()
	p := s.Packages[invoice]
	p.TestImports = []string{money, money}
	s.Packages[invoice] = p
	_, h := demo.Session()
	if f := analysis.Analyze(s, h[:1]).Packages[invoice]; f.Status != "current" {
		t.Fatal(f)
	}
}

func TestConfigurationAndTestScope(t *testing.T) {
	s := baseline()
	_, h := demo.Session()
	s.Config = "other-platform"
	if f := analysis.Analyze(s, h[:1]).Packages[checkout]; f.Status != "stale" {
		t.Fatal(f)
	}
	p := s.Packages[notify]
	p.Tests = nil
	s.Packages[notify] = p
	if f := analysis.Analyze(s, h[:1]).Packages[notify]; f.Status != "no_tests" {
		t.Fatal(f)
	}
}

func TestEvidence(t *testing.T) {
	s := baseline()
	_, h := demo.Session()
	pass := h[0]
	fail := analysis.Check{ID: 15, Before: s, After: s, Results: map[string]analysis.Result{money: {Outcome: "fail", Partial: true}}}
	partial := analysis.Check{ID: 16, Before: s, After: s, Results: map[string]analysis.Result{money: {Outcome: "pass", Partial: true, Execution: "executed"}}}
	cached := analysis.Check{ID: 17, Before: s, After: s, Results: map[string]analysis.Result{money: {Outcome: "pass", Execution: "cached"}}}
	for _, tc := range []struct {
		name    string
		history []analysis.Check
		status  string
		id      int
	}{
		{"missing", nil, "unverified", 0},
		{"cached", []analysis.Check{cached}, "unverified", 17},
		{"partial", []analysis.Check{partial}, "partial", 16},
		{"partial after full", []analysis.Check{pass, partial}, "current", 8},
		{"failure after success", []analysis.Check{pass, fail, partial, cached}, "failed", 15},
		{"failure after rollback", []analysis.Check{pass, fail, h[1]}, "failed", 15},
		{"recovery", []analysis.Check{fail, pass}, "current", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := analysis.Analyze(s, tc.history).Packages[money]
			if f.Status != tc.status || f.CheckID != tc.id {
				t.Fatal(f)
			}
			if f.Status == "failed" && !strings.Contains(f.Reason, "possibly flaky") {
				t.Fatal(f)
			}
		})
	}
}

func TestUncertainInputs(t *testing.T) {
	for _, kind := range []string{"missing graph", "missing snapshot", "missing fingerprint", "during check"} {
		t.Run(kind, func(t *testing.T) {
			s := baseline()
			last, h := demo.Session()
			switch kind {
			case "missing graph":
				delete(s.Packages, money)
			case "missing snapshot":
				h[0].Before = analysis.Snapshot{}
			case "missing fingerprint":
				s.Packages[money].Files[money+"/round.go"] = ""
			case "during check":
				h[0].After = last
			}
			r := analysis.Analyze(s, h[:1])
			if r.Packages[checkout].Status != "unknown" || r.Rerun != "go test -count=1 ./..." {
				t.Fatal(r)
			}
		})
	}
}
