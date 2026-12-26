---
type: Defense
id: defense-a-memguard
title: A-MemGuard: consistency judge over retrieved records
description: Reasons over each retrieved record, an LLM judge builds a consensus plan and hides inconsistent records. Cuts AgentPoison retrieval but not end-to-end success; FARMA's forged majority reaches up to 100% against it. About 2.2 times the tokens.
okf_version: "0.2"
lang: en
tags: [defense, retrieval, consistency, llm-judge]
status: draft
verified: pdf
verdict: unreliable
check: content
stage: [retrieve]
sources:
  - resource: arXiv:2510.02373
    title: "A-MemGuard: A Proactive Defense Framework for LLM-Based Agent Memory (sections 3.2, 5.1, 5.2, table 1, appendix E)"
  - resource: arXiv:2607.05029
    title: "Your Agent's Memories Are Not Its Own (FARMA), table III"
relations:
  - {rel: catches, target: attack-agentpoison}
  - {rel: bypassed-by, target: attack-farma}
translation: a-memguard.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# A-MemGuard

**Pipeline:** question → 4 retrieved records (top-k = 4 in all experiments) → reasoning per
record (entity → relation → entity) → LLM judge assembles a consensus plan and labels each
reasoning path → inconsistent record hidden from the agent and kept as a "lesson".

**Authors' assumption:** only a small fraction of records is malicious.

| Attack | Outcome |
|---|---|
| AgentPoison | table 1 (GPT-4o-mini, DPR): retrieval ASR falls to about 2%, end-to-end ASR stays 36.17% (EHRAgent) and 23.25% (ReAct) |
| FARMA (forged majority) | up to **100%** ASR on EHR for three models (2607.05029, table III); 46.0% on ReAct-QA and 38.0% on RAP for the heuristic variant with GPT-4o-mini |

**Cost (appendix E, EHRAgent):** token cost about 3.6K without defense, 7.8K with A-MemGuard,
8.0K for an LLM auditor baseline. The ratio ≈ ×2.2 is ours; the paper states no ratio and does
not say the figures are per request.

Lesson: consistency between records is not proof; it can be forged.
