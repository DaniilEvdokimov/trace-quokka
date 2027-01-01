# 0001. Compare package inputs at check boundaries

Accepted for the prototype.

A repository-wide hash would invalidate unrelated tests. Looking only at
edited packages would miss transitive consumers. Keep snapshots and ordered
package results as separate facts. The analyzer uses only in-memory values.
Callers must treat snapshots as immutable.

For each root, traverse sorted local imports breadth first. Include its own
tests, internal and external test imports, and ordinary files of all reachable
packages. Skip dependency tests. Track file paths, fingerprints, graph edges
and configuration. Compare both closures so removed files count too. Show one
deterministic witness using the owning package's import path.

Replay checks in order against the final inputs. A full executed pass with
matching before and after inputs establishes freshness. An exact rollback can
recover that pass. A subsequent matching failure, including a subset failure,
takes priority until another matching full pass. Cached and partial passes
cannot clear it. A missing result supplies no evidence. A known incomplete
snapshot, unresolved import or unstable check yields uncertainty. Any unknown
package widens the plan to the full module. The tool only prints the plan.

The shop probe uses Go's ordinary package records from
`go list -deps -test -json ./...`, including TestImports and XTestImports.
It skips generated test mains and variants. It hashes selected Go files,
embedded resources and go.mod with SHA-256. The fixture has no go.sum or
third-party imports. The probe fixes cgo off, workspace mode off and
`-count=1`. It reads terminal package events from `go test -json`, ignoring
individual test passes. The synthetic fixture uses symbolic fingerprints.

This test-only collector assumes the bundled module and matching toolchain.
Before supporting arbitrary projects, account for build flags, go.sum,
generated inputs and unsupported configurations such as cgo, workspaces and
local replacements. Mark incomplete snapshots explicitly. Recomputing closures
per package and check favors clarity here. Large histories remain unbenchmarked.
