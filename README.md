# TraceQuokka

Local-first observability for AI coding agents.

Which green tests still describe the code you are about to review? TraceQuokka
compares the inputs of each Go package at test time with a final snapshot.

**Stage 2 prototype.** Replay a built-in Go test session or inspect an explicitly
provided Codex JSONL file offline. The demo uses synthetic snapshots. Imported
logs show actions, failures, repeats and token usage. They lack snapshots,
so test freshness remains unknown.

## Quickstart

From the repository root with Go 1.23 or newer, run

```sh
go run ./cmd/tracequokka demo
```

To build a standalone binary, run `go build ./cmd/tracequokka`. Run
`./tracequokka demo` on Unix or `.\tracequokka.exe demo` in PowerShell.
The binary works offline without Go, Codex, Git or an API key.
Building from source for the first time may download Go modules.

## Inspect a synthetic Codex trace

```sh
./tracequokka import internal/record/testdata/codex.jsonl --source codex
./tracequokka list --limit 10
./tracequokka inspect last
./tracequokka inspect last --format json
```

Use `import -` for stdin. Input must be UTF-8 JSONL. A leading BOM is accepted.
Malformed, unknown or oversized events (over 1 MiB) generate line warnings.
If enough data survives, the import is marked partial. Inspect it to see
unfinished actions and up to 100 warnings. See the example
[text](internal/report/testdata/text.golden) and [JSON](internal/report/testdata/json.golden)
reports for two failed attempts.

### Local data

The CLI only reads the log you supply. It never executes commands from the log,
searches your Codex history or sends telemetry. It stores filtered facts in
`sessions.db` under `%LOCALAPPDATA%\TraceQuokka` on Windows or the user
configuration directory's `tracequokka` subdirectory elsewhere.
Set `TRACEQUOKKA_HOME` to choose a private directory.

The full ID is a SHA-256 digest of the original bytes. Importing identical bytes
again keeps the original entry and import order. `last` selects the newest
distinct import. List timestamps are UTC import times. Use
`tracequokka delete <id>` with the full ID to delete the local record.
The source file is untouched. Deletion does not guarantee secure erasure.
Records persist until deleted.

## Why test history matters

A full run passed. Then someone changed rounding and tested only `money`.
The previous pass for `notify` still applies. Two consumers have lost coverage.

```text
Package   Pass  State    Why
money     #14   current  same observed inputs
invoice   #08   stale    invoice -> money (money/round.go)
checkout  #08   stale    checkout -> invoice -> money (money/round.go)
notify    #08   current  same observed inputs

Suggested rerun in the demo module
go test -count=1 ./internal/checkout ./internal/invoice
```

See the [complete output](internal/demo/testdata/demo.golden).
The suggested command is relative to [the shop module](testdata/shop)
**after the edit**. The checked-in fixture contains the green baseline.

## Reproduce with real Go tests

```sh
go test -count=1 -v -run '^TestRealGo$' ./internal/demo
```

The test copies the module to a temporary directory, captures local imports
and file hashes, and runs the full suite. It changes `mills / 10` to
`(mills + 5) / 10` and checks only `money`. Its test uses 120 mills, so it
still passes. The consumers expect 125 mills to produce 12 cents and now get
13. A final full run must fail in exactly those two packages. The integration
test succeeds only when the observed report matches the simulation and the
control run returns the expected outcomes.

## Design and limits

- [Freshness rules](docs/decisions/0001-freshness.md) explain rollback,
  later failures and the conservative full-suite fallback.
- [Transport experiment](docs/decisions/0002-transport.md) describes the
  synthetic Codex trace and child processes.
- `current` means observed inputs match. Keep full CI. The prototype cannot
  see external services, arbitrary file reads or edits reverted between snapshots.
- [Import and storage](docs/decisions/0003-import.md) describes redaction,
  SQLite and the limits of command matching.
- Live capture and general-purpose repository analysis remain experimental
  work for later stages. Codex compatibility has only been tested with fixtures.

See [Contributing](CONTRIBUTING.md). Licensed under [Apache-2.0](LICENSE).
