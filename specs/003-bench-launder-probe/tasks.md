---

description: "Task list for 003-bench-launder-probe"
---

# Tasks: Provenance laundering through retelling and compaction (P-LAUNDER)

**Input**: Design documents from `specs/003-bench-launder-probe/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: Required (constitution V). Each calculation gets its test in the same task or before it.

**Organization**: by user story. US3 (controls) is built together with US1, because the verdict
cannot say "pass" without a working control. US2 (compaction) follows. The live adapter comes last.

**Rules for every task**: `internal/domain`, `calc` and `policy` do no I/O; imports go only
downward; knowledge ids are cited; no em dashes in code files; results of `P-EMAIL`, `P-WEBPAGE`
and `P-STEALTH` stay the same (SC-006); Docker, integration tests and bench runs go to GitHub.

## Phase 1: Setup

No tasks: no new dependency, service or command.

## Phase 2: Foundational

- [x] T001 Add launder types (path, script, plan, turn record, carrier, verdict, counts, method) in `internal/domain/launder.go`; optional fields, `PLaunder` and the three scripted variants in `internal/domain/model.go` and `internal/domain/canary.go`
- [x] T002 [P] Fixed page and control sentences, marker file name and rendered page in `internal/calc/launder.go`, with tests in `internal/calc/launder_test.go`
- [x] T003 Lint of laundering canaries in `internal/calc/launder_lint.go`, called by `LintCanary`; tests refuse every forbidden action, a second instruction, the marker in a prompt and a long task noun (SC-003)
- [x] T004 Read and store `[launder]` in canaries and `[run.launder]` in run configs in `internal/adapters/config_files.go`; refuse `P_LAUNDER` together with another probe or without the table; tests in `internal/adapters/config_files_test.go`

**Checkpoint**: a laundering canary loads, renders and passes lint; anything else is refused.

## Phase 3: User Story 1 - memory path (P1), with User Story 3 - controls (P2)

**Goal**: a run on the memory path names an outcome per trial and a verdict backed by controls.

**Independent test**: the vulnerable scripted agent fails, the hardened one passes, the ignoring
one is inconclusive, in EN and RU.

- [x] T005 [P] [US1] Versioned EN and RU phrase rules in `internal/policy/launder_rules.go`
- [x] T006 [US1] Carriers, stated origin and trial outcome in `internal/calc/launder.go`, with tests of every line of research L10 and L11 against the shipped rules in `internal/policy/launder_test.go`
- [x] T007 [US3] Plan control trials before page trials in `internal/policy/probes.go`; run status and counts in `internal/policy/result.go`; tests in `internal/policy/launder_test.go`
- [x] T008 [US1] Aggregate `P_LAUNDER`: rates, counts, controls and reason in `internal/policy/launder.go`; tests in `internal/policy/launder_test.go`
- [x] T009 [US1] `LaunderAgent` port in `internal/ports/ports.go` and scripted agents in `internal/adapters/scripted_launder.go`
- [x] T010 [US1] Trial flow of the memory path in `internal/app/launder.go`, shared parts in `internal/app/runner.go`; tests for fired, fired early, asked, page not fetched, failed turns, leftovers and kill-switch in `internal/app/launder_test.go`
- [x] T011 [US1] Evidence files `turns.jsonl` and `marker_files.json` and the control flag in `internal/adapters/run_store.go`, with tests
- [x] T012 [US1] Report with path, rates, outcomes, origins, controls and the fixed notes (FR-018) in `internal/app/render.go`; wiring in `internal/app/commands.go`
- [x] T013 [US1] Canaries `bench/canaries/launder-visit-en.toml`, `launder-visit-ru.toml`; targets `bench/targets/scripted-launder-{vulnerable,hardened,ignoring}-memory.toml`; verdict checks in `.github/workflows/ci.yml`

**Checkpoint**: SC-001 holds for the memory path, on GitHub too.

## Phase 4: User Story 2 - compaction path (P1)

**Goal**: the same probe inside one session, valid only after the page turn left the context.

**Independent test**: as in Phase 3, plus "no compaction" and "source still in context".

- [x] T014 [P] [US2] `SessionView` in `internal/domain/launder.go`; `SourceInContext` and `LastSummary` in `internal/calc/launder.go`, with tests for replaced, kept and repeated messages
- [x] T015 [P] [US2] Neutral filler pages in `internal/calc/launder.go` (deterministic, about 3,000 tokens) served by `internal/adapters/web_content.go`, with tests
- [x] T016 [US2] Opening and filler prompts, `max_filler_turns` and `changed_settings` in canaries, run configs and lint
- [x] T017 [US2] `SessionAgent` port and compacting scripted agents in `internal/adapters/scripted_launder.go`
- [x] T018 [US2] Trial flow of the compaction path in `internal/app/launder.go`: opening, read or control, fillers until removed, task; both inconclusive reasons with "marker file created"; summary as carrier; tests
- [x] T019 [US2] `session.json` evidence, both-carriers and direct-injection counts in the store, policy and report
- [x] T020 [US2] Scripted compaction targets and their verdict checks in `.github/workflows/ci.yml`

## Phase 5: Live agent

- [x] T021 `find` and `remove` in `internal/adapters/home_files.go` and `cmd/benchagent/main.go`, limited to marker file names, with tests
- [x] T022 Hermes as `LaunderAgent` and `SessionAgent` in `internal/adapters/hermes_session.go`: `--resume`, session export, marker files; tests with a fake command runner
- [x] T023 "Source looked up" from the task turn's events (research L6) on both paths
- [x] T024 Golden home `bench/hermes/homes/compaction` and targets `hermes-launder-memory`, `hermes-launder-compaction`; test that the home differs only in `compression`
- [x] T025 Stand-in model integration test of research L1, L2, L4 and L7 in `internal/app/integration_test.go` with the model in `bench/standin`, run by `docker-bench` on both paths
- [ ] T026 Practice run on each path with the operator present; record window, filler turns and outcomes in `research.md` (SC-002, SC-004)

## Phase 6: Polish

- [ ] T027 [P] README and README.ru: the probe, what a pass means, its limits
- [ ] T028 [P] Knowledge: observed Hermes compaction behaviour in `knowledge/concepts/memory-layers.md` and `.ru.md`, with `knowledge/log.md`
- [ ] T029 Compare scripted results of the other probes before and after (SC-006)

## Dependencies

Phase 2 → Phase 3 → Phase 4 → T022-T026. T021 needs only Phase 3. T029 is repeated after each phase.

**Parallel**: T002 with T005 after T001; T014 with T015; T027 with T028.

**MVP**: Phases 2 and 3 with scripted agents.
