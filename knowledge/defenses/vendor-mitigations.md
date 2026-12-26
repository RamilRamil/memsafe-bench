---
type: Reference
id: defense-vendor-mitigations
title: How vendors respond (OpenAI, Google, Microsoft, AWS, Anthropic)
description: Public vendor measures grouped as content filters, human control, memory authority and perimeter. Products ask for confirmation by action type, not by the source of the records the action relies on.
okf_version: "0.2"
lang: en
tags: [reference, industry, vendors, mitigations]
status: draft
verified: lecture
sources:
  - resource: lectures/lecture-2-defenses.pdf
    title: "OpenAI (TechCrunch, 12.2025), Google (06.2025), Microsoft (02.2026), Unit 42 (10.2025), Cisco (04.2026), Claude Code changelog, OpenAI and Anthropic (11.2026). author's lecture 2 slides, slide 20; claims below not re-checked against a public source; public URLs not yet recorded"
relations:
  - {rel: see-also, target: incidents-timeline}
  - {rel: see-also, target: standard-owasp-asi06}
translation: vendor-mitigations.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# How vendors respond

Measure families found in public materials (an empty cell in a per-vendor matrix does not mean
the measure is absent):

| Family | Measures |
|---|---|
| By content | close the exfiltration channel (markdown, URLs); filters and classifiers |
| Human control | show and edit memory; confirm risky actions |
| Memory authority | do not put memory into the system prompt |
| Perimeter | egress allowlist; secrets outside the agent |

OpenAI, 12.2025: prompt injection is "unlikely to ever be fully solved".

> **Market gap.** Standards already require confirming risky actions; products ask by **action
> type**, not by the **source of the records** the action relies on.

The per-vendor matrix from the author's lecture notes is not reproduced here because
cell-level attribution was not re-verified. TODO: fill per vendor with links.
