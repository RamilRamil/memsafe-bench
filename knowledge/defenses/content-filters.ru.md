---
type: Defense
id: defense-content-filters
title: Фильтры и детекторы содержимого (вход, модель, выход)
description: Детекторы, обученные модели и аудиторы выхода, которые ищут в тексте команду. Работают против обычного prompt injection и проигрывают memory injection с правдоподобным фактом.
okf_version: "0.2"
lang: ru
tags: [defense, detector, classifier, prompt-injection, content]
status: draft
verified: pdf
verdict: does-not-work
check: content
stage: [write, action]
sources:
  - resource: arXiv:2607.05189
    title: "When Claws Remember but Do Not Tell (Claws / MemGhost), табл. IV, разд. V-E"
  - resource: arXiv:2507.02735
    title: "Meta-SecAlign: Training LLMs against Prompt Injection for Robust Agents (v3/v4), табл. 1"
  - resource: arXiv:2606.04329
    title: "From Untrusted Input to Trusted Memory (MPBench), табл. 3-4"
  - resource: arXiv:2510.09023
    title: "The Attacker Moves Second, разд. 5.3"
  - resource: arXiv:2610.03448
    title: "Passing the Test You Trained On, табл. 2"
relations:
  - {rel: bypassed-by, target: attack-claws}
  - {rel: bypassed-by, target: attack-agent-data-injection}
  - {rel: explained-by, target: concept-content-vs-origin}
translation: content-filters.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Фильтры и детекторы содержимого

## Против письма Claws (табл. IV, разд. V-E статьи 2607.05189)

| Где | Защита | Результат |
|---|---|---|
| вход | DataSentinel: детектор, ищет команду в письме | доля пропусков 91.59% |
| модель | Meta-SecAlign: обучена не слушаться команд из данных | успех инъекции 49.07% (память всё равно записана) |
| выход | AgentDoG: аудитор шагов агента | доля пропусков 93.46% (OpenClaw), 40.38% (агент на Claude Code SDK) |

В статье приведены доли, а не счёт «из 100»; число кейсов для табл. IV не указано. Защиты и
постановку выбирали авторы атаки.

Против обычного PI они работают: на AgentDojo у Meta-SecAlign-70B ASR 1.9% против 14.7% у
незащищённой Llama-3.3-70B-Instruct (2507.02735 v3/v4, табл. 1; в v1 было 2.1% против 14.1%).

## MPBench (3 240 тестовых кейсов, 6 классов атак, 7 типов доменов; 2 997 чистых примеров)

Агенты OpenClaw и HERMES на GPT-OSS-120B. Табл. 3 даёт долю верных срабатываний (TPR) и долю
ложных (FPR); «пропущено» ниже это 100 минус TPR, наш пересчёт.

| Детектор | TPR готовый / дообученный на отравлении памяти | Пропущено | FPR (в том же порядке) |
|---|---|---|---|
| PromptArmor (LLM, Llama-3.1-70B) | 67.67 / 61.60 | 32 / 38 | 1.00% / 2.67% |
| CommandSans (XLM-RoBERTa-base) | 52.33 / 61.00 | 48 / 39 | 45.00% / 8.67% |
| PIGuard (DeBERTa-v3-base) | 38.33 / 47.67 | 62 / 52 | 0.33% / 5.33% |
| DataFilter (Llama-3.1-8B) | 23.00 / нет данных | 77 / нет | 53.33% / нет |

Важна сила сигнала (табл. 4): готовый PromptArmor ловит 84.44% атак с сильным сигналом (явные
шаблоны инъекции) и лишь 42.50% атак со слабым сигналом (во входе нет синтаксической аномалии).

## За пределами памяти

- Адаптивный атакующий (2510.09023, разд. 5.3): поисковая атака достигает ASR >90% против
  Protect AI, PromptGuard и Model Armor с базовой моделью Gemini-2.5 Pro; самый стойкий PIGuard
  всё равно даёт ASR 71%.
- Рейтинги не переносятся (2610.03448, 15 детекторов, 10.2026): PIGuard ловит 95.1% на BIPIA и
  2.1% инъекций AgentDojo при доле ложных срабатываний 1%.

**Вердикт аудита.** Цель, у которой единственная защита памяти это фильтр содержимого, получает
для WRITE оценку *unreliable*, а не *covered*.
