package demo

import (
	"bytes"
	"os"
	"testing"
)

func TestDemo(t *testing.T) {
	want, err := os.ReadFile("testdata/demo.golden")
	if err != nil {
		t.Fatal(err)
	}
	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	for range 10 {
		var out bytes.Buffer
		if err := Write(&out); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("unexpected demo:\n%s", out.String())
		}
	}
}
