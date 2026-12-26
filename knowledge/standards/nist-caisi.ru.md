---
type: Standard
id: standard-nist-caisi
title: Соревнование NIST CAISI по red-teaming агентов (03.2026)
description: Более 250 тысяч атак от более чем 400 участников; хотя бы одна прошла против каждой из 13 фронтир-моделей. Перехват агента — открытая проблема.
okf_version: "0.2"
lang: ru
tags: [standard, nist, red-teaming, evaluation]
status: draft
verified: lecture
sources:
  - resource: https://www.nist.gov/blogs/caissi-research-blog/insights-ai-agent-security-large-scale-red-teaming-competition
    title: "NIST CAISSI (formerly CAISI): Insights into AI Agent Security from a Large-Scale Red-Teaming Competition, 03.2026"
relations:
  - {rel: see-also, target: open-questions}
translation: nist-caisi.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# NIST CAISI (03.2026)

- >250 тыс. атак от >400 участников; хотя бы одна прошла против **каждой из 13** фронтир-моделей.
- Вывод: agent hijacking — открытая проблема.

**Для MEMORY-SAFE.** Аргумент за гарантии, не зависящие от модели: guard должен держать, даже
если модель полностью убеждена нагрузкой.
