---
type: Standard
id: standard-owasp-agent-memory-guard
title: OWASP Agent Memory Guard — эталонный слой для ASI06
description: Слой между агентом и памятью — детекторы, контрольные суммы защищённых ключей, политики, карантин, снимки и откат. Версия 0.4; детекторы — шаблоны, метку источника ставит вызывающий код.
okf_version: "0.2"
lang: ru
tags: [standard, owasp, reference-implementation, competitor]
status: draft
verified: lecture
version_seen: "0.4"
sources:
  - resource: lectures/lecture-2-defenses.pdf
    title: "OWASP Agent Memory Guard. слайды лекции 2 автора базы, слайд 21; утверждения ниже не сверены с публичным источником; страница проекта на owasp.org и genai.owasp.org на 2026-11-29 не найдена"
relations:
  - {rel: implements, target: standard-owasp-asi06}
  - {rel: positioning, target: product-vision}
translation: owasp-agent-memory-guard.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# OWASP Agent Memory Guard (v0.4; 1.0 — в планах)

**Что это:** слой между агентом и памятью — детекторы, контрольные суммы защищённых ключей,
политики, карантин, снимки и откат.

**Слабые места (оценка автора базы):**
- детекторы — шаблоны: ловят явные признаки, но не правдоподобную ложь;
- метку источника ставит вызывающий код, слой её не навязывает.

**Для MEMORY-SAFE** это ближайший сосед и возможная цель интеграции, а не только конкурент:
режим guard может дать то, чего Memory Guard не хватает, — навязанные метки, наследование,
учёт метки за ход и шлюз перед действием. **TODO:** прочитать репозиторий, лицензию и точки
расширения, прежде чем решать «интегрироваться или конкурировать».
