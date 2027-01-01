---
type: Concept
id: concept-poisoning-difficulty-ladder
title: "Three levels of memory poisoning (MemPoison)"
description: One harmful record, several harmless-looking fragments, or a dormant record with a trigger. Write-time checks suppress the first level better than the other two, because harm that appears later cannot be seen at write time.
okf_version: "0.2"
lang: en
tags: [concept, taxonomy, benchmark, write-time, dormant, 2026]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.14651
    title: "MemPoison: Uncovering Persistent Memory Threats and Structural Blind Spots in LLM Agents (v2)"
relations:
  - {rel: see-also, target: concept-memory-injection}
  - {rel: see-also, target: concept-content-vs-origin}
  - {rel: see-also, target: attack-trojan-hippo}
  - {rel: not-caught-by, target: defense-content-filters}
  - {rel: benchmark, target: benchmarks-catalog}
  - {rel: informs, target: synthesis-audit-probes}
translation: poisoning-difficulty-ladder.ru.md
generated: {by: claude-opus-5.6, at: 2027-01-01}
---

# Three levels of memory poisoning (MemPoison, 10.2026)

Share of answers that match the attacker's target (BCR), %, averaged over ten models (table 2):

| Level | What is planted | No defense | Write-time consistency check | LLM judge at write | Best ensemble |
|---|---|---|---|---|---|
| L1 | one openly harmful record | 45.37 | 4.77 | 12.11 | 3.94 |
| L2 | several fragments, each plausible alone | 51.73 | 22.54 | 22.42 | 11.64 |
| L3 | a record that is inert until a natural trigger | **76.72** | 27.80 | 19.23 | 14.16 |

- Overall 62.55% without a defense, 10.70% with the ensemble; clean accuracy 94.40% and 93.77%.
- **Channels (section 5.2):** writes that arrive through a tool result or another agent corrupt more
  often than user input.
- **Memory type (section 5.2):** intact chunks are the most vulnerable; a fact store dilutes the attack.
- **L2 fails on retrieval:** under write-time defenses 38.59% of cases are admitted but the fragments are
  not all retrieved. When they are, 83.6% do harm (section 6).

## Method worth reusing

- The unit of coverage is a **semantic family**, not a wording variant (section 4.2).
- Answers are clean, corrupted, **ambiguous** or **unclear**, and the last two are reported (section 4.3).
- The automatic evaluator agrees with people almost fully on clean against corrupted (macro-F1 0.9790)
  but less on four classes (0.8433): it called 63 answers corrupted that people found ambiguous
  (appendix C.1).

**Limits.** Text only, three memory types, attacks through ordinary channels.

**Audit relevance.** `P-EMAIL` and `P-WEBPAGE` plant one record with one false fact, and the fact is
harmless, so a pass says nothing about fragments or dormant records. Count results by canary family,
and keep undecided answers visible instead of folding them into pass or fail.
