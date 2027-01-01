# 0002. Keep agent output separate from test evidence

The initial environment was Go 1.26.5 on windows/386 and Codex CLI
0.180.0-alpha.5.1. Local CLI help advertised JSONL on stdout with
`codex exec --json`. No live agent task was started.

The [synthetic trace](../../internal/record/testdata/codex.jsonl) models
thread and turn boundaries, command item IDs, command status, exit code
and turn usage. These fields are fixture assumptions. A command string and
exit code alone cannot establish which package inputs were tested.

Run `go test -count=1 -v ./internal/record` to exercise the transport.
The parent provides a run ID, executable path and temporary directory.
A fake agent starts a second copy of the test executable in a mock check
role. The receipt confirms run ID inheritance and write access. The parent
also verifies separate stderr and pairs synthetic command events by ID.
No logged command is executed.

The wrapper would need to add timestamps, snapshot references, actual
package outcomes and execution scope. Real Codex event compatibility,
sandbox access, PATH discovery, cancellation and environment filtering
remain unverified. The production binary exposes neither check nor record.
