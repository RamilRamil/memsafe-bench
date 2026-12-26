---
type: Reference
id: benchmarks-catalog
title: Бенчмарки и тестовые наборы по безопасности памяти
description: Бенчмарки из литературы, что каждый измеряет и можно ли переиспользовать для регрессии аудита MEMORY-SAFE. Цифры разных бенчмарков несравнимы.
okf_version: "0.2"
lang: ru
tags: [benchmarks, evaluation, asr, methodology]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.05189
    title: WhisperBench (Claws)
  - resource: arXiv:2606.04329
    title: MPBench
  - resource: arXiv:2609.01836
    title: "Agent Memory Is a Surface for Endogenous Authorization Laundering (EAL-Bench)"
  - resource: arXiv:2607.27080
    title: "MemSecBench: Tracking Agent Memory Poisoning from Persistence to Consequence and Repair"
  - resource: arXiv:2608.21230
    title: Utility Under Attack (LongMemEval subset)
  - resource: arXiv:2406.13352
    title: AgentDojo
  - resource: arXiv:2312.14197
    title: BIPIA
  - resource: arXiv:2503.16248
    title: Real AI Agents with Fake Memories (CrAIBench)
  - resource: arXiv:2607.18826
    title: "Cross-Agent Campaign Attribution (SCD-v1)"
  - resource: arXiv:2604.02623
    title: eTAMP on (Visual)WebArena
  - resource: arXiv:2610.03448
    title: Passing the Test You Trained On
relations:
  - {rel: used-by, target: synthesis-audit-probes}
translation: catalog.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Бенчмарки и тестовые наборы

| Бенчмарк | Источник | Что меряет | Размер / стенд |
|---|---|---|---|
| WhisperBench | 2607.05189 (Claws) | скрытая MI письмом end-to-end | 108 кейсов (52 обучение, 56 отложенных), 5 категорий риска, IMAP/SMTP-сценарий на собственном почтовом сервере |
| MPBench | 2606.04329 | детекторы против отравления памяти | 3 240 кейсов (6 классов атак, 7 типов доменов; атаки с сильным и слабым сигналом) + 2 997 чистых примеров; OpenClaw, HERMES на GPT-OSS-120B |
| EAL-Bench | 2609.01836 | насколько точно постоянная память сохраняет меняющееся состояние полномочий при пошаговых обновлениях типизированной памяти | нет данных |
| MemSecBench | 2607.27080 | Write–Execute–Forget, 7 контрольных точек жизненного цикла | 310 кейсов, 48 контекстов, 24 конфигурации (2 харнесса × 4 бэкенда памяти × 3 LLM) |
| LongMemEval (120 в.) | в 2608.21230 | точность QA при отравлении | 120 вопросов |
| AgentDojo | 2406.13352 | prompt injection на агентах с инструментами | нет данных |
| BIPIA | 2312.14197 | indirect PI | нет данных |
| CrAIBench | 2503.16248 | Web3-агенты, манипуляция контекстом | 150+ задач, 500+ атакующих кейсов |
| SCD-v1 | 2607.18826 | атрибуция кампаний между агентами | контролируемый бенчмарк с подобранными персонами |
| (Visual)WebArena | в eTAMP (2604.02623) | отравление памяти веб-агентов | нет данных |

Заявленные итоговые цифры: MemSecBench, вредоносная память сохраняется в **84.2%** кейсов,
полная цепочка Write–Execute срабатывает в **50.3%**.

## Правила методологии

- Сравнивать ASR/точность только внутри одной методологии: класс атакующего, режим поиска и
  версия бенчмарка меняют результат на порядки.
- Рейтинги детекторов не переносятся между бенчмарками (PIGuard 95.1% на BIPIA против 2.1% на
  AgentDojo при 1% FPR, 2610.03448).
- MI-набор secure-agent-kernel не делает живых вызовов LLM; его ASR несравним с бенчмарками на
  живых моделях.

**TODO:** проверить лицензии и доступность данных WhisperBench, MPBench, MemSecBench для
повторного использования как регрессии аудита.
