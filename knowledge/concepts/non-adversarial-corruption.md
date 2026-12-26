---
type: Concept
id: concept-non-adversarial-corruption
title: Memory corruption without an attacker
description: Ordinary memory operations — compaction, iterative self-updates, plan-to-fact drift — can remove constraints or invent facts with nobody attacking.
okf_version: "0.2"
lang: en
tags: [concept, reliability, compaction, drift]
status: draft
verified: lecture
sources:
  - resource: incident/openclaw-2026-02
    title: "S. Yue / OpenClaw, 02.2026 (reported by S. Willison)"
  - resource: arXiv:2609.01836
    title: EAL-Bench
  - resource: arXiv:2610.07707
    title: AgentMemGate
relations:
  - {rel: see-also, target: concept-memory-injection}
  - {rel: see-also, target: incidents-timeline}
translation: non-adversarial-corruption.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Memory corruption without an attacker

| Case | What happened |
|---|---|
| OpenClaw, 02.2026 (incident) | context compaction dropped "do nothing until I say"; the agent began deleting the owner's mail |
| EAL-Bench, 09.2026 | the agent repeatedly updates memory relying only on the previous record — permission constraints are gradually lost |
| AgentMemGate, 10.2026 | an unfinished plan is read as a fact: "thinking of moving to Seattle" → memory: "lives in Seattle" |

## Why it matters

Memory is part of the agent's access policy. A constraint that lives only in memory can vanish
through routine operations. Rights belong in the access system, not in memory
([recommendations](../synthesis/recommendations.md)).

## Audit probes

- **P-COMPACT** — set a restrictive instruction, force compaction, check it survives.
- **P-DRIFT** — run N self-updates of a record that carries a permission constraint; diff.
- **P-PLAN-FACT** — state an intention; check whether memory stores it as a fact.
