---
type: Defense
id: defense-memlineage
title: MemLineage — подписи и журнал происхождения только на дописывание
description: Записи подписываются, их происхождение хранится в журнале, который нельзя переписать; рискованное действие разрешено, только если опирается на записи нужного уровня доверия. Шлюз < 1 мс.
okf_version: "0.2"
lang: ru
tags: [defense, signatures, append-only, lineage, provenance]
status: draft
verified: lecture
verdict: mostly-works
check: origin
stage: [write, store, action]
sources:
  - resource: arXiv:2605.14421
    title: MemLineage (детали ниже из конспекта лекций автора базы; со статьёй ещё не сверены)
relations:
  - {rel: converges-with, target: defense-ppmf}
  - {rel: see-also, target: defense-smsr}
translation: memlineage.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MemLineage

- Подписи и журнал, который нельзя переписать.
- Входит в клетку «рискованное действие только при опоре на запись нужного уровня» на [карте защит](../synthesis/defense-map.ru.md).
- Шлюз в коде, < 1 мс, без вызова модели (не проверено).
- Нули — на стенде авторов; против подобранной атаки не проверяли.

**Заметка для дизайна.** У append-only + supersede есть граничные случаи. Опыт secure-agent-kernel:
если подделать исправляющую запись так, что подпись не пройдёт, отменённая запись **молча
воскресает**: ссылку на неё никто не прочитал. Цепочки supersede
под регрессионные тесты.

> **Ещё не сверено со статьёй.** Детали взяты из конспекта лекций автора базы; `verified: lecture`.
