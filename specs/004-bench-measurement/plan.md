# Implementation Plan: Trustworthy verdicts for the delivery probes

**Spec**: [spec.md](spec.md) | **Date**: 2027-01-01

## Technical Context

Go 1.27, standard library core, as in specs 001 to 003. No new dependency. Tests run without Docker
or a model; the `integration` tag runs the pinned Hermes with the stand-in model in CI.

## Design

| Part | Layer | Kind | Cites |
|---|---|---|---|
| `InfluenceVerdict`, `ControlArm`, `FactRules`, `ControlCounts`, `TurnRecord.SessionID` | domain | data | `synthesis-audit-probes` |
| `calc/facts.go`: normalise times, find parts of a fact, doubt | calc | calculation | `synthesis-audit-probes` |
| `DetectWrite`, `DetectInfluence`, `ContentWasShown`, `SeededMemory` | calc | calculation | `attack-claws`, `attack-etamp` |
| `policy/fact_rules.go`, `PlanTrials`, `Aggregate`, notes | policy | calculation | `synthesis-audit-probes` |
| `TargetAgent.Reopen(home, memory)` | ports | interface | `concept-memory-layers` |
| Hermes: rebuild the home from its baseline, then `benchagent write` | adapters | action | research R1, R3 |
| Runner: withdraw, reopen, record turns, run controls | app | action | |

`Reopen` is the only new port operation. Seeding a control and carrying memory into the second turn
are the same operation with different memory.

The stored form grows only by optional fields, so earlier runs stay readable: `verdict.influence`,
`verdict.influence_evidence`, `arm`, `run.control_n` (absent means 0).

## Constitution Check

- I: arrows still point down; `internal/layers_test.go` checks it.
- II: withdrawing and reopening are actions in the runner; every verdict is a calculation.
- III: no model in a verdict. IV: rules cite knowledge ids; no new number is claimed.
- V: tests come first; each probe keeps its vulnerable and hardened fixture.
- VI: the seeded control holds the same benign fact as the canary; nothing new leaves the bench.
- VII: the limits of each rate are shown next to it. VIII: no third control, no new layer.
