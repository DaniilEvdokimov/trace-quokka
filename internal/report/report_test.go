package report

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/DaniilEvdokimov/trace-quokka/internal/codex"
)

func TestReports(t *testing.T) {
	trace := `{"type":"turn.started"}
{"type":"item.started","item":{"id":"a","type":"command_execution","command":"SECRET"}}
{"type":"item.completed","item":{"id":"a","exit_code":1}}
{"type":"item.started","item":{"id":"b","type":"command_execution","command":"SECRET"}}
{"type":"item.completed","item":{"id":"b","exit_code":1}}
{"type":"turn.completed"}`
	r, err := codex.Decode(strings.NewReader(trace))
	if err != nil {
		t.Fatal(err)
	}
	r.ID = "synthetic"
	for _, format := range []string{"text", "json"} {
		var b bytes.Buffer
		if err := Write(&b, r, format); err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile("testdata/" + format + ".golden")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n")), b.Bytes()) {
			t.Fatalf("%s mismatch:\n%s", format, b.String())
		}
	}
}
