// Package codex imports untrusted JSONL without interpreting commands.
package codex

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/DaniilEvdokimov/trace-quokka/internal/session"
)

const MaxLine = 1 << 20
const maxWarnings = 100

type event struct {
	Type  string
	Usage *session.Usage
	Item  struct {
		ID, Type, Status, Command string
		Exit                      *int `json:"exit_code"`
		Changes                   []json.RawMessage
	}
}

type decoder struct {
	run      session.Run
	line     int
	items    map[[32]byte]int
	commands map[[32]byte]int
	failed   bool
}

func Decode(r io.Reader) (session.Run, error) {
	d := decoder{run: session.Run{Source: "codex", Warnings: []session.Warning{}}, commands: make(map[[32]byte]int)}
	hash := sha256.New()
	br := bufio.NewReaderSize(io.TeeReader(r, hash), MaxLine+1)
	for {
		line, err := br.ReadSlice('\n')
		if len(line) == 0 && err == io.EOF {
			break
		}
		d.line++
		if errors.Is(err, bufio.ErrBufferFull) {
			d.warn("event exceeds 1 MiB")
			for errors.Is(err, bufio.ErrBufferFull) {
				_, err = br.ReadSlice('\n')
			}
		} else {
			if d.line == 1 {
				line = bytes.TrimPrefix(line, []byte{0xef, 0xbb, 0xbf})
			}
			if !utf8.Valid(line) || bytes.IndexByte(line, 0) >= 0 {
				return session.Run{}, fmt.Errorf("line %d: save the log as UTF-8", d.line)
			}
			if len(bytes.TrimSpace(line)) > 0 {
				var e event
				if json.Unmarshal(line, &e) != nil {
					d.warn("invalid or truncated JSON")
				} else {
					d.consume(e)
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return session.Run{}, fmt.Errorf("line %d: could not read input", d.line)
		}
	}
	if len(d.run.Turns) == 0 {
		if len(d.run.Warnings) > 0 {
			first := d.run.Warnings[0]
			return session.Run{}, fmt.Errorf("line %d: %s; no Codex turns or items found", first.Line, first.Message)
		}
		return session.Run{}, errors.New("no Codex turns or items found")
	}
	d.run.ID = hex.EncodeToString(hash.Sum(nil))
	d.run.Status = "completed"
	if d.failed {
		d.run.Status = "failed"
	}
	for _, t := range d.run.Turns {
		if t.Status == "open" {
			d.warnAt(t.Line, "unfinished turn")
		}
		for _, a := range t.Actions {
			if a.End == 0 {
				d.warnAt(a.Line, "unfinished item")
			}
		}
	}
	if len(d.run.Warnings) > 0 {
		d.run.Status = "partial"
	}
	return d.run, nil
}

func (d *decoder) warn(msg string) { d.warnAt(d.line, msg) }
func (d *decoder) warnAt(line int, msg string) {
	if len(d.run.Warnings) >= maxWarnings {
		d.run.Dropped++
		return
	}
	d.run.Warnings = append(d.run.Warnings, session.Warning{Line: line, Message: msg})
}

func (d *decoder) start() {
	d.run.Turns = append(d.run.Turns, session.Turn{Line: d.line, Status: "open", Actions: []session.Action{}})
	d.items = make(map[[32]byte]int)
}

func (d *decoder) consume(e event) {
	switch e.Type {
	case "thread.started":
		return
	case "turn.started":
		d.start()
		return
	case "turn.completed", "turn.failed", "item.started", "item.completed", "item.updated", "error":
	default:
		d.warn("unknown event type")
		return
	}
	n := len(d.run.Turns)
	if n == 0 || d.run.Turns[n-1].Status != "open" {
		d.warn("missing turn start")
		d.start()
	}
	t := &d.run.Turns[len(d.run.Turns)-1]
	switch e.Type {
	case "turn.completed":
		t.Status = "completed"
		t.Usage = e.Usage
		return
	case "turn.failed":
		t.Status = "failed"
		d.failed = true
		return
	case "error":
		d.failed = true
		d.warn("source reported an error")
		return
	}
	item := e.Item
	if item.ID == "" {
		d.warn("missing item ID")
		return
	}
	key := sha256.Sum256([]byte(item.ID))
	idx, found := d.items[key]
	if !found {
		kind := item.Type
		switch kind {
		case "command_execution", "file_change", "mcp_tool_call", "agent_message", "reasoning", "web_search", "todo_list", "collab_tool_call":
		default:
			kind = "unknown"
			d.warn("unknown item type")
		}
		if e.Type != "item.started" && (kind == "command_execution" || kind == "mcp_tool_call") {
			d.warn("missing item start")
		}
		idx = len(t.Actions)
		d.items[key] = idx
		a := session.Action{Line: d.line, Kind: kind, Status: "open"}
		if kind == "command_execution" && item.Command != "" {
			h := sha256.Sum256([]byte(item.Command))
			a.RepeatOf = d.commands[h]
			d.commands[h] = d.line
		}
		t.Actions = append(t.Actions, a)
	} else if t.Actions[idx].End != 0 || e.Type == "item.started" {
		d.warn("duplicate item event")
		return
	}
	a := &t.Actions[idx]
	if item.Changes != nil && a.Kind == "file_change" {
		a.Changes = len(item.Changes)
	}
	if e.Type == "item.completed" {
		a.End = d.line
		a.Status = "completed"
		a.Exit = item.Exit
		if item.Status == "failed" || (a.Exit != nil && *a.Exit != 0) {
			a.Status = "failed"
		}
	}
}
