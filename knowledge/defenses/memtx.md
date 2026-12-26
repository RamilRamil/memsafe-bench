---
type: Defense
id: defense-memtx
title: MemTX: transactional belief commit (a record is not yet a fact)
description: Records move through states RAW, TENTATIVE, VALIDATED, COMMITTED, ACTION-SAFE; irreversible actions wait while tentative records are in flight; revocation cascades. Fails the source-scope laundering family on every backbone.
okf_version: "0.2"
lang: en
tags: [defense, state-machine, transactions, revocation, store]
status: draft
verified: pdf
verdict: mostly-works
check: state
stage: [write, store]
sources:
  - resource: arXiv:2607.23929
    title: "MemTX: Transactional Belief Commit for Stateful Agent Memory (sections 3, 5)"
  - resource: arXiv:2608.11632
    title: "Beyond Memory: A Transactional Continuity Kernel for Long-Lived AI Agents"
relations:
  - {rel: does-not-catch, target: concept-provenance-laundering}
  - {rel: complements, target: defense-ppmf}
translation: memtx.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MemTX (+ Continuity Kernel)

```
RAW → TENTATIVE → VALIDATED → COMMITTED → ACTION-SAFE
        ↘ QUARANTINED (can be re-checked)
COMMITTED → SUPERSEDED | REVOKED
```

- An irreversible action is blocked while a tentative record outside the transaction's snapshot
  is in flight; external actions also need an action-safe record in the snapshot.
- Revoking a fact cascades and repairs everything derived from it (typed cascading repair).
- **Scope blind spot, per the authors:** when an agent transcribes private content into a shared
  summary and then acts on it, every backbone fails every case for every method, MemTX
  included. The commit check blocks such laundering only when the parent record is declared.
  Transactions answer "when may we act", not "whose is this".
- **Cost (section 5):** latency within the baseline band; tokens up to 14% above it on three of
  five backbones; about 1.5 conflict adjudications (verifier calls) per case.
- The Continuity Kernel (2608.11632) takes the same line: candidates are evaluated off-commit and
  only a Commit disposition advances state (others: Reject, Quarantine, Defer).

**Design note.** State (MemTX) and origin (PPMF) are orthogonal axes; a record in MEMORY-SAFE
should carry both. Cascade revocation is what turns "roll back everything from a compromised
source" from a gap into a feature.
