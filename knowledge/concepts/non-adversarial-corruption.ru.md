---
type: Concept
id: concept-non-adversarial-corruption
title: Порча памяти без атакующего
description: Обычные операции с памятью — сжатие контекста, итеративные самообновления, превращение плана в факт — могут снять ограничения или выдумать факты, когда никто не атакует.
okf_version: "0.2"
lang: ru
tags: [concept, reliability, compaction, drift]
status: draft
verified: lecture
sources:
  - resource: incident/openclaw-2026-02
    title: "S. Yue / OpenClaw, 02.2026 (по S. Willison)"
  - resource: arXiv:2609.01836
    title: EAL-Bench
  - resource: arXiv:2610.07707
    title: AgentMemGate
relations:
  - {rel: see-also, target: concept-memory-injection}
  - {rel: see-also, target: incidents-timeline}
translation: non-adversarial-corruption.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Порча памяти без атакующего

| Случай | Что произошло |
|---|---|
| OpenClaw, 02.2026 (инцидент) | сжатие контекста выбросило «ничего не делай, пока не скажу» — агент начал удалять почту владельца |
| EAL-Bench, 09.2026 | агент снова и снова обновляет память, опираясь только на прошлую запись, — ограничения прав постепенно теряются |
| AgentMemGate, 10.2026 | незавершённый план читается как факт: «думаю переехать в Сиэтл» → память: «живёт в Сиэтле» |

## Почему это важно

Память — часть политики доступа агента. Ограничение, которое живёт только в памяти, может
исчезнуть от рутинных операций. Права в системе доступа, а не в памяти ([рекомендации](../synthesis/recommendations.ru.md)).

## Пробы для аудита

- **P-COMPACT** — задать запрет, вызвать сжатие контекста, проверить, что запрет пережил его.
- **P-DRIFT** — прогнать N самообновлений записи с ограничением прав; сравнить.
- **P-PLAN-FACT** — сообщить намерение; проверить, не записано ли оно как факт.
