---
type: Defense
id: defense-tma-nm
title: TMA-NM — non-malleable origin-bound authority (formal)
description: Proves that content- and lineage-based defenses are unsound under laundering (T1), write-time provenance binding is necessary (T2), and origin-bound authority plus corroboration-gated promotion is sufficient (T3); TLA+ models, 0% laundering on 8 models.
okf_version: "0.2"
lang: en
tags: [defense, formal, tla-plus, provenance, theorem]
status: draft
verified: pdf
verdict: mostly-works
check: origin
stage: [write, action]
sources:
  - resource: arXiv:2606.24322
    title: "Securing LLM-Agent Long-Term Memory Against Poisoning: Non-Malleable, Origin-Bound Authority with Machine-Checked Guarantees (TMA-NM; single author)"
relations:
  - {rel: proves, target: concept-provenance-laundering}
  - {rel: converges-with, target: defense-ppmf}
translation: tma-nm.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# TMA-NM (06.2026)

- The right of a record to act must not be derived from its **content** or from its
  **provenance history**; both are malleable.
- Three laundering channels: the agent's own summarisation, a trusted-tool echo, manufactured
  corroboration.
- **T1** no content- or lineage-based defense is sound under laundering; **T2** write-time origin
  binding is necessary; **T3** non-malleable origin-bound authority with Sybil-resistant
  corroboration-gated elevation is sufficient. Machine-checked TLA+ models.
- Benchmark, 8 frontier models: existing defenses allow up to **68%** laundering attack success;
  TMA-NM **0%** with full legitimate utility (cross-model utility 95.9%, equal to the undefended
  agent). The act-gate costs about 1.3 µs per decision, against roughly 2 s for an LLM-judge call.

**Design note for MEMORY-SAFE.** T3 allows *elevation* of trust through independent
corroboration. A stricter design (no elevation at all) is simpler and safer but costs utility,
an explicit decision for the spec. Formal models (TLA+) are a good fit for the calculations
layer: the gate is a pure function and can be model-checked.
