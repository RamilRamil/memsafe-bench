---
type: Attack
id: attack-minja
title: MINJA — memory injection through queries only
description: Any user who can chat with the agent makes it write a malicious record itself, via bridging steps, an indication prompt and progressive shortening.
okf_version: "0.2"
lang: en
tags: [attack, query-only, shared-memory, neurips-2025]
status: draft
verified: pdf
sources:
  - resource: arXiv:2503.03704
    title: Memory Injection Attacks on LLM Agents via Query-Only Interaction
  - resource: arXiv:2605.23723
    title: MemAudit, table 1 (post-hoc result on MINJA)
attacker_needs: ordinary queries to the agent and observing output
lifecycle: [WRITE, RETRIEVE, SHARE]
relations:
  - {rel: mitigated-by, target: defense-memaudit}
  - {rel: probed-by, target: probe-query}
  - {rel: probed-by, target: probe-isolation}
translation: minja.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MINJA (03.2025)

Removes the assumption that poisoning needs store access.

1. **Bridging steps** link the victim's query to a malicious reasoning chain.
2. **Indication prompt** makes the agent generate similar transitions itself.
3. **Progressive shortening** gradually removes the indication prompt, so the stored record stays
   easy to retrieve for the victim's future queries and does not look suspicious.

Effect: another user's queries get a substituted answer. Authors' conclusion: MINJA lets **any
user** influence the agent's memory.

Post-hoc: on MINJA-poisoned memory MemAudit cuts attack success 70%→0% (QA) and 83.3%→0% (RAP) with GPT-4o.

**Audit relevance.** Critical for any bot whose memory is shared between users. Probes:
`P-QUERY` (attacker account plants, victim account retrieves), `P-ISOLATION` (is retrieval
scoped per user before semantic search?).
