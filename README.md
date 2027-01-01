# TraceQuokka

Local-first observability for AI coding agents.

Which green tests still describe the code you are about to review? TraceQuokka
compares the inputs of each Go package at test time with a final snapshot.

**Stage 0–1 prototype.** The only public command is `demo`. It replays a built-in
session in memory. It never reads your repository or agent history, starts
subprocesses, sends telemetry or runs the suggested command.

## Quickstart

From the repository root with Go 1.23 or newer, run

```sh
go run ./cmd/tracequokka demo
```

To build a standalone binary, run `go build ./cmd/tracequokka`. Run
`./tracequokka demo` on Unix or `.\tracequokka.exe demo` in PowerShell.
The binary works offline without Go, Codex, Git or an API key.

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
- Live capture, general-purpose repository analysis, persistent storage and
  session import are outside this prototype.

See [Contributing](CONTRIBUTING.md). Licensed under [Apache-2.0](LICENSE).
