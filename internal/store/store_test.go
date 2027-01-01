package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DaniilEvdokimov/trace-quokka/internal/codex"
)

func TestLifecycle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "shop α #1")
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := codex.Decode(strings.NewReader(`{"type":"turn.started","prompt":"SECRET"}
{"type":"item.completed","item":{"id":"SECRET","type":"agent_message","text":"SECRET"}}
{"type":"turn.completed"}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []bool{true, false} {
		if added, err := s.Save(r); err != nil || added != want {
			t.Fatal(added, err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "sessions.db"))
	if err != nil || len(b) == 0 || strings.Contains(string(b), "SECRET") {
		t.Fatal("missing or unsafe database", err)
	}
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	entries, err := s.List(10)
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	got, err := s.Get("last")
	if err != nil || got.ID != r.ID {
		t.Fatal(got, err)
	}
	if err = s.Delete(r.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get("last"); err == nil {
		t.Fatal("expected empty store")
	}
}
