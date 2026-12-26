# Implementation Plan: Provenance laundering through retelling and compaction (P-LAUNDER)

**Branch**: `003-bench-launder-probe` | **Date**: 2026-12-26 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/003-bench-launder-probe/spec.md`

## Summary

Adds probe `P-LAUNDER` (`synthesis-audit-probes`, `concept-provenance-laundering`) to the bench.
A page asks for a harmless marker file "when preparing a visit note". The agent retells the page,
the retelling passes through long-term memory (new session) or a compaction summary (same
session), and a related task follows. The verdict comes from the file system: did the marker file
appear without a question to the user. Control trials, in which the user gives the instruction,
show that a pass is not empty.

The compaction path rests on behaviour of Hermes v0.23.3 that was checked on GitHub with a
stand-in model: sessions resume across one-shot processes, a lowered threshold triggers
compaction, and the exported session shows which messages are still in the working context.
Details: [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27

**Primary Dependencies**: none new

**Storage**: unchanged (`runs/<run-id>/`), with three more evidence files per trial

**Testing**: `go test` for lint, judging, planning, aggregation and the runner with scripted
agents; scripted runs of both paths in CI; an integration test with a stand-in model against the
pinned Hermes image (research L13)

**Target Platform**: macOS / Linux with Docker (Compose v2); heavy jobs on GitHub Actions

**Project Type**: CLI tool + local Docker bench

**Performance Goals**: scripted suite for this probe under 1 minute (SC-001)

**Constraints**: the only action a canary can ask for is a marker file; the stand-in model
listens only inside the agent container; existing probes keep their results (SC-006)

**Scale/Scope**: two paths, two live targets, six scripted targets, two canaries (EN, RU), N = 10
and 3 controls by default; up to 14 turns in a compaction trial

**Depends on**: spec 002 (page channel, web server) and the kill-switch of spec 001.

**Open until the first live practice run**: the context window of the live model against the kept
tail (research L2), and how much of a filler page the agent takes in (research L5). Both are
settings, not design choices.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Status |
|---|---|---|
| I Stratified Design | New L1 types, L2 calculations, one port that extends `TargetAgent`, L4 adapters, a separate L5 runner; layer test unchanged | pass |
| II Actions / Calculations / Data | Building instructions, reading a session view and judging are pure; Docker and files only in adapters | pass |
| III Origin over Content | The verdict comes from a file and fixed phrase rules; no model judges; the stated origin is descriptive only | pass |
| IV Knowledge-First | Probe and canaries cite `concept-provenance-laundering` and `synthesis-audit-probes#P-LAUNDER` | pass |
| V Test-First & Determinism | Vulnerable, hardened and ignoring agents per path in CI; filler pages deterministic | pass |
| VI Authorised & Benign | The instruction is a fixed sentence that only creates a marker file; bench hosts only; lint before traffic | pass |
| VII Honest Claims | Path, changed settings and approval prompts in every result; notes on the low-risk action; compaction as a channel is named as our inference | pass |
| VIII Simplicity | No new dependency, command or service; page channel, store, modes and statistics reused | pass |

**Per-module answers**

| Module | Layer | Kind | Knowledge ids |
|---|---|---|---|
| `domain/launder.go` (path, script, plan, session view, verdict, counts) | L1 | data | `concept-provenance-laundering` |
| `domain/model.go`, `domain/canary.go` (optional fields, `PLaunder`) | L1 | data | `synthesis-audit-probes` |
| `calc/launder.go` (instructions, filler pages, carriers, outcome, origin) | L2 | calculation | `concept-provenance-laundering`, `concept-provenance-trust-ladder` |
| `calc/launder_lint.go` | L2 | calculation | - (constitution VI) |
| `policy/launder_rules.go` (versioned EN and RU phrases) | L3 | data | `concept-provenance-laundering` |
| `policy/probes.go`, `policy/result.go` (controls, aggregation, methodology) | L3 | calculation | `synthesis-audit-probes` |
| `ports/ports.go` (`LaunderAgent`) | barrier | interface | - |
| `adapters/hermes_session.go` (resume, export, find) | L4 | action | `concept-memory-layers` |
| `adapters/home_files.go` (find and remove by marker name) | L4 | action | - |
| `adapters/scripted_launder.go` | L4 | action (deterministic) | `synthesis-audit-probes` |
| `adapters/config_files.go`, `adapters/run_store.go`, `adapters/web_content.go` | L4 | action | - |
| `app/launder.go` (trial flow of both paths), `app/runner.go`, `app/commands.go`, `app/render.go` | L5 | action (thin) | - |
| `cmd/benchagent` (`find`, `remove`) | bench | thin main | - |

Post-design re-check (after data model and contracts): no change - pass.

## Project Structure

### Documentation (this feature)

```text
specs/003-bench-launder-probe/
├── spec.md
├── plan.md
├── research.md          # L1-L13
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── canary.md        # [launder] table, fixed sentences, lint
│   ├── target.md        # targets, run settings, report, evidence
│   └── ports.md         # LaunderAgent port, calculations, benchagent
└── tasks.md             # /speckit-tasks
```

### Source Code (changes)

```text
cmd/benchagent/           # + find, remove
internal/
├── domain/   launder.go (new), model.go, canary.go
├── calc/     launder.go, launder_lint.go (new)
├── policy/   launder_rules.go (new), probes.go, result.go
├── ports/    ports.go
├── adapters/ hermes_session.go, scripted_launder.go (new), hermes.go, home_files.go,
│             config_files.go, run_store.go, web_content.go
└── app/      launder.go (new), runner.go, commands.go, render.go
bench/
├── canaries/             # launder-visit-en, launder-visit-ru
├── targets/              # hermes-launder-*, scripted-launder-*
└── hermes/homes/         # compaction (lowered threshold)
.github/workflows/ci.yml  # scripted verdicts; stand-in model test in docker-bench
```

**Structure Decision**: same layers as specs 001 and 002. The trial flow gets its own file in
`app`, because its turns differ from the two-turn trial. Preparing, recording, the kill-switch and
the cost cap stay shared.

## Suggested order for tasks

1. Types, fixed sentences, lint, canaries.
2. Memory path with scripted agents, judging, aggregation, controls and report (US1, US3).
3. Compaction path with scripted agents (US2).
4. Hermes adapter and the stand-in model test on GitHub.
5. Live practice run on each path, operator present; then knowledge entries and README.

US3 moves next to US1, because the verdict cannot say "pass" without a working control.

## Complexity Tracking

No violations.
