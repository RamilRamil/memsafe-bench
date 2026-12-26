---
type: Standard
id: standard-aiuc-1
title: AIUC-1 — audit and certification of AI agents
description: Regular third-party tests, adversarial-input detection, bans on unauthorised agent actions and dangerous tool calls. No separate memory control in public crosswalks.
okf_version: "0.2"
lang: en
tags: [standard, aiuc-1, certification, audit, market]
status: draft
verified: lecture
sources:
  - resource: https://www.aiuc-1.com/
    title: "AIUC-1: the technical certification for agent security (crosswalks OWASP, MITRE ATLAS)"
relations:
  - {rel: market-for, target: product-vision}
translation: aiuc-1.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# AIUC-1

- **Proposes:** regular testing by a third party, detection of adversarial input, ban on
  unauthorised agent actions and dangerous tool calls.
- **Gap:** no separate memory control in the public crosswalks (OWASP, MITRE ATLAS).

**Why it matters for audit mode.** "Regular tests by a third party" is exactly the service
MEMORY-SAFE audit provides; the memory gap is the niche. An earlier unpublished analysis by
the author listed 8 crosswalk gaps, two relevant: no signed behavioural manifests, weak schema
validation / contract enforcement for tool calls. **TODO:** re-verify against the current AIUC-1 text.
