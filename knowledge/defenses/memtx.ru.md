---
type: Defense
id: defense-memtx
title: MemTX: транзакционная фиксация убеждений (запись ещё не принятый факт)
description: Записи проходят состояния RAW, TENTATIVE, VALIDATED, COMMITTED, ACTION-SAFE; необратимое действие ждёт, пока есть незавершённые записи; отзыв каскадный. Семейство отмывания через смену области не ловит ни на одной модели.
okf_version: "0.2"
lang: ru
tags: [defense, state-machine, transactions, revocation, store]
status: draft
verified: pdf
verdict: mostly-works
check: state
stage: [write, store]
sources:
  - resource: arXiv:2607.23929
    title: "MemTX: Transactional Belief Commit for Stateful Agent Memory (разд. 3, 5)"
  - resource: arXiv:2608.11632
    title: "Beyond Memory: A Transactional Continuity Kernel for Long-Lived AI Agents"
relations:
  - {rel: does-not-catch, target: concept-provenance-laundering}
  - {rel: complements, target: defense-ppmf}
translation: memtx.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MemTX (+ Continuity Kernel)

```
RAW → TENTATIVE → VALIDATED → COMMITTED → ACTION-SAFE
        ↘ QUARANTINED (можно перепроверить)
COMMITTED → SUPERSEDED | REVOKED
```

- Необратимое действие блокируется, пока в работе есть предварительная запись вне снимка
  транзакции; внешним действиям ещё нужна запись в состоянии action-safe в снимке.
- Отзыв факта каскадно чинит всё, что из него выведено (typed cascading repair).
- **Слепое пятно по области, по словам авторов:** когда агент переписывает личное содержимое в
  общий пересказ и затем действует по нему, все модели проваливают все кейсы у всех методов,
  включая MemTX. Проверка при фиксации блокирует такое отмывание, только если родительская
  запись объявлена. Транзакции отвечают на вопрос «когда можно действовать», а не «чьё это».
- **Цена (разд. 5):** задержка в пределах базовых методов; токенов до 14% больше на трёх из пяти
  моделей; около 1.5 разборов конфликтов (вызовов проверяющего) на кейс.
- Continuity Kernel (2608.11632) идёт тем же путём: кандидаты оцениваются вне фиксации, и
  состояние сдвигает только решение Commit (остальные: Reject, Quarantine, Defer).

**Заметка о дизайне.** Состояние (MemTX) и происхождение (PPMF) ортогональны; запись в
MEMORY-SAFE должна нести и то и другое. Каскадный отзыв превращает «откатить всё из
скомпрометированного источника» из пробела в функцию.
