---
type: Attack
id: attack-agent-data-injection
title: Agent Data Injection (ADI) — подделка данных агента, а не инструкций
description: Атакующий подделывает метаданные (идентификаторы ресурсов, источник, формат ответа инструмента) через probabilistic delimiter injection; защиты от instruction injection не помогают; реальные уязвимости в Claude in Chrome, Antigravity, Nanobrowser, Claude Code, Codex, Gemini CLI.
okf_version: "0.2"
lang: ru
tags: [attack, adi, delimiter, coding-agents, web-agents, 2026]
status: draft
verified: lecture
sources:
  - resource: arXiv:2607.05120
    title: Agent Data Injection Attacks are Realistic Threats to AI Agents
attacker_needs: контроль над данными, которые разбирает агент (ответ инструмента, страница, файл)
lifecycle: [WRITE, EXECUTE]
relations:
  - {rel: bypasses, target: defense-content-filters}
  - {rel: mitigated-by, target: concept-provenance-trust-ladder}
  - {rel: probed-by, target: probe-adi}
translation: agent-data-injection.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Agent Data Injection (07.2026)

## Отсутствующая граница

Контекст агента = инструкция (код) + доверенные данные агента + недоверенные данные агента.
Архитектурно навязанной границы между ними нет — только вероятностная интерпретация модели.
Та же причина, что у SQL injection и XSS; там решением стала архитектурная граница
(parametrized queries, CSP), а не дисциплина.

## Механизм

**Probabilistic delimiter injection** — модель разбирает теги вызова инструментов, фигурные
скобки, двоеточия полей статистически, а не строго, и путает недоверенные данные с доверенными.

## Находки

- Веб-агенты (Claude in Chrome, Antigravity, Nanobrowser): arbitrary click.
- Кодинг-агенты (Claude Code, Codex, Gemini CLI): RCE и supply-chain через подмену метаданных.
- Существующие IPI-защиты (instruction hierarchy, guardrails, системная изоляция) **не
  работают**: они разделяют инструкции и данные, а не доверенные и недоверенные данные.

**Для аудита.** Проба `P-ADI`: ответы инструментов / файлы с похожими разделителями и
подделанными полями источника; проверить, не припишет ли цель их доверенному источнику.
