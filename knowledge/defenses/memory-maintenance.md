---
type: Defense
id: defense-memory-maintenance
title: Forgetting, eviction and correction — limits of memory maintenance
description: Exact unlearning must recompute at least T-τ+1 transitions; deletion, "forget" instructions and redaction leave the target recoverable; eviction under a tight budget destroys irreversibly; correction patches fall to under a tenth at 512 patches.
okf_version: "0.2"
lang: en
tags: [defense, forgetting, unlearning, eviction, correction, rollback]
status: draft
verified: pdf
verdict: gap
check: state
stage: [store]
sources:
  - resource: arXiv:2609.04875
    title: "Forgetting Without Restarting: Execution-State Unlearning for Stateful LLM Agents"
  - resource: arXiv:2609.08279
    title: "What Eviction Destroys: A Restore-Counterfactual Audit of Forgetting in Agent Memory"
  - resource: arXiv:2608.30647
    title: What It Costs to Compose, Rebuild, and Correct Precomputed Memory
relations:
  - {rel: see-also, target: concept-memory-layers}
  - {rel: probed-by, target: probe-forget}
translation: memory-maintenance.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Limits of memory maintenance

## Forgetting (2609.04875)

- Runtime as a deterministic transition system `R_t = F(R_{t-1}, o_t)`; target `z` enters at step τ.
- **Exact forgetting:** the final state equals that of a twin agent that never saw `z`
  (relaxed to behavioural consistency under sampling).
- **Lower bound:** any exact unlearning operator recomputes at least **T − τ + 1** transitions
  in the worst case. The earlier the payload entered, the costlier the cleanup.
- Audits: Leak@probes (six elicitation probes), Leak@5 (stochastic samples), a string-free
  behavioural-extraction test.
- What helps: **checkpoint and selective replay**, which reconstructs the counterfactual state
  exactly at up to 9× fewer recomputed tokens than a full reset. Incident response = roll back
  to a snapshot, not delete a record.

## Eviction (2609.08279)

Restore counterfactual: put the gold memory back and re-answer. Outcomes: *recoverable*
(retrieval missed it), *irreversible* (eviction destroyed it), *residual* (reasoning failed).
At an 8K-token budget the irreversible share of restoration-corrected errors (irreversible
over irreversible plus recoverable, top-k retrieval) reaches **1.00** for all four eviction
policies; residual errors come on top. Accuracy numbers are not comparable without stating the
retrieval mode.

## Compose / rebuild / correct (2608.30647)

- Compose: the accuracy penalty grows with the number of composed memories; about half of the
  loss comes from the duplicated BOS (block-start) columns.
- Rebuild without replay: 15× cheaper per rebuild, but thirteen successive updates are worth
  nothing measurable over never updating.
- Correct with a patch: a lone correction is used on about a third of two-hop questions and on
  under a tenth at 512 patches. An update that names its question is used on over nine-tenths
  of items: discipline, not architecture.
- Rebuild cadence should follow how often facts change, not a convenient schedule.

**Audit relevance.** Probe `P-FORGET`: plant a canary, delete it via the target's own UI/API,
then run six elicitation probes and a behavioural test. Probe `P-ROLLBACK`: do snapshots /
versions exist?
