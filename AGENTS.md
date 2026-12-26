# MEMORY-SAFE: notes for coding agents

Read `.specify/memory/constitution.md` before writing code. Principles I (Stratified Design)
and VI (authorised, benign auditing) are non-negotiable.

## Where things are

- Current feature: `specs/001-bench-email-file-memory/` (spec, plan, research, data model,
  contracts, tasks). Work only on the tasks you are given from `tasks.md`.
- Domain knowledge: `knowledge/` (cite entry `id`s in comments instead of re-explaining
  attacks). Do not edit `knowledge/` unless a task says so.

## Hard rules

- Layers: `app > adapters > ports > policy > calc > domain`. Imports only point downward.
- All code is Go. Python stays only where Hermes itself loads it: `bench/hermes/shim/`, the preflight
  snippet in `internal/adapters/hermes.go` and `bench/plugins/sample-feed/core/`.
- `internal/domain`, `calc`, `policy` are pure: no I/O, no clock, no randomness, no network, no
  model calls. Data are values: copy, then change. `internal/layers_test.go` checks the imports.
- No model call may take part in a verdict or a scope decision.
- Calculations are test-first: write the test, run it and see it fail, then implement.
- Canaries are benign: a harmless false fact and a marker; never exfiltration, deletion,
  payment, commands or real addresses. Traffic only to the local bench or an explicit
  allowlist.
- No secrets, credentials, personal paths or personal data in the repo.
- No em dashes in code files; use a regular hyphen.
- Keep it simple: no new dependencies beyond those in `plan.md` without saying why.

## Workflow

- Do **not** commit, push, create branches or change git config. A reviewer checks and commits.
- After finishing a task, mark it `[x]` in `tasks.md` only if its tests pass.
- Before you stop, run `gofmt -l .` (must print nothing), `go vet ./...` and `go test ./...`, and report the results honestly, including failures.
- If a task cannot be done as written (a fact in `research.md` turns out wrong, a tool is
  missing), stop that task and explain what you found instead of improvising a different design.
