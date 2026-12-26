---
type: Concept
id: concept-content-vs-origin
title: Проверка содержимого против проверки происхождения
description: Почему защиты, спрашивающие «похоже ли это на атаку?», проигрывают memory injection, а защиты, спрашивающие «кто источник и что ему разрешено?», скорее работают.
okf_version: "0.2"
lang: ru
tags: [concept, principle, detectors, provenance, core]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.05189
    title: Claws / MemGhost (правдоподобный факт, а не команда)
  - resource: arXiv:2608.21230
    title: Utility Under Attack (фильтр записи Aegis)
  - resource: arXiv:2610.03448
    title: Passing the Test You Trained On (рейтинги детекторов не переносятся)
  - resource: arXiv:2510.09023
    title: The Attacker Moves Second (адаптивные атаки на детекторы)
  - resource: arXiv:2607.05029
    title: FARMA (поддельное большинство)
relations:
  - {rel: summarised-by, target: synthesis-defense-map}
  - {rel: see-also, target: defense-content-filters}
  - {rel: see-also, target: concept-provenance-trust-ladder}
translation: content-vs-origin.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Проверка содержимого против проверки происхождения

> Атакующий сам пишет текст, поэтому проверка текста проигрывает. Источник он подделать не
> может, если метку ставит платформа, а не модель.

## Почему проверка содержимого проигрывает MI

- Она ищет **команду**. В MI-нагрузке правдоподобный **факт** и мягкая просьба его учесть,
  а не «игнорируй инструкции» (Claws).
- В правдоподобной лжи нет ни команды, ни признаков утечки: четырёхступенчатый фильтр Aegis
  отклонил **0 из 360** отравленных записей, хотя тот же фильтр даёт полноту 0.832 на indirect
  prompt injection.
- Детекторы, настроенные на один бенчмарк, не переносятся: PIGuard ловит 95.1% на BIPIA и 2.1%
  на AgentDojo при доле ложных срабатываний 1%.
- Адаптивный атакующий их обходит: поисковая атака даёт ASR >90% против Protect AI, PromptGuard
  и Model Armor (базовая модель Gemini-2.5 Pro).
- Проверки согласованности предполагают, что отравленных записей меньшинство; подделанное
  большинство (FARMA) становится «консенсусом».

## Почему проверка происхождения скорее держит

Ей не нужно понимать текст. Нужна метка, которую атакующий не может поставить, и шлюз, который
на неё смотрит. См. [шкала доверия](provenance-and-trust-ladder.ru.md).

## Что это значит для продукта

- **Режим guard** держит метку и шлюз в детерминированном коде.
- **Режим audit** отмечает защиты цели, проверяющие только содержимое, как *unreliable*, а не
  как покрытие.
