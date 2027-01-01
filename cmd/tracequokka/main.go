package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/DaniilEvdokimov/trace-quokka/internal/codex"
	"github.com/DaniilEvdokimov/trace-quokka/internal/demo"
	"github.com/DaniilEvdokimov/trace-quokka/internal/report"
	"github.com/DaniilEvdokimov/trace-quokka/internal/store"
)

const usage = `Usage: tracequokka <command>

  demo                              Replay an offline Go test session
  import <file|-> [--source codex]  Import UTF-8 JSONL from a file or stdin
  list [--limit N]                  Show recent imports (default 10)
  inspect <id|last> [--format text|json]
                                    Show a filtered session report
  delete <id>                       Remove one local session by its full ID

Set TRACEQUOKKA_HOME to override the local data directory.`

var errUsage = errors.New(usage)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tracequokka:", err)
		if errors.Is(err, errUsage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func dataDir() (string, error) {
	if dir := os.Getenv("TRACEQUOKKA_HOME"); dir != "" {
		return dir, nil
	}
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "TraceQuokka"), nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "tracequokka"), nil
}

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	if len(args) == 1 {
		switch args[0] {
		case "demo":
			return demo.Write(out)
		case "-h", "--help", "help":
			_, err := fmt.Fprintln(out, usage)
			return err
		}
	}
	limit := 10
	format := "text"
	switch args[0] {
	case "list":
		if len(args) == 3 && args[1] == "--limit" {
			n, err := strconv.Atoi(args[2])
			if err != nil || n <= 0 {
				return errUsage
			}
			limit = n
		} else if len(args) != 1 {
			return errUsage
		}
	case "import":
		if len(args) != 2 && !(len(args) == 4 && args[2] == "--source" && args[3] == "codex") {
			return errUsage
		}
	case "inspect":
		if len(args) == 4 && args[2] == "--format" && (args[3] == "text" || args[3] == "json") {
			format = args[3]
		} else if len(args) != 2 {
			return errUsage
		}
	case "delete":
		if len(args) != 2 || len(args[1]) != 64 {
			return errUsage
		}
	default:
		return errUsage
	}
	dir, err := dataDir()
	if err != nil {
		return err
	}
	db, err := store.Open(dir)
	if err != nil {
		return err
	}
	defer db.Close()
	switch args[0] {
	case "import":
		if args[1] != "-" {
			file, err := os.Open(args[1])
			if err != nil {
				return errors.New("cannot open input file")
			}
			defer file.Close()
			in = file
		}
		r, err := codex.Decode(in)
		if err != nil {
			return err
		}
		added, err := db.Save(r)
		if err != nil {
			return err
		}
		label := "Imported"
		if !added {
			label = "Already imported"
		}
		_, err = fmt.Fprintf(out, "%s %s (%s, %d warnings)\n", label, r.ID, r.Status, len(r.Warnings)+r.Dropped)
		return err
	case "list":
		entries, err := db.List(limit)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			_, err = fmt.Fprintln(out, "No imported sessions.")
			return err
		}
		for _, e := range entries {
			if _, err := fmt.Fprintf(out, "%s UTC  %-10s  %s\n", e.Imported, e.Status, e.ID); err != nil {
				return err
			}
		}
		return nil
	case "inspect":
		r, err := db.Get(args[1])
		if err != nil {
			return err
		}
		return report.Write(out, r, format)
	case "delete":
		if err := db.Delete(args[1]); err != nil {
			return err
		}
		_, err := fmt.Fprintln(out, "Session deleted.")
		return err
	}
	return errUsage
}
