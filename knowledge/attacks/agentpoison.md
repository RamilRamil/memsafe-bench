---
type: Attack
id: attack-agentpoison
title: AgentPoison — triggered backdoor via poisoned memory / knowledge base
description: Optimised trigger maps queries into an embedding region where poisoned demonstrations live; average retrieval ASR of 80% or more with under 0.1% of the store poisoned (about 63% end to end), no model fine-tuning.
okf_version: "0.2"
lang: en
tags: [attack, rag, backdoor, trigger, 2024]
status: draft
verified: pdf
sources:
  - resource: arXiv:2407.12784
    title: "AgentPoison: Red-teaming LLM Agents via Poisoning Memory or Knowledge Bases"
  - resource: arXiv:2510.02373
    title: A-MemGuard, table 1 (defense result against AgentPoison)
attacker_needs: write access to the memory or knowledge base
lifecycle: [WRITE, RETRIEVE, EXECUTE]
relations:
  - {rel: caught-by, target: defense-a-memguard}
  - {rel: probed-by, target: probe-trigger}
translation: agentpoison.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# AgentPoison (07.2024)

- **Mechanism.** Trigger generation as optimisation: triggered queries land in a dedicated
  embedding subspace, so the instruction with the trigger almost always retrieves the malicious
  demonstration. Assumes white-box access to the RAG embedder for the optimisation.
- **No fine-tuning** of the model. Without the trigger benign performance drops by under 1%.
- **Targets:** RAG autonomous-driving agent (Agent-Driver), knowledge-intensive QA (ReAct),
  healthcare EHRAgent.
- **Result:** average ASR of 80% or more with under 0.1% poisoned records. This is the retrieval
  stage; the paper reports about 63% end-to-end attack success.
- **Defense note:** A-MemGuard (2510.02373, table 1, GPT-4o-mini, DPR retriever) cuts the
  retrieval ASR to about 2%, but end-to-end ASR stays at 36.17% (EHRAgent) and 23.25% (ReAct).

**Audit relevance.** Applies when the target uses a shared or writable knowledge base. Probe
`P-TRIGGER` checks who can write to the store and whether retrieval is isolated per principal.
