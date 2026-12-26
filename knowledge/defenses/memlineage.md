---
type: Defense
id: defense-memlineage
title: MemLineage — signatures and an append-only lineage journal
description: Records are signed and their lineage kept in a journal that cannot be rewritten; risky actions are allowed only when they rest on records of the required trust level. Gate < 1 ms.
okf_version: "0.2"
lang: en
tags: [defense, signatures, append-only, lineage, provenance]
status: draft
verified: lecture
verdict: mostly-works
check: origin
stage: [write, store, action]
sources:
  - resource: arXiv:2605.14421
    title: MemLineage (details below from the author's lecture notes; not yet checked against the paper)
relations:
  - {rel: converges-with, target: defense-ppmf}
  - {rel: see-also, target: defense-smsr}
translation: memlineage.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MemLineage

- Signatures plus a journal that cannot be rewritten.
- Part of the "action allowed only on records of the required trust level" cell of the [defense map](../synthesis/defense-map.md).
- Gate in code, < 1 ms, no model call (unverified).
- Zeros reported on the authors' testbed; not tested against an optimised attack.

**Design note.** Append-only + supersede has edge cases. The secure-agent-kernel experience: if
a correcting record is forged so its signature fails, the superseded record **silently comes
back**, because nobody read the reference. Regression-test supersede chains.

> **Not yet checked against the paper.** Details here come from the author's lecture notes; `verified: lecture`.
