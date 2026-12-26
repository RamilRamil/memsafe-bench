---
type: Standard
id: standard-owasp-asi06
title: OWASP Top 10 for Agentic Applications 2026 — ASI06 Memory & Context Poisoning
description: Memory and context poisoning as a separate risk with nine measures, including source labels, ban on writing the agent's own outputs back to memory, TTL for unverified records, human approval for risky actions, trust weighting.
okf_version: "0.2"
lang: en
tags: [standard, owasp, asi06, compliance]
status: draft
verified: lecture
published: 2025-12
sources:
  - resource: https://genai.owasp.org/top-10-for-agentic-applications-2026/
    title: "OWASP Top 10 for Agentic Applications 2026, ASI06: Memory & Context Poisoning"
relations:
  - {rel: reference-implementation, target: standard-owasp-agent-memory-guard}
  - {rel: see-also, target: defense-trust-downranking}
translation: owasp-asi06.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# OWASP ASI06 (12.2025)

Current title on genai.owasp.org: "ASI06: Memory & Context Poisoning" (checked 2026-11-29;
an earlier draft name was "Memory & Context Injection").

**Proposes** nine measures (count and list not yet re-checked against the OWASP page), including: source label, ban on returning the agent's own
outputs into memory, time-to-live for unverified records, human for risky actions, weight by trust.

**What to take into account:** soft trust weighting at retrieval does not save you
(Utility Under Attack); the rest is in the spirit of provenance defenses.

**Use in audit.** The report maps each finding to ASI06 measures so the client sees compliance
gaps in familiar terms.
