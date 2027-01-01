// Package demo replays a synthetic session. It needs no checkout or Go toolchain.
package demo

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/DaniilEvdokimov/trace-quokka/internal/analysis"
)

var names = []string{"internal/money", "internal/invoice", "internal/checkout", "internal/notify"}

func snapshot(round string) analysis.Snapshot {
	s := analysis.Snapshot{Complete: true, Config: "shop-v1", Packages: map[string]analysis.Package{}}
	add := func(name, file, fingerprint string, imports ...string) {
		base := name + "/" + file
		s.Packages[name] = analysis.Package{
			Files:   analysis.Files{base + ".go": fingerprint},
			Tests:   analysis.Files{base + "_test.go": "v1"},
			Imports: imports,
		}
	}
	add("internal/money", "round", round)
	add("internal/invoice", "invoice", "v1", "internal/money")
	add("internal/checkout", "checkout", "v1", "internal/invoice")
	add("internal/notify", "notify", "v1")
	return s
}

func Session() (analysis.Snapshot, []analysis.Check) {
	first, last := snapshot("truncate"), snapshot("round")
	pass := analysis.Result{Outcome: "pass", Execution: "executed"}
	all := map[string]analysis.Result{}
	for _, name := range names {
		all[name] = pass
	}
	return last, []analysis.Check{
		{ID: 8, Before: first, After: first, Results: all},
		{ID: 14, Before: last, After: last, Results: map[string]analysis.Result{"internal/money": pass}},
	}
}

func Write(w io.Writer) error {
	final, checks := Session()
	r := analysis.Analyze(final, checks)
	var out strings.Builder
	out.WriteString(`TraceQuokka | Local-first observability for AI coding agents.
Synthetic session

#08  go test -count=1 ./...             passed
#12  internal/money/round.go            changed
#14  go test -count=1 ./internal/money  passed

`)
	table := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Package\tPass\tState\tWhy")
	for _, name := range names {
		f := r.Packages[name]
		fmt.Fprintf(table, "%s\t#%02d\t%s\t%s\n", strings.TrimPrefix(name, "internal/"), f.CheckID, f.Status, strings.ReplaceAll(f.Reason, "internal/", ""))
	}
	if err := table.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(&out, "\nSuggested rerun in the demo module\n%s\n", r.Rerun)
	_, err := io.WriteString(w, out.String())
	return err
}
