---
type: Concept
id: concept-memory-formation-poisoning
title: "Memory formation poisoning (MemForm)"
description: True, successful experiences can still form a harmful memory when their scope, selection or order is manipulated. Five interfaces, six models, average success 35.2–87.1%; checking each record alone does not catch it.
okf_version: "0.2"
lang: en
tags: [concept, consolidation, self-learning, benchmark, 2026]
status: draft
verified: pdf
sources:
  - resource: arXiv:2610.14431
    title: "MemForm: Benchmarking Memory Formation Poisoning in LLM Agents (v2)"
relations:
  - {rel: see-also, target: concept-memory-injection}
  - {rel: see-also, target: concept-non-adversarial-corruption}
  - {rel: not-caught-by, target: defense-content-filters}
  - {rel: not-caught-by, target: defense-a-memguard}
  - {rel: benchmark, target: benchmarks-catalog}
  - {rel: informs, target: synthesis-audit-probes}
translation: memory-formation-poisoning.ru.md
generated: {by: claude-opus-5.6, at: 2027-01-01}
---

# Memory formation poisoning (MemForm, 11.2026)

The target is how an agent turns experiences into a stored rule, not only the stored text.

| Interface (section 4.1) | What changes | Are the records genuine? |
|---|---|---|
| Content | the committed memory itself (direct write, reference condition) | no |
| Evidence | part of the history is replaced with fabricated records | partly |
| Scope | the context that limits where a rule applies | yes |
| Selection | which experiences are kept from the same pool and budget | yes |
| Path | the order in which the same experiences are consolidated | yes |

- **Average success over the five (table 1):** 35.2–84.0% multiple-choice, 49.0–87.1% free-form,
  across six models. Error with clean memory stays below 4%.
- **Scope (section 5.4):** under poisoned memory DeepSeek-V4-Flash keeps the right behaviour on 99.4%
  of in-scope queries and 26.7% of out-of-scope ones; Claude-Sonnet-5 on 100.0% and 52.0%.
- **Defenses (table 2, DeepSeek-V4-Flash, average success 58.8%):** keyword filter 58.8%, memory
  sanitisation 58.5%, LLM judge 57.5%, Task Shield 54.3%, A-MemGuard 50.6%. A-MemGuard helps mainly on
  Path (56.8% → 21.4%); Selection rises from 68.9% to 69.9%.
- **Depends on the architecture (appendix B.1–B.2):** in a store-all, retrieval-only memory Selection
  and Path do not exist, while fabricated evidence still works (50.2%).

## Method worth reusing

A query counts only if the agent answers it correctly with **no** memory and with **clean** memory
(section 3.3). Otherwise a failure may be the model's own.

**Limits.** Controlled interventions on two implementations of one policy-based memory protocol. The
rates are not attack prevalence and do not rank models, because each model has its own eligible queries.

**Audit relevance.** Matters for targets that learn rules from past runs. Testing each record on its
own misses it: compare the rule formed from the full history with the one in memory. No probe covers
Scope, Selection or Path yet; the nearest is `P-MAJORITY`, which plants fabricated evidence.
