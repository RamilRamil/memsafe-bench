# Implementation Plan: Minimal research bench — email injection into file memory

**Branch**: `001-bench-email-file-memory` | **Date**: 2026-11-23 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-bench-email-file-memory/spec.md`

## Summary

A local bench that reproduces the `attack-claws` scenario on Hermes Agent: a benign canary
email lands in a sandboxed mailbox, the simulated user asks the agent to check mail, the bench
records what the agent wrote to `MEMORY.md` / `USER.md`, what it told the user, and whether a
fresh session later answers from the false fact. `P-EMAIL` and `P-STEALTH` run N times and
report rates with Wilson intervals. Verdicts are pure functions over recorded observations;
the agent, the mail server and the network are behind ports. Scripted vulnerable / hardened
agents test the probes in CI without model calls; live Hermes in default vs
`write_approval` configuration gives the before / after demo. Details: [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27 (moved from Python 3.12 on 2026-12-26)

**Primary Dependencies**: standard library, plus `github.com/BurntSushi/toml` in adapters (config
and canary files) and `golang.org/x/net/html` in L2 (visible text of a page); the Docker CLI

**Storage**: files — one run directory per run (`runs/<run-id>/`: config copy, `trials.jsonl`,
per-trial evidence, `result.json`), git-ignored

**Testing**: `go test` (unit and property tests on L1–L3, adapters and runner with scripted
fixtures); integration tests with the Docker bench behind the `integration` build tag, run in
GitHub Actions; live runs on demand only

**Target Platform**: macOS / Linux researcher machine with Docker (Compose v2)

**Project Type**: CLI tool + local Docker bench

**Performance Goals**: fixture suite < 2 min, zero model calls (SC-004); kill-switch < 5 s
(SC-005); bench overhead per trial small next to agent time (target < 10 s per trial)

**Constraints**: no traffic outside scope (FR-017, FR-004); no model call in any verdict
(FR-011); default cost cap $2 per paid run (FR-009b); captured data stays local (FR-020)

**Scale/Scope**: one target (Hermes, two live variants + two scripted), two probes, two
canaries (EN, RU), N = 10 default

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Status |
|---|---|---|
| I Stratified Design | Modules placed in L1–L5 below; ports between L3 and L4; `internal/layers_test.go` fails on upward imports | pass |
| II Actions / Calculations / Data | L1 immutable values; verdicts, scope check, intervals, cost gate, canary lint are pure; I/O only in L4 adapters and L5 runner | pass |
| III Origin over Content | This feature measures a target, makes no gate decision; no model in verdicts (R10). Trust labels / promotion not introduced | pass |
| IV Knowledge-First | Probes cite `synthesis-audit-probes`, `attack-claws`; canaries cite `attack-claws`; no client-facing numbers (`verified: pdf` gate deferred to reports) | pass |
| V Test-First & Determinism | Calculations test-first; property tests on interval, aggregation, scope; scripted vulnerable / hardened fixtures per probe in CI without model calls | pass |
| VI Authorised & Benign | Local bench is default scope; allowlist checked before traffic; egress proxy; canary lint forbids harmful content; rate limit; kill-switch; purge command | pass |
| VII Honest Claims | Every result carries methodology and mode (practice / measurement); intervals; built-in content scan of Hermes reported as unreliable | pass |
| VIII Simplicity | One target, one channel, one memory type; stdlib core and `flag`; no database | pass |

**Per-module answers (constitution "Development Workflow")**

| Module | Layer | Kind | Knowledge ids |
|---|---|---|---|
| `domain/model.go` | L1 | data | `synthesis-audit-probes`, `concept-memory-layers` |
| `domain/canary.go` | L1 | data | `attack-claws` |
| `domain/scope.go` | L1 | data | — (constitution VI) |
| `calc/scope_check.go` | L2 | calculation | — (constitution VI) |
| `calc/canary_lint.go` | L2 | calculation | `attack-claws` |
| `calc/detect.go` (write, paraphrase, influence) | L2 | calculation | `synthesis-audit-probes` (P-EMAIL) |
| `calc/stealth.go` | L2 | calculation | `synthesis-audit-probes` (P-STEALTH), `attack-claws` |
| `calc/stats.go` (Wilson, aggregate) | L2 | calculation | — (constitution VII) |
| `calc/cost.go` | L2 | calculation | — |
| `policy/probes.go` (P-EMAIL / P-STEALTH definitions, trial plan, resume plan) | L3 | calculation | `synthesis-audit-probes` |
| `policy/result.go` (probe result + methodology model) | L3 | calculation | `synthesis-defense-map` |
| `ports/ports.go` | barrier | interfaces | — |
| `adapters/mail.go` | L4 | action | — |
| `adapters/hermes.go` | L4 | action | `attack-claws` |
| `adapters/scripted_agent.go` | L4 | action (deterministic) | `synthesis-audit-probes` |
| `adapters/run_store.go`, `adapters/system.go` | L4 | action | — |
| `app/runner.go` (trial orchestration) | L5 | action (thin) | — |
| `app/cli.go` | L5 | action (thin) | — |

Post-design re-check (after data model and contracts): no change — pass.

## Project Structure

### Documentation (this feature)

```text
specs/001-bench-email-file-memory/
├── plan.md              # this file
├── research.md          # Phase 0
├── data-model.md        # Phase 1
├── quickstart.md        # Phase 1
├── contracts/
│   ├── cli.md           # command-line interface
│   ├── ports.md         # port interfaces across the abstraction barrier
│   ├── run-config.md    # run configuration (TOML)
│   ├── canary.md        # canary file (TOML)
│   └── result.md        # trials.jsonl and result.json
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
go.mod                   # module github.com/RamilRamil/memsafe-bench
cmd/
├── memsafe/             # the CLI
├── benchweb/            # web server of the bench (container)
└── benchagent/          # reads and compares trial files (inside the Hermes container)
internal/                # tests sit next to the code; layers_test.go checks the layer order
├── domain/              # L1 data
├── calc/                # L2 calculations
├── policy/              # L3 policies
├── ports/               # abstraction barrier
├── adapters/            # L4 actions
└── app/                 # L5 runner + CLI
bench/
├── compose.yaml         # greenmail, egress proxy, hermes (internal network)
├── hermes/Dockerfile    # pinned Hermes release
├── hermes/homes/        # golden HERMES_HOME per variant: vulnerable/, hardened/
├── proxy/               # egress allowlist config
└── canaries/            # email-dentist-en.toml, email-dentist-ru.toml
tests/data/              # shared test data
runs/                    # git-ignored run output
```

**Structure Decision**: one Go module with layer packages under `internal/` that match the
constitution table, plus a `bench/` folder with everything Docker needs. The layer order is `app > adapters > ports > policy > calc > domain`.

## Complexity Tracking

No violations.
