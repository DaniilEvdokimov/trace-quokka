# 0003. Store filtered session facts in SQLite

Accepted for offline import.

## Trust boundary

Treat JSONL as untrusted data. Consume one stream per run and pair action
IDs within each turn. Keep overlapping actions independent. Missing completion
events leave actions open. Decode UTF-8 with a bounded line buffer, discard
oversized lines and retain at most 100 diagnostics with a count of omissions.
Memory grows with normalized turns, actions and distinct commands. Raw log
lines are discarded as parsing advances.

Persist only allowlisted action kinds, statuses, numeric usage, file-change
counts, exit codes, line references and fixed diagnostics. Never copy
free-form error messages to reports. Raw IDs, command arguments, paths,
prompts, environment values, agent messages and command output are excluded.
The complete stream digest can link identical files across exports. Treat
reports and the unencrypted database as private.

Hash exact command strings in memory and store only the line number of the
previous match. Two matching commands can overlap or run in different
directories. A repeated failure means both matched actions failed. The log
alone cannot show intent, duration, redundant work or changed inputs.
Cached input is already included in the input count. Unknown usage and
duration remain null in JSON.

## Persistence

Use database/sql with modernc.org/sqlite to avoid requiring a C compiler.
This adds transitive dependencies and binary size. A unique digest and one
atomic insert prevent duplicate records. Store versioned normalized JSON
alongside indexed identity and import order. Listing sessions reads metadata
only. Inspect loads a single session. Each distinct byte stream gets its own
record even if the source thread is reused.

This layout keeps the first migration small. It trades per-action SQL queries
for simpler immutable imports. Revisit normalization before recording live
updates or querying across sessions. No raw-log recovery or automatic
retention is implemented.
