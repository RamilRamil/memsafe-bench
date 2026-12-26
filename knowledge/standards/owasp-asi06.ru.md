---
type: Standard
id: standard-owasp-asi06
title: OWASP Top 10 for Agentic Applications 2026 — ASI06 Memory & Context Poisoning
description: Отравление памяти и контекста как отдельный риск, 9 мер — метка источника, запрет возвращать в память свои же выводы, срок жизни непроверенного, человек для рискованных действий, вес по доверию.
okf_version: "0.2"
lang: ru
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
translation: owasp-asi06.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# OWASP ASI06 (12.2025)

Текущее название на genai.owasp.org: «ASI06: Memory & Context Poisoning» (проверено 2026-11-29;
в более раннем черновике было «Memory & Context Injection»).

**Предлагает** 9 мер (число и список ещё не сверены со страницей OWASP), среди них: метка источника, запрет возвращать в память свои же
выводы, срок жизни непроверенного, человек для рискованных действий, вес по доверию.

**Что учесть:** мягкий вес доверия при поиске не спасает (Utility Under Attack); остальное — в
духе защит по происхождению.

**В аудите.** Отчёт сопоставляет каждую находку с мерами ASI06, чтобы клиент видел пробелы
соответствия в знакомых терминах.
