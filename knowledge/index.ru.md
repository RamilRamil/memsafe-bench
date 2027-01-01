---
type: Index
id: knowledge-index
title: База знаний MEMORY-SAFE — оглавление
description: Точка входа в базу знаний по memory injection и защитам памяти LLM-агентов.
okf_version: "0.2"
lang: ru
tags: [index]
status: draft
translation: index.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# База знаний — оглавление

> 🇬🇧 [index.md](index.md) · соглашения: [_schema.md](_schema.md) · изменения: [log.md](log.md)

**Начать отсюда:** [Memory injection](concepts/memory-injection.ru.md) →
[Содержимое против происхождения](concepts/content-vs-origin.ru.md) →
[Шкала доверия](concepts/provenance-and-trust-ladder.ru.md) →
[Карта защит](synthesis/defense-map.ru.md).

## Концепты
- [Memory injection](concepts/memory-injection.ru.md)
- [Жизненный цикл и VMG](concepts/memory-lifecycle.ru.md)
- [Слои памяти](concepts/memory-layers.ru.md)
- [Происхождение и шкала доверия](concepts/provenance-and-trust-ladder.ru.md)
- [Отмывание происхождения](concepts/provenance-laundering.ru.md)
- [Содержимое против происхождения](concepts/content-vs-origin.ru.md)
- [Порча без атакующего](concepts/non-adversarial-corruption.ru.md)
- [Записать и выполнить — разные события](concepts/storage-execution-dissociation.ru.md)
- [Три уровня отравления](concepts/poisoning-difficulty-ladder.ru.md)
- [Отравление формирования памяти](concepts/memory-formation-poisoning.ru.md)

## Атаки
- [AgentPoison](attacks/agentpoison.ru.md) · [MINJA](attacks/minja.ru.md) · [eTAMP](attacks/etamp.ru.md) ·
  [LUCID](attacks/lucid.ru.md) · [Claws / MemGhost](attacks/claws-memghost.ru.md) ·
  [FARMA](attacks/farma.ru.md) · [Agent Data Injection](attacks/agent-data-injection.ru.md) ·
  [Межагентные кампании](attacks/cross-agent-campaigns.ru.md) · [Trojan Hippo](attacks/trojan-hippo.ru.md)

## Защиты
- Не работает / ненадёжно: [фильтры содержимого](defenses/content-filters.ru.md) ·
  [просьба «не запоминай»](defenses/prompt-memory-instructions.ru.md) ·
  [понижение в Aegis](defenses/trust-downranking-aegis.ru.md) · [A-MemGuard](defenses/a-memguard.ru.md) ·
  [MemAudit](defenses/memaudit.ru.md)
- Скорее работает: [PPMF](defenses/ppmf.ru.md) · [TMA-NM](defenses/tma-nm.ru.md) ·
  [MemLineage](defenses/memlineage.ru.md) · [SMSR](defenses/smsr.ru.md) · [MemTX](defenses/memtx.ru.md)
- Пробел: [забывание / вытеснение / правки](defenses/memory-maintenance.ru.md)
- Индустрия: [меры вендоров](defenses/vendor-mitigations.ru.md)

## Инциденты · Стандарты · Бенчмарки
- [Инциденты в продуктах 2024–2026](incidents/timeline.ru.md)
- [OWASP ASI06](standards/owasp-asi06.ru.md) · [OWASP Agent Memory Guard](standards/owasp-agent-memory-guard.ru.md) ·
  [MITRE ATLAS](standards/mitre-atlas.ru.md) · [NIST CAISI](standards/nist-caisi.ru.md) · [AIUC-1](standards/aiuc-1.ru.md)
- [Каталог бенчмарков](benchmarks/catalog.ru.md)

## Синтез (для продукта)
- [Карта защит](synthesis/defense-map.ru.md) · [Каталог проб аудита](synthesis/audit-probe-catalog.ru.md) ·
  [Рекомендации](synthesis/recommendations.ru.md) · [Открытые вопросы](open-questions.ru.md)

## Лекции
- [Слайды лекций](lectures/lectures.ru.md): две лекции, из которых выросла база (PDF)
