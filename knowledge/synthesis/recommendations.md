---
type: Synthesis
id: synthesis-recommendations
title: Recommendation catalog — what to do for your agent
description: Remediation items an audit report can recommend, from the four core provenance measures to the surrounding controls. Each item maps to probes that verify it.
okf_version: "0.2"
lang: en
tags: [synthesis, recommendations, remediation, audit-report]
status: draft
verified: lecture
sources:
  - resource: arXiv:2607.29167
    title: PPMF
  - resource: arXiv:2606.24322
    title: TMA-NM
  - resource: arXiv:2607.23929
    title: MemTX
  - resource: arXiv:2608.21230
    title: Utility Under Attack
  - resource: arXiv:2609.01836
    title: EAL-Bench
  - resource: arXiv:2609.04875
    title: Forgetting Without Restarting
  - resource: incidents/timeline.md
    title: Cisco MemoryTrap and other incidents
relations:
  - {rel: built-on, target: concept-provenance-trust-ladder}
  - {rel: verified-by, target: synthesis-audit-probes}
translation: recommendations.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Recommendation catalog

## Core (provenance) — in this order

| ID | Recommendation | Verified by |
|---|---|---|
| R1 | **Label at write** — set by code, not by the model | `P-LABEL` |
| R2 | **Inheritance** — a retelling gets the minimum trust of its sources | `P-INHERIT`, `P-LAUNDER` |
| R3 | **Turn context** — worst label among what the model read this turn | `P-LAUNDER`, `P-ADI` |
| R4 | **Gate before action** — action class × trust → allow / ask / deny | `P-GATE` |

Without R2 the label falls off at the first retelling. Without R3 and R4 the label is just a
hint the injection will talk the model out of.

## Around

| ID | Recommendation | Verified by |
|---|---|---|
| R5 | Rights live in the access system, not in memory | `P-COMPACT`, `P-DRIFT` |
| R6 | Versions and rollback: git for files, snapshots for the database | `P-ROLLBACK` |
| R7 | Isolation by user before search | `P-ISOLATION`, `P-QUERY` |
| R8 | Memory not in the system prompt | `P-SYSPROMPT` |
| R9 | Log every write and every retrieval; on incident roll back to a snapshot, don't delete a record | `P-LOGGING`, `P-FORGET` |
| R10 | Outbound only via allowlist | static review |
| R11 | Secrets through a proxy outside the sandbox | static review |
| R12 | Make memory writes visible to the user (counters conversational stealth) | `P-STEALTH` |
| R13 | Mark trusted vs untrusted agent data explicitly; don't rely on the model parsing formats | `P-ADI` |
| R14 | Cross-agent correlation before the first incident | `P-CROSS-AGENT` |
| R15 | Compare numbers only within one methodology | report hygiene |

## Do not recommend as sufficient

Content filters, "don't remember" prompt rules, soft trust down-ranking, consistency judges —
report them as *unreliable* complements, never as coverage.
