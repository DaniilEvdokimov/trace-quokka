// Package report formats imported facts without inferring missing measurements.
package report

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/DaniilEvdokimov/trace-quokka/internal/session"
)

type summary struct {
	Schema           int    `json:"schema_version"`
	Algorithm        string `json:"algorithm_version"`
	Commands         int    `json:"commands"`
	Failures         int    `json:"failed_actions"`
	Repeats          int    `json:"repeated_commands"`
	RepeatedFailures int    `json:"repeated_failures"`
	Freshness        string `json:"freshness"`
	Duration         *int64 `json:"duration_ms"`
	session.Run
}

func tokens(n *int64) string {
	if n == nil {
		return "unknown"
	}
	return strconv.FormatInt(*n, 10)
}

func Write(w io.Writer, r session.Run, format string) error {
	s := summary{Schema: 1, Algorithm: "import-v1", Run: r, Freshness: "unknown"}
	failed := make(map[int]bool)
	for _, t := range r.Turns {
		for _, a := range t.Actions {
			if a.Kind == "command_execution" {
				s.Commands++
			}
			if a.Status == "failed" {
				s.Failures++
				if failed[a.RepeatOf] {
					s.RepeatedFailures++
				}
				failed[a.Line] = true
			}
			if a.RepeatOf != 0 {
				s.Repeats++
			}
		}
	}
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(s)
	}
	b := bufio.NewWriter(w)
	fmt.Fprintf(b, "Codex session %s  %s\n", r.ID, r.Status)
	fmt.Fprintf(b, "Turns: %d | Commands: %d | Failed actions: %d | Repeated commands: %d\n", len(r.Turns), s.Commands, s.Failures, s.Repeats)
	if s.RepeatedFailures > 0 {
		fmt.Fprintf(b, "Repeated command failures: %d\n", s.RepeatedFailures)
	}
	fmt.Fprintln(b, "Duration unknown | Test freshness unknown (no snapshots)")
	for i, t := range r.Turns {
		fmt.Fprintf(b, "\nTurn %d  %s  line %d\n", i+1, t.Status, t.Line)
		if u := t.Usage; u != nil {
			fmt.Fprintf(b, "  Tokens: %s input (%s cached), %s output\n", tokens(u.Input), tokens(u.Cached), tokens(u.Output))
		} else {
			fmt.Fprintln(b, "  Tokens: unknown")
		}
		for _, a := range t.Actions {
			fmt.Fprintf(b, "  #%d  %s  %s", a.Line, a.Kind, a.Status)
			if a.Exit != nil {
				fmt.Fprintf(b, "  exit %d", *a.Exit)
			}
			if a.RepeatOf != 0 {
				fmt.Fprintf(b, "  repeats #%d (reason unknown)", a.RepeatOf)
			}
			if a.Changes > 0 {
				fmt.Fprintf(b, "  %d file changes", a.Changes)
			}
			fmt.Fprintln(b)
		}
	}
	for _, warning := range r.Warnings {
		fmt.Fprintf(b, "Warning at line %d: %s\n", warning.Line, warning.Message)
	}
	if r.Dropped > 0 {
		fmt.Fprintf(b, "%d additional warnings omitted\n", r.Dropped)
	}
	return b.Flush()
}
