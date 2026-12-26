---
type: Defense
id: defense-memaudit
title: MemAudit (and DREAM) — post-hoc search for culprit records
description: After harm is observed, causal attribution and a consistency graph find the poisoned records. On MINJA-poisoned memory with GPT-4o, attack success falls 70% to 0% (QA) and 83.3% to 0% (RAP). Works only for detected failures and while poisoning is not dense.
okf_version: "0.2"
lang: en
tags: [defense, post-hoc, forensics, causal-attribution, store]
status: draft
verified: pdf
verdict: unreliable
check: content
stage: [store]
sources:
  - resource: arXiv:2605.23723
    title: "MemAudit: Post-hoc Auditing of Poisoned Agent Memory via Causal Attribution and Structural Anomaly Detection"
  - resource: arXiv:2610.13267
    title: "Forgetting is Not Always Bad: A Neuro-Inspired Memory Repair Mechanism for Poisoned LLM Agents (DREAM)"
relations:
  - {rel: mitigates, target: attack-minja}
  - {rel: bypassed-by, target: attack-farma}
  - {rel: informs, target: synthesis-audit-probes}
translation: memaudit.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MemAudit (05.2026)

Different philosophy: not prevention but forensics, *which records are to blame* once harmful
behaviour has happened.

1. **Counterfactual memory influence score (CMIS):** causal contribution of each record to the
   harmful output.
2. **Memory consistency graph (MCG):** structurally anomalous records against the rest of the store.

**Results on MINJA-poisoned memory (table 1, attack success after removing flagged records):**
GPT-4o QA 70% → 0%, RAP 83.3% → 0%. Not uniform across backbones: QA with GPT-4o-mini 50% → 0%,
with DeepSeek 70% → 10%; RAP reaches 0% on all backbones. Baselines are random deletion,
retrieval frequency and nearest-neighbour contradiction.

**Limits (stated by authors):** designed for post-hoc auditing, not real-time prevention; cannot
address failures that are never detected; repair becomes less effective as poisoning gets dense.

DREAM (2610.13267) sits in the same cell of the defense map ("find culprit records and repair"):
a training-free repair that selectively forgets poisoned memories; not analysed here.

**Relevance to MEMORY-SAFE audit mode.** The methodology (counterfactual influence, consistency
graph) is a candidate for the *forensic* stage of an audit when the client gives a memory dump.
Remember the gap: "roll back everything from a compromised source" has no ready solution;
provenance labels make it possible.
