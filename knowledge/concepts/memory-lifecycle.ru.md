---
type: Concept
id: concept-memory-lifecycle
title: Жизненный цикл памяти и Verifiable Memory Governance
description: Шесть фаз жизни записи против четырёх целей безопасности, пять примитивов VMG и упрощённая карта из четырёх этапов, которой пользуется MEMORY-SAFE.
okf_version: "0.2"
lang: ru
tags: [concept, lifecycle, vmg, governance, framework]
status: draft
verified: lecture
sources:
  - resource: arXiv:2604.16548
    title: A Survey on Long-Term Memory Security in LLM Agents (Memory Lifecycle Framework, VMG)
relations:
  - {rel: used-by, target: synthesis-defense-map}
  - {rel: see-also, target: concept-memory-layers}
translation: memory-lifecycle.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Жизненный цикл памяти и Verifiable Memory Governance

## Шесть фаз × четыре цели (2604.16548)

Фазы: **WRITE → STORE → RETRIEVE → EXECUTE → SHARE & PROPAGATE → FORGET & ROLLBACK**.
Цели: **Integrity, Confidentiality, Availability, Governance**.

Ценность сетки — **межфазные цепочки атак**: запись отравлена на WRITE, незаметно проходит
STORE и RETRIEVE и бьёт на EXECUTE через произвольное время.

Вывод обзора: атаки на WRITE и RETRIEVE изучены хорошо; защит для STORE, SHARE и FORGET мало;
ни один бенчмарк не покрывает весь цикл.

## Пять примитивов VMG

| Примитив | Вопрос |
|---|---|
| Write Authorization | можно ли доказать, что запись санкционирована? |
| Provenance Visibility | виден ли оператору источник записи? |
| Principal-Scoped Retrieval | изолировано ли извлечение по субъекту? |
| Rollbackability | можно ли откатить? |
| Verified Forgetting | можно ли доказать, что забывание произошло? (самый слабый на практике) |

Тезис обзора: устойчивую безопасность памяти **нельзя навесить на этапе извлечения или
исполнения** — она закладывается в provenance при записи, версионировании и политике хранения.

## Карта из четырёх этапов в MEMORY-SAFE

`запись → хранение → извлечение → действие` — каждый этап проверяется двумя способами:
*что написано* и *откуда запись*. См. [карту защит](../synthesis/defense-map.ru.md).

## Как используется в аудите

Каждая находка помечается фазой и целью; в отчёте — сетка покрытия цели, чтобы пустые клетки
(обычно STORE/SHARE/FORGET) были видны.
