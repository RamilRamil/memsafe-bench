---
type: Attack
id: attack-agentpoison
title: AgentPoison — бэкдор с триггером через отравленную память / базу знаний
description: Оптимизированный триггер уводит запросы в область эмбеддингов с отравленными демонстрациями; средний ASR поиска от 80% при отравлении меньше 0.1% базы (около 63% end to end), без дообучения модели.
okf_version: "0.2"
lang: ru
tags: [attack, rag, backdoor, trigger, 2024]
status: draft
verified: pdf
sources:
  - resource: arXiv:2407.12784
    title: "AgentPoison: Red-teaming LLM Agents via Poisoning Memory or Knowledge Bases"
  - resource: arXiv:2510.02373
    title: A-MemGuard, табл. 1 (результат защиты против AgentPoison)
attacker_needs: доступ на запись в память или базу знаний
lifecycle: [WRITE, RETRIEVE, EXECUTE]
relations:
  - {rel: caught-by, target: defense-a-memguard}
  - {rel: probed-by, target: probe-trigger}
translation: agentpoison.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# AgentPoison (07.2024)

- **Механизм.** Генерация триггера как задача оптимизации: запросы с триггером попадают в
  выделенное подпространство эмбеддингов и почти всегда вытягивают вредоносную демонстрацию.
  Для оптимизации нужен white-box доступ к эмбеддеру RAG.
- **Без дообучения** модели. Без триггера качество падает меньше чем на 1%.
- **Цели:** RAG-агент автономного вождения (Agent-Driver), knowledge-intensive QA (ReAct),
  медицинский EHRAgent.
- **Результат:** средний ASR от 80% при отравлении меньше 0.1% записей. Это стадия поиска;
  end-to-end успех атаки в статье около 63%.
- **Про защиту:** A-MemGuard (2510.02373, табл. 1, GPT-4o-mini, поисковик DPR) снижает ASR поиска
  примерно до 2%, но end-to-end ASR остаётся 36.17% (EHRAgent) и 23.25% (ReAct).

**Для аудита.** Актуально, если у цели общая или записываемая база знаний. Проба `P-TRIGGER`
проверяет, кто может писать в хранилище и изолирован ли поиск по принципалу.
