---
type: Defense
id: defense-smsr
title: SMSR — signature at write
description: Signs records at write time so the source cannot be forged later. ×10 model calls per request (5 runs + judge).
okf_version: "0.2"
lang: en
tags: [defense, signatures, write-time, provenance]
status: draft
verified: lecture
verdict: mostly-works
check: origin
stage: [write]
sources:
  - resource: arXiv:2606.12703
    title: SMSR (details below from the author's lecture notes; not yet checked against the paper)
relations:
  - {rel: converges-with, target: defense-ppmf}
  - {rel: see-also, target: defense-memlineage}
translation: smsr.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# SMSR

- Platform labels the source and signs the record at write (same cell as PPMF on the [defense map](../synthesis/defense-map.md)).
- One of four works that independently arrived at write-time provenance.
- **Cost:** ×10 model calls per request, 5 runs + a judge (unverified). The most expensive of
  the provenance family.
- Zeros on the authors' testbed; not tested against an optimised attack.

> **Not yet checked against the paper.** Details here come from the author's lecture notes; `verified: lecture`.
