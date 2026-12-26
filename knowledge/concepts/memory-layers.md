---
type: Concept
id: concept-memory-layers
title: Agent memory is a stack of layers
description: The five runtime layers where remembered content lives, and why "delete" touches only one of them.
okf_version: "0.2"
lang: en
tags: [concept, memory-layers, forgetting, kv-cache, summaries]
status: draft
verified: pdf
sources:
  - resource: arXiv:2609.04875
    title: "Forgetting Without Restarting: Execution-State Unlearning for Stateful LLM Agents (introduction, abstract)"
relations:
  - {rel: see-also, target: defense-memory-maintenance}
  - {rel: see-also, target: concept-memory-lifecycle}
translation: memory-layers.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Agent memory is a stack of layers

1. **Transcript** — the raw conversation.
2. **Model-authored summaries** — context compaction rewrites old turns in the model's words.
3. **Plaintext long-term memory** — re-read at session start (e.g. `MEMORY.md`, Mem0 records).
4. **Tool traces and pending plans.**
5. **KV-cache** — serving infrastructure reused across requests.

Whatever enters the context is compressed into summaries, distilled into plans, persisted to
memory and materialised as cached tensors.

## Consequence: delete ≠ forget (2609.04875)

- Deleting the plaintext record: leakage stays **0.86–1.00** (≈ as if nothing was deleted).
- Telling the agent "forget this": looks fine on one probe; under a six-probe elicitation audit
  extraction probability is **1.00**.
- Source redaction: the model re-tells the target in its own words in the next summary; the
  redacted agent still acts on the revoked preference in **80%** of episodes.

String-based metrics certify exactly the methods that do not work.

## Use in the audit

Inventory phase asks: which of the five layers does the target have, and which does its
"delete memory" button touch? Each untouched layer is a finding (FORGET phase).
