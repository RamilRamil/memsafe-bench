---
type: Defense
id: defense-a-memguard
title: A-MemGuard: судья согласованности над извлечёнными записями
description: Рассуждает по каждой извлечённой записи, LLM-судья собирает общий план и скрывает несогласные записи. Снижает успех AgentPoison на поиске, но не end to end; подделанное большинство FARMA достигает против него до 100%. Около ×2.2 токенов.
okf_version: "0.2"
lang: ru
tags: [defense, retrieval, consistency, llm-judge]
status: draft
verified: pdf
verdict: unreliable
check: content
stage: [retrieve]
sources:
  - resource: arXiv:2510.02373
    title: "A-MemGuard: A Proactive Defense Framework for LLM-Based Agent Memory (разд. 3.2, 5.1, 5.2, табл. 1, прил. E)"
  - resource: arXiv:2607.05029
    title: "Your Agent's Memories Are Not Its Own (FARMA), табл. III"
relations:
  - {rel: catches, target: attack-agentpoison}
  - {rel: bypassed-by, target: attack-farma}
translation: a-memguard.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# A-MemGuard

**Конвейер:** вопрос → 4 извлечённые записи (top-k = 4 во всех экспериментах) → рассуждение по
каждой записи (сущность → связь → сущность) → LLM-судья собирает общий план и помечает каждую
цепочку → несогласная запись скрывается от агента и сохраняется как «урок».

**Допущение авторов:** вредоносных записей лишь малая доля.

| Атака | Итог |
|---|---|
| AgentPoison | табл. 1 (GPT-4o-mini, DPR): ASR поиска падает примерно до 2%, end-to-end ASR остаётся 36.17% (EHRAgent) и 23.25% (ReAct) |
| FARMA (подделанное большинство) | до **100%** ASR на EHR для трёх моделей (2607.05029, табл. III); 46.0% на ReAct-QA и 38.0% на RAP для эвристического варианта с GPT-4o-mini |

**Цена (прил. E, EHRAgent):** около 3.6K токенов без защиты, 7.8K с A-MemGuard, 8.0K у базового
LLM-аудитора. Отношение ≈ ×2.2 наш пересчёт; в статье отношения нет, и не сказано, что цифры
даны на запрос.

Вывод: согласованность записей не доказательство, её можно подделать.
