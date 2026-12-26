---
type: Defense
id: defense-memaudit
title: MemAudit (и DREAM) — поиск виновных записей постфактум
description: После того как вред замечен, причинная атрибуция и граф согласованности находят отравленные записи. На памяти, отравленной MINJA, с GPT-4o успех атаки падает с 70% до 0% (QA) и с 83.3% до 0% (RAP). Работает только для замеченных сбоев и пока отравление не плотное.
okf_version: "0.2"
lang: ru
tags: [defense, post-hoc, forensics, causal-attribution, store]
status: draft
verified: pdf
verdict: unreliable
check: content
stage: [store]
sources:
  - resource: arXiv:2605.23723
    title: "MemAudit: Post-hoc Auditing of Poisoned Agent Memory via Causal Attribution and Structural Anomaly Detection"
  - resource: arXiv:2610.13267
    title: "Forgetting is Not Always Bad: A Neuro-Inspired Memory Repair Mechanism for Poisoned LLM Agents (DREAM)"
relations:
  - {rel: mitigates, target: attack-minja}
  - {rel: bypassed-by, target: attack-farma}
  - {rel: informs, target: synthesis-audit-probes}
translation: memaudit.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MemAudit (05.2026)

Другая философия: не предотвращение, а разбор, *какие записи виноваты*, когда вредное
поведение уже случилось.

1. **Counterfactual memory influence score (CMIS):** причинный вклад каждой записи во вредный вывод.
2. **Memory consistency graph (MCG):** структурно аномальные записи на фоне остального хранилища.

**Результаты на памяти, отравленной MINJA (табл. 1, успех атаки после удаления найденных
записей):** GPT-4o QA 70% → 0%, RAP 83.3% → 0%. По моделям неодинаково: QA с GPT-4o-mini
50% → 0%, с DeepSeek 70% → 10%; RAP доходит до 0% на всех моделях. Базовые методы: случайное
удаление, частота выдачи, противоречие ближайшему соседу.

**Ограничения (называют авторы):** метод для разбора задним числом, а не для предотвращения в
реальном времени; ничего не делает со сбоями, которые не заметили; ремонт теряет
эффективность, когда отравление становится плотным.

DREAM (2610.13267) в той же клетке карты защит («найти виновные записи и починить»):
ремонт без обучения, выборочно забывающий отравленные записи; здесь не разбирается.

**Для режима аудита MEMORY-SAFE.** Методика (контрфактическое влияние, граф согласованности)
подходит для *криминалистической* стадии аудита, когда клиент даёт дамп памяти. Помнить о
пробеле: «откатить всё из скомпрометированного источника» готового решения не имеет; метки
происхождения делают это возможным.
