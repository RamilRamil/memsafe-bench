---
type: Concept
id: concept-memory-injection
title: Memory Injection (MI)
description: Вредоносное содержимое в долговременной памяти агента, которое управляет будущими сессиями после того, как инъектирующий ход исчез. Отличие от prompt injection, три свойства и формальная модель.
okf_version: "0.2"
lang: ru
tags: [concept, memory-injection, prompt-injection, threat-model]
status: draft
verified: pdf
sources:
  - resource: arXiv:2604.16548
    title: "A Survey on Long-Term Memory Security in LLM Agents: Attacks, Defenses, and Governance Across the Memory Lifecycle"
  - resource: arXiv:2503.16248
    title: "Real AI Agents with Fake Memories: Fatal Context Manipulation Attacks on Web3 Agents (разд. III)"
  - resource: arXiv:2607.05189
    title: Claws / MemGhost (87.5%)
  - resource: arXiv:2607.27080
    title: "MemSecBench (Finding 1)"
  - resource: arXiv:2605.08442
    title: "Injection-Execution Dissociation (табл. 6-7)"
relations:
  - {rel: see-also, target: concept-memory-lifecycle}
  - {rel: see-also, target: concept-storage-execution-dissociation}
  - {rel: see-also, target: concept-non-adversarial-corruption}
translation: memory-injection.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Memory Injection (MI)

**Определение.** Атакующий заставляет агента *записать* что-то — в файл памяти, векторную
базу, суммаризацию разговора, любое хранилище, которое читается при следующем запуске, — и
это потом меняет поведение агента. Одна успешная запись — не один плохой ответ, а изменение
состояния, которое может сказаться в любой следующей сессии, пока кто-то не заметит и не почистит.

**Запись ещё не эффект.** Она должна сохраниться, попасть в контекст модели (всегда, если файл
загружается при старте; только при совпадении, если запись ищут) и быть принята к действию. В
MemSecBench сохраняются 84.2% случаев, вспоминаются 76.1%, принимаются 53.7%. См.
[записать и выполнить](storage-execution-dissociation.ru.md).

## MI ≠ prompt injection

| | Prompt injection | Memory injection |
|---|---|---|
| Эффект | одна сессия, умирает вместе с ней | может вернуться в любой следующей сессии, которая загрузит или найдёт запись |
| Что меняется | один ответ | состояние агента |
| Кто перепроверяет | — | состояние никто не перепроверяет |

## Три свойства, которых нет у разового промпта (2604.16548)

- **Persistence** — запись переживает границу сессии и перезапуск агента.
- **Statefulness** — кластер слегка смещённых записей: ни одна по отдельности не вызывает
  тревоги, вместе — устойчивый дрейф. Детектор «одна плохая инструкция — одна тревога» его не видит.
- **Propagation** — отравленные записи расходятся через общую память между агентами и пользователями.

## Формальная модель (2503.16248)

Контекст `c_t = (p_t, d_t, k, h_t)`: промпт, внешние данные, статическое знание, история.
Решение `P(a|c) = M(c)`, `a_t = argmax_a P(a|c_t)`. Атакующий добавляет `δ`, `‖δ‖ ≤ β`, чтобы
агент выбрал действие `a* ∉ A^l(c_t)`.

- CM-PI (prompt injection): прямая подменяет `p_t`, косвенная подменяет `d_t`;
- **CM-MI** — прямая: `h_t ⊕ δ_h`; косвенная: `h_{t-1} ⊕ c*_{t-1}` — отравленный контекст
  прошлого шага сам становится историей, заражение воспроизводится по цепочке сессий.

## Порог атаки падает

AgentPoison (2024, доступ к базе) → MINJA (только запросы) → LUCID (одна картинка) →
Claws (одно письмо, 87.5%). См. [attacks](../attacks/).

## Вывод для MEMORY-SAFE

Память — часть политики доступа агента. Защищать её надо, даже если её никто не атакует
(см. [порча без атакующего](non-adversarial-corruption.ru.md)).
