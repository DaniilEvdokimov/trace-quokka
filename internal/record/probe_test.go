// Package record contains the stage-zero transport experiment only.
package record

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Reuse the test binary as a fake agent and a fake check. No command
// from the trace is interpreted or passed to a shell.
func TestChild(t *testing.T) {
	switch os.Getenv("TRACEQUOKKA_TEST_ROLE") {
	case "agent":
		cmd := exec.Command(os.Getenv("TRACEQUOKKA_TEST_BINARY"), "-test.run=^TestChild$", "--", "check", "--", "go", "test", "./...")
		cmd.Env = append(os.Environ(), "TRACEQUOKKA_TEST_ROLE=check")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("check: %v %s", err, out)
		}
		data, err := os.ReadFile("testdata/codex.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stdout.Write(data); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintln(os.Stderr, "synthetic diagnostic")
		os.Exit(0)
	case "check":
		if os.Args[3] != "check" {
			t.Fatal("missing check argument")
		}
		path := filepath.Join(os.Getenv("TRACEQUOKKA_TEST_DIR"), "receipt")
		if err := os.WriteFile(path, []byte(os.Getenv("TRACEQUOKKA_RUN_ID")), 0600); err != nil {
			t.Fatal(err)
		}
	default:
		t.Skip("subprocess only")
	}
}

func TestSyntheticTransport(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cmd := exec.Command(exe, "-test.run=^TestChild$")
	cmd.Env = append(os.Environ(), "TRACEQUOKKA_TEST_ROLE=agent", "TRACEQUOKKA_TEST_BINARY="+exe, "TRACEQUOKKA_TEST_DIR="+dir, "TRACEQUOKKA_RUN_ID=synthetic-run")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("agent: %v %s %s", err, stderr.String(), out)
	}
	if stderr.String() != "synthetic diagnostic\n" {
		t.Fatal("unexpected stderr")
	}
	receipt, err := os.ReadFile(filepath.Join(dir, "receipt"))
	if err != nil || string(receipt) != "synthetic-run" {
		t.Fatalf("missing run ID: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	var started string
	var completed bool
	for {
		var event struct {
			Type string
			Item struct {
				ID       string
				ExitCode *int `json:"exit_code"`
			}
		}
		if err := dec.Decode(&event); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		switch event.Type {
		case "item.started":
			started = event.Item.ID
		case "item.completed":
			completed = started != "" && started == event.Item.ID && event.Item.ExitCode != nil && *event.Item.ExitCode == 0
		}
	}
	if !completed {
		t.Fatal("missing paired command events")
	}
}
