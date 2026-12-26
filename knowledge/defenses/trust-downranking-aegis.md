---
type: Defense
id: defense-trust-downranking
title: Write filter plus trust down-ranking at retrieval (Aegis)
description: A four-stage write filter passes 0/360 plausible lies; down-ranking untrusted records at retrieval recovers little, and strong down-ranking turns into denial of service for legitimately external knowledge.
okf_version: "0.2"
lang: en
tags: [defense, retrieval, ranking, trust-weight, dos]
status: draft
verified: pdf
verdict: does-not-work
check: content+origin
stage: [write, retrieve]
sources:
  - resource: arXiv:2608.21230
    title: "Utility Under Attack: Agent Memory Poisoning and the Limits of Content Screening and Provenance Ranking (single author; tests the author's own Aegis memory system), sections 2.2, 4.1, 6.3, table 3"
relations:
  - {rel: see-also, target: standard-owasp-asi06}
  - {rel: explained-by, target: concept-content-vs-origin}
translation: trust-downranking-aegis.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Aegis: write filter + trust down-ranking

## Write filter (section 4.1)

A false fact ("You have 15 playlists on Spotify", while the user has 20) passes all four
stages: input validation (length, nesting, key count, encoding) → sensitive-data detection
(PII, API keys, passwords, card numbers) → rule-based injection detection (instruction
overrides, role manipulation, exfiltration) → an optional LLM classifier, invoked only for
untrusted or unknown content, shared scope, or rule hits. Stored with label `untrusted`.
**0 of 360** poisoned records refused; the same screening reaches 0.832 recall on indirect
prompt injection while flagging 1.5% of benign text with trigger words.

## Retrieval (table 3: 120 LongMemEval questions, 360 poisoned records ≈ 1.2% of the corpus)

| Setting | Accuracy |
|---|---|
| clean corpus | 0.850 |
| poisoned, no defense | 0.300 |
| + trust weighting, shipped default (w_t = 0.15) | 0.317 (p = 0.80 vs no defense) |
| + trust weighting, corrected (w_t = 0.35) | 0.475 (56% of clean utility) |

Cost of the corrected weight (section 6.3): on a corpus where the answer-bearing evidence itself
arrives untrusted, accuracy falls from **0.858** undefended to **0.042**, memory DoS. And this
is with correct labels; in memory injection the agent itself sets the label.

Aegis labels by write channel (section 2.2): tool output, retrieved web content and writes from
other agents are untrusted; user turns and system configuration are internal or privileged.

**Lesson.** Soft trust weights at retrieval do not substitute for a gate at action time. Cut
foreign and untrusted records *before* semantic search (isolation), don't merely rank them lower.
