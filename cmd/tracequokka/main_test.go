package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TRACEQUOKKA_HOME", dir)
	invoke := func(input string, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := run(args, strings.NewReader(input), &out); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out.String(), "SECRET") {
			t.Fatal("private data leaked")
		}
		return out.String()
	}
	if !strings.Contains(invoke("", "demo"), "checkout -> invoice -> money") {
		t.Fatal("demo failed")
	}
	if _, err := os.Stat(filepath.Join(dir, "sessions.db")); !os.IsNotExist(err) {
		t.Fatal("demo touched database")
	}
	path := "../../internal/record/testdata/codex.jsonl"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	invoke("", "import", path, "--source", "codex")
	if !strings.HasPrefix(invoke(string(data), "import", "-"), "Already imported") {
		t.Fatal("duplicate import")
	}
	text := invoke("", "inspect", "last")
	if !strings.Contains(text, "120 input (32 cached), 18 output") || !strings.Contains(text, "Test freshness unknown") {
		t.Fatal(text)
	}
	trace := `{"type":"turn.started","prompt":"SECRET"}
{"type":"item.started","item":{"id":"a","type":"command_execution","command":"SECRET"}}
{"type":"item.completed","item":{"id":"a","exit_code":1,"aggregated_output":"SECRET"}}
{"type":"item.started","item":{"id":"b","type":"command_execution","command":"SECRET"}}
{"type":"SECRET"}`
	invoke(trace, "import", "-")
	list := invoke("", "list", "--limit", "1")
	if strings.Count(list, "\n") != 1 || !strings.Contains(list, "partial") {
		t.Fatal(list)
	}
	raw := invoke("", "inspect", "last", "--format", "json")
	var doc struct {
		ID       string
		Schema   int `json:"schema_version"`
		Repeats  int `json:"repeated_commands"`
		Failures int `json:"failed_actions"`
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil || doc.Schema != 1 || doc.Repeats != 1 || doc.Failures != 1 || !strings.Contains(raw, "\"duration_ms\": null") {
		t.Fatal(raw, err)
	}
	if !strings.Contains(invoke("", "inspect", doc.ID), "Warning at line 5") {
		t.Fatal("missing warning")
	}
	invoke("", "delete", doc.ID)
	if got := invoke("", "inspect", "last"); got != text {
		t.Fatal(got)
	}
}

func TestInvalidArguments(t *testing.T) {
	t.Setenv("TRACEQUOKKA_HOME", t.TempDir())
	for _, args := range [][]string{{"list", "--limit", "0"}, {"inspect", "last", "--format", "xml"}, {"import", "-", "--source", "other"}, {"delete", "last"}} {
		if err := run(args, strings.NewReader(""), &bytes.Buffer{}); err != errUsage {
			t.Fatal(args, err)
		}
	}
}
