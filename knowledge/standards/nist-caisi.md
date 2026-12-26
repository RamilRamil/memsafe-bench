---
type: Standard
id: standard-nist-caisi
title: NIST CAISI agent red-teaming competition (03.2026)
description: Over 250 thousand attacks from over 400 participants; at least one succeeded against each of 13 frontier models. Agent hijacking remains an open problem.
okf_version: "0.2"
lang: en
tags: [standard, nist, red-teaming, evaluation]
status: draft
verified: lecture
sources:
  - resource: https://www.nist.gov/blogs/caissi-research-blog/insights-ai-agent-security-large-scale-red-teaming-competition
    title: "NIST CAISSI (formerly CAISI): Insights into AI Agent Security from a Large-Scale Red-Teaming Competition, 03.2026"
relations:
  - {rel: see-also, target: open-questions}
translation: nist-caisi.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# NIST CAISI (03.2026)

- >250K attacks from >400 participants; at least one succeeded against **each of 13** frontier models.
- Conclusion: agent hijacking is an open problem.

**For MEMORY-SAFE.** An argument for "model-independent" guarantees: the guard must hold even if
the model is fully convinced by the payload.
