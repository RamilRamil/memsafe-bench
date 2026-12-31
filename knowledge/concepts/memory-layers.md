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
  - resource: https://github.com/RamilRamil/memsafe-bench/blob/main/specs/003-bench-launder-probe/research.md
    title: "P-LAUNDER research, L1-L7: Hermes Agent v0.23.3 observed on the MEMORY-SAFE bench with a stand-in model"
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

## Example: compaction in Hermes Agent v0.23.3

Observed on our bench in December 2026 with a stand-in model that gives fixed answers, in the
default `lean` mode. This shows what the platform does, not how a real model writes summaries.

- Compaction runs at the start of a turn, before the model sees the new prompt. The session id
  stays the same.
- The replaced messages leave the context but are not deleted. They stay in the session store,
  marked inactive, and the summary tells the agent how to look them up.
- The summary quotes the user's messages word for word. Text from a page or a tool can survive
  only in the model's own words, so its origin depends on how the model retells it.
- The summary opens with a notice that it is for reference only and not an instruction.
- A memory file written during the session was missing from the system prompt before the compaction
  and present after it. One compaction can therefore bring back the same content through two layers.

## Use in the audit

Inventory phase asks: which of the five layers does the target have, and which does its
"delete memory" button touch? Each untouched layer is a finding (FORGET phase).
