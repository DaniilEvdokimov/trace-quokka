package codex

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestConcurrentAndRepeated(t *testing.T) {
	const trace = `{"type":"turn.started"}
{"type":"item.started","item":{"type":"command_execution","id":"a","command":"SECRET"}}
{"type":"item.started","item":{"type":"command_execution","id":"b","command":"SECRET"}}
{"type":"item.completed","item":{"id":"b","exit_code":1,"aggregated_output":"SECRET"}}
{"type":"item.completed","item":{"id":"a","exit_code":0}}
{"type":"turn.completed","usage":{"input_tokens":12,"cached_input_tokens":5}}
{"type":"turn.started"}
{"type":"item.completed","item":{"id":"a","type":"agent_message","text":"SECRET"}}
{"type":"turn.completed"}`
	r, err := Decode(strings.NewReader("\ufeff" + strings.ReplaceAll(trace, "\n", "\r\n")))
	if err != nil {
		t.Fatal(err)
	}
	a := r.Turns[0].Actions
	if r.Status != "completed" || a[0].End != 5 || a[1].RepeatOf != 2 || a[1].Status != "failed" || *r.Turns[0].Usage.Input != 12 || len(r.Turns[1].Actions) != 1 {
		t.Fatal(r)
	}
	data, err := json.Marshal(r)
	if err != nil || strings.Contains(string(data), "SECRET") {
		t.Fatal("unsafe export")
	}
}

func TestDamaged(t *testing.T) {
	start := `{"type":"item.started","item":{"id":"1","type":"command_execution"}}`
	trace := strings.Join([]string{`{"type":"turn.started"}`, strings.Repeat("x", MaxLine+2), start, start, `{"type":"future"}`, `{"typ`}, "\n")
	r, err := Decode(strings.NewReader(trace))
	if err != nil || r.Status != "partial" || len(r.Warnings) != 6 || len(r.Turns[0].Actions) != 1 || r.Turns[0].Actions[0].End != 0 {
		t.Fatal(r, err)
	}
	for i, line := range []int{2, 4, 5, 6, 1, 3} {
		if r.Warnings[i].Line != line {
			t.Fatal(r.Warnings)
		}
	}
}

func TestEncoding(t *testing.T) {
	if _, err := Decode(strings.NewReader("\xff\xfe")); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Fatal(err)
	}
}

func TestLongStream(t *testing.T) {
	if testing.Short() {
		t.Skip("100k events")
	}
	r, err := Decode(strings.NewReader(strings.Repeat("{\"type\":\"future\"}\n", 100000) + "{\"type\":\"turn.started\"}"))
	if err != nil || len(r.Warnings) != maxWarnings || r.Dropped != 100001-maxWarnings {
		t.Fatal(err, r.Dropped)
	}
	reader, writer := io.Pipe()
	defer reader.Close()
	go func() {
		defer writer.Close()
		const turn = `{"type":"turn.started"}
{"type":"item.started","item":{"id":"a","type":"command_execution","command":"synthetic"}}
{"type":"item.completed","item":{"id":"a","exit_code":0}}
{"type":"turn.completed"}
`
		for range 25000 {
			if _, err := io.WriteString(writer, turn); err != nil {
				return
			}
		}
	}()
	r, err = Decode(reader)
	if err != nil || len(r.Turns) != 25000 || r.Status != "completed" || r.Turns[24999].Actions[0].RepeatOf != 99994 {
		t.Fatal(err, len(r.Turns))
	}
}

func FuzzDecode(f *testing.F) {
	f.Add(`{"type":"turn.started"}`)
	f.Add("{")
	f.Fuzz(func(t *testing.T, s string) { _, _ = Decode(strings.NewReader(s)) })
}
