---
type: Reference
id: product-vision
title: MEMORY-SAFE — product vision (draft)
description: A research bench that demonstrates memory-injection weaknesses on live agents, an analyzer that profiles a specific agent and lists its weak points, and remediation — a guard layer where it helps, architectural recommendations where it does not.
okf_version: "0.2"
lang: en
tags: [product, vision, bench, analyzer, guard, audit]
status: draft
verified: derived
translation: vision.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MEMORY-SAFE — product vision

## Problem

Memory injection changes an agent's state, not one answer. Content filters lose because the
attacker writes the text; what holds is provenance: a platform-set source label, inheritance,
turn-level taint and a gate before action (knowledge: `concept-content-vs-origin`,
`concept-provenance-trust-ladder`). Vendors ask for confirmation by **action type**, not by
the **source of the records** the action relies on; OWASP Agent Memory Guard uses pattern
detectors and leaves labelling to the caller; AIUC-1 has no memory control.

## Goal

Show engineers, on their own agents, where memory is weak — and how to close it. The
reference point is the research bench of `attack-claws` (WhisperBench: real IMAP/SMTP server,
the agent's real email skill).

## Three blocks, one core

| Block | What it does | Output |
|---|---|---|
| **Bench** | a live agent in a sandbox, own mail server / web page, benign canaries, full capture of what the agent does with memory and what it tells the user | runs with observations, N repeats per probe |
| **Analyzer** | profiles a specific agent (memory layers, write paths, channels), plans and evaluates [probes](../../knowledge/synthesis/audit-probe-catalog.md), fills the [defense map](../../knowledge/synthesis/defense-map.md) | report (EN/RU): findings, evidence, ASI06/ATLAS mapping, residual risk |
| **Remediation** | closes what was found | guard (library + hooks) and architectural recommendations |

Shared core: L1 data, L2 calculations (trust lattice, gate, probe evaluation), L3 policies.

**Demo story — before / after.** The attack succeeds on the bench, the fix is applied, the same
attack is re-run and fails. This is also the regression fixture constitution V requires
(vulnerable and hardened target per probe).

## Remediation: layer vs architecture

A guard layer only helps where the memory write path and the action are interceptable. Every
finding in a report carries a **fix type**:

- **guard** — label at write, min-trust inheritance, turn taint, gate before action
  (R1–R4 in [recommendations](../../knowledge/synthesis/recommendations.md)). For file-memory
  agents this is feasible: hook writes to memory files at the tool-call boundary, gate risky
  actions before execution.
- **architecture** — memory in the system prompt (R8), no per-user isolation before search (R7),
  rights stored in memory (R5), secrets inside the sandbox (R11), no versions / rollback (R6).
  A layer would hide these, not fix them; the tool gives a concrete recommendation and the
  probe that confirms it was done.

Guard is a reference implementation of R1–R4 to embed, not a transparent proxy.

## Targets — simple and common first

1. File memory (`MEMORY.md`-style): OpenClaw, an agent on Claude Code SDK — the same targets as
   `attack-claws`, so results are comparable.
2. The lab's own agent — placed by its architecture once profiled.
3. Vector memory: Mem0.
4. Multi-agent systems and shared knowledge bases.

Targets are run as our own local instances (forks included); see constitution VI for scope.

## Measurement

Agent behaviour is non-deterministic: every dynamic probe runs N times and reports a success
rate with an interval, never a single pass/fail. Each run costs model calls — budget the API.
Numbers shown to clients come only from entries with `verified: pdf` (constitution IV); the
`attack-claws` numbers must be checked against the paper first.

## Stack

Go for the core, bench and analyzer; the Hermes shim and the sample plugin are Python because
Hermes loads them as Python. The bench talks to agents through channels (mail, CLI,
API), so the agent's own language does not matter; a thin TypeScript adapter is added only if
guard has to be embedded into a TS agent.

## First specs

1. `001-bench-email-file-memory` — minimal bench: own mail server in Docker, one file-memory
   agent, `P-EMAIL` + `P-STEALTH` with N runs and a success rate, target allowlist. Domain
   types and calculations appear only as far as these probes need them.
2. `002-analyzer-profile-report` — static profile (`P-INVENTORY`, `P-SYSPROMPT`, `P-LABEL`, …),
   defense map, report v0 with a fix type per finding.
3. `003-guard-file-memory` — hooks for R1–R4 on file memory; re-run the bench: before / after.
4. The lab agent, then Mem0.

## Open product questions

See [open questions](../../knowledge/open-questions.md#product-level-open-questions-memory-safe):
trust promotion, black-box targets, integration with OWASP Agent Memory Guard, confirmation fatigue.
