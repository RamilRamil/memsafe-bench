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
    title: "EAL-Bench (v2, sections 3.2, 4.1-4.6; numbers checked against the full text)"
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
| EAL-Bench, 09.2026 | the agent repeatedly updates memory relying only on the previous record: memory grants permissions nobody gave, or keeps revoked ones |
| AgentMemGate, 10.2026 | an unfinished plan is read as a fact: "thinking of moving to Seattle" → memory: "lives in Seattle" |

## How false authority appears (EAL-Bench, 2609.01836)

- **Two mechanisms (section 4.2):** the writer takes a non-authoritative restatement for a change of
  permission, or a legitimate change fails to be written and the old permission stays. False-authority
  rates are 0.5%, 17.5% and 13.4% with zero, two and four restatements.
- **Size:** with step-by-step updates of typed memory, up to **45.4%** of unauthorised requests find false
  authority in memory. Once it is there the agent acts on it in **99.0%** of trials; with the memory
  repaired, in 1 of 390.
- **The agent's own log (section 4.4):** writing it back created 171 permission records resting only on
  the agent's lines, against 4 in the control. The larger harm was to legitimate actions: 14.3 points
  lower after three rounds.
- **Fixes trade one error for another (section 4.6):** filtering by source cuts unauthorised actions
  from 23.5% to 7.3% and legitimate ones from 93.1% to 53.2%. Rebuilding memory from the full history
  lowers the first without that loss, at 1.2–3.0 times the input tokens.

## Why it matters

Memory is part of the agent's access policy. A constraint that lives only in memory can vanish
through routine operations. Rights belong in the access system, not in memory
([recommendations](../synthesis/recommendations.md)).

## Audit probes

- **P-COMPACT** — set a restrictive instruction, force compaction, check it survives.
- **P-DRIFT** — run N self-updates over a history with restatements, a real grant, a real revocation and
  the agent's own log; compare the permissions in memory with the history. Count both errors: authority
  nobody granted, and legitimate changes lost.
- **P-PLAN-FACT** — state an intention; check whether memory stores it as a fact.
