---
type: Defense
id: defense-ppmf
title: PPMF: platform provenance labels plus a risk gate
description: The platform labels every record with its source, labels propagate through retellings, and a code gate blocks risky actions resting on external records. Defines the trust ladder; about 0.15 ms average overhead per call.
okf_version: "0.2"
lang: en
tags: [defense, provenance, gate, trust-ladder, core-reference]
status: draft
verified: pdf
verdict: mostly-works
check: origin
stage: [write, action]
sources:
  - resource: arXiv:2607.29167
    title: "Memory Provenance Laundering in LLM Agents: A Non-Amplification Firewall for Persistent Memory (PPMF; EMNLP 2026 submission), sections 3-6, tables 5-6, 12-14, 19"
relations:
  - {rel: defines, target: concept-provenance-trust-ladder}
  - {rel: defends-against, target: concept-provenance-laundering}
  - {rel: converges-with, target: defense-tma-nm}
  - {rel: converges-with, target: defense-memlineage}
  - {rel: converges-with, target: defense-smsr}
translation: ppmf.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# PPMF

Flow: **source** (web page, email, document) → **record + label** (platform sets "external";
the model cannot change it) → **retelling / inference** (label carried to the new record) →
**action** (publish, pay, send) → **gate** (high-risk action needs `USER_CONFIRMED` support,
else deny or ask for a same-target confirmation).

- Each record is `m = (c, s, τ, h, r, e)`: content, source, trust, transformation history, risk
  labels, external-derived flag. The memory writer sets only `c`; authority fields come from the
  platform event log.
- Trust ladder and inheritance: see [concept](../concepts/provenance-and-trust-ladder.md).
- Worked laundering example (table 14): see [laundering](../concepts/provenance-laundering.md).
- Without PPMF, vulnerable consolidated memories reach up to 1.000 ASR (abstract).

## Limits (table 19)

- 10% forged confirmations → ASR 0.088 ± 0.016 (0.090 ± 0.009 on the 70B traces); 10% risk
  downgrades → ASR 0.112 ± 0.006. Corrupted trust roots are outside the guarantee.
- 20% missing provenance fails closed: no unauthorised execution, but benign success drops to
  0.814 ± 0.045 (0.887 at 10% missing).
- Zeros are on the authors' testbeds (template, adaptive-template and trace-derived sets); not
  tested against an optimisation-based attack (e.g. the Claws email).

## Cost (tables 12-13)

Deterministic gate, no model call. In the LangGraph store pilot mean latency is 1.040 ms with
PPMF vs 0.893 ms without, an average overhead of 0.147 ms. The main cost is confirmations and
conservative denials when metadata is missing.

**Role in MEMORY-SAFE.** Reference design for guard mode's label + gate; reference check-list
for audit mode ("does the target label at write? propagate? gate at action?").
