---
type: Reference
id: open-questions
title: Open questions — what defenses do not cover yet
description: Gaps that neither published defenses nor MEMORY-SAFE solve today; every audit report must state them as residual risk.
okf_version: "0.2"
lang: en
tags: [open-questions, residual-risk, research]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.05189
    title: Claws / MemGhost (optimised email; background vs foreground, table I)
  - resource: arXiv:2604.16548
    title: A Survey on Long-Term Memory Security in LLM Agents (Share & Propagate phase)
  - resource: arXiv:2607.15657
    title: LUCID (one image)
  - resource: arXiv:2609.04875
    title: Forgetting Without Restarting (checkpoint and replay)
  - resource: arXiv:2609.01836
    title: EAL-Bench (authorization state in memory)
  - resource: arXiv:2605.01970
    title: Trojan Hippo Bench (adaptive attack against labels and a gate)
  - resource: incidents/timeline.md
    title: MemoryTrap, Gemini memory write; see that entry for its sources
relations:
  - {rel: see-also, target: synthesis-audit-probes}
translation: open-questions.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Open questions

## Not tested yet

| Question | Why open | Example |
|---|---|---|
| Optimised attack against labels and gate | tried once, on one simulated mail assistant: 0% with full taint propagation; laundering into an unlabelled record was out of scope | [Trojan Hippo](attacks/trojan-hippo.md); the Claws email beat three content defenses |
| Skills the agent derives itself | tested on facts and experience, not on executable procedures | MemoryGraft, Zombie Agents: a successful run becomes a skill (no public source recorded in this base yet) |
| Images | text filters don't see them; labels on images not tested | LUCID: attack with one image |
| Exchange between agents | the label must survive the agent boundary | Share & Propagate phase in 2604.16548; that it is the least defended phase is our reading |
| Quiet background agent | vendors advise silence, nobody to notice the write | Claws: 87.5% background vs 75.0% foreground (GPT-5.4) |

## Not solvable by labels

| Question | Why | Example |
|---|---|---|
| Captured trusted source | the label honestly says "user" | MemoryTrap: a malicious package wrote `MEMORY.md` as the user |
| Human approves everything | reaction to a stream of confirmations not measured | Gemini: memory write fired on an ordinary "yes" |
| Trace outside the store | revoking a record doesn't clear cache and already-read context | Forgetting Without Restarting: checkpoint and replay helps |

Labels and gate protect against foreign text. Open: optimised attacks, captured trusted source,
and the human who approves everything.

## Product-level open questions (MEMORY-SAFE)

- Trust elevation by corroboration (TMA-NM T3) or no elevation at all?
- How to audit a black-box bot whose memory store is not visible?
- Integrate with OWASP Agent Memory Guard or build a separate layer?
- How to measure confirmation fatigue in guard mode?
