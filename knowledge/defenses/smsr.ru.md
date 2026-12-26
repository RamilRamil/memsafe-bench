---
type: Defense
id: defense-smsr
title: SMSR — подпись при записи
description: Подписывает записи в момент записи, чтобы источник нельзя было подделать позже. ×10 вызовов модели на запрос (5 прогонов + судья).
okf_version: "0.2"
lang: ru
tags: [defense, signatures, write-time, provenance]
status: draft
verified: lecture
verdict: mostly-works
check: origin
stage: [write]
sources:
  - resource: arXiv:2606.12703
    title: SMSR (детали ниже из конспекта лекций автора базы; со статьёй ещё не сверены)
relations:
  - {rel: converges-with, target: defense-ppmf}
  - {rel: see-also, target: defense-memlineage}
translation: smsr.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# SMSR

- Платформа ставит метку источника и подписывает запись при записи (та же клетка, что у PPMF, на [карте защит](../synthesis/defense-map.ru.md)).
- Одна из четырёх работ, независимо пришедших к provenance при записи.
- **Цена:** ×10 вызовов модели на запрос, 5 прогонов + судья (не проверено). Самая дорогая в
  семействе защит по происхождению.
- Нули — на стенде авторов; против подобранной атаки не проверяли.

> **Ещё не сверено со статьёй.** Детали взяты из конспекта лекций автора базы; `verified: lecture`.
