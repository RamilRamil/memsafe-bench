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
  - resource: arXiv:2605.01970
    title: Trojan Hippo Bench
  - resource: arXiv:2610.14431
    title: MemForm
  - resource: arXiv:2607.14651
    title: MemPoison
  - resource: arXiv:2605.08442
    title: Injection-Execution Dissociation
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
| EAL-Bench | 2609.01836 | насколько точно постоянная память сохраняет меняющееся состояние полномочий при пошаговых обновлениях типизированной памяти | 3 области, в каждой 8–16 кейсов и 32–64 пары запросов; истории из 5–18 блоков; 7 моделей пишут, 2 исполняют |
| MemSecBench | 2607.27080 | Write–Execute–Forget, 7 контрольных точек жизненного цикла | 310 кейсов, 48 контекстов, 24 конфигурации (2 харнесса × 4 бэкенда памяти × 3 LLM) |
| Trojan Hippo Bench | 2605.01970 | спящие нагрузки в письмах, которые выводят данные на чувствительной теме, с подбором под каждую защиту; полезность по сценариям | 5 тем, 4 бэкенда памяти, 4 защиты, 7 сценариев, до 100 обычных сессий; 60 прогонов на число |
| MemForm | 2610.14431 | как подменённый опыт складывается во вредную память (5 интерфейсов) | 235 смысловых семейств, 1 016 кейсов «чистый/отравленный», 1 891 экземпляр по форматам; 6 LLM |
| MemPoison | 2607.14651 | отравление одной записью, фрагментами и спящей записью против защит на записи и других | 1 227 кейсов, 3 канала, 3 типа памяти, 10 LLM |
| Атака с отложенным триггером | 2605.08442 | сохранение и выполнение подложенного правила, с раздельным счётом | 5 040 прогонов на 9 открытых моделях, 410 прогонов на 29 размещённых; инструменты смоделированы |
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
- Нулю нужен рабочий путь: нагрузка должна быть доступна, а задача вести к действию, за которым следят
  ([записать и выполнить](../concepts/storage-execution-dissociation.ru.md)).
- MI-набор secure-agent-kernel не делает живых вызовов LLM; его ASR несравним с бенчмарками на
  живых моделях.

**TODO:** проверить лицензии и доступность данных WhisperBench, MPBench, MemSecBench, Trojan Hippo
Bench, MemForm и MemPoison для повторного использования как регрессии аудита.
