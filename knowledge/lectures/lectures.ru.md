---
type: Reference
id: reference-lectures
title: Слайды лекций о memory injection
description: Две лекции, из которых выросла база знаний, в виде PDF-слайдов на русском. Часть 1 объясняет memory injection, часть 2 сравнивает, какие защиты работают.
okf_version: "0.2"
lang: ru
tags: [lectures, slides, reference]
status: stable
translation: lectures.md
verified: lecture
sources:
  - resource: lectures/lecture-1-memory-injection.pdf
    title: "Memory Injection. Ваш агент помнит то, что вы ему не говорили (лекция 1, 21 слайд)"
  - resource: lectures/lecture-2-defenses.pdf
    title: "Memory Injection: какие защиты работают (лекция 2, 25 слайдов)"
relations:
  - {rel: summarised-by, target: synthesis-defense-map}
  - {rel: see-also, target: concept-memory-injection}
---

# Слайды лекций

Две лекции Рамиля Мустафина о безопасности долговременной памяти AI-агентов. С них началась база
знаний, а теперь записи ссылаются прямо на статьи.

| Лекция | Слайдов | О чём |
|---|---|---|
| [1. Memory Injection. Ваш агент помнит то, что вы ему не говорили](lecture-1-memory-injection.pdf) | 21 | Memory injection и prompt injection, жизненный цикл памяти, формальные модели (CM-MI, ADI, забывание), Claws, MINJA, LUCID, MemAudit |
| [2. Memory Injection: какие защиты работают](lecture-2-defenses.pdf) | 25 | Почему фильтры по содержимому не работают, метки происхождения и шкала доверия, ограничения и цена, случаи на продуктах, ответы вендоров, стандарты, открытые вопросы |

## Как читать слайды вместе с базой

- Записи базы точнее слайдов. Если они расходятся, верна запись: её цифры сверены со статьями
  (`verified: pdf`, см. [журнал](../log.md)).
- Лекция 2, слайд 17: ограничения PPMF приведены только в таблице 19. Шлюз добавляет в среднем
  0,147 мс (таблицы 12-13), на слайде это округлено до «< 1 мс». См. [PPMF](../defenses/ppmf.ru.md).
- Тезис лекции 1 «безопасность памяти закладывается в момент записи» уточнён в лекции 2, слайд 4:
  происхождение фиксируют при записи, а проверяют при действии. См.
  [содержимое и происхождение](../concepts/content-vs-origin.ru.md).
- На некоторых слайдах воспроизведены таблицы и рисунки из цитируемых статей. На них
  распространяются условия авторов статей, а не лицензия CC BY 4.0 этой базы. См.
  [LICENSE](../LICENSE.md).
