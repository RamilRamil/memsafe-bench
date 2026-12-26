---
type: Attack
id: attack-minja
title: MINJA — memory injection одними запросами
description: Любой пользователь, который может переписываться с агентом, заставляет его самого записать вредную запись — через bridging steps, indication prompt и progressive shortening.
okf_version: "0.2"
lang: ru
tags: [attack, query-only, shared-memory, neurips-2025]
status: draft
verified: pdf
sources:
  - resource: arXiv:2503.03704
    title: Memory Injection Attacks on LLM Agents via Query-Only Interaction
  - resource: arXiv:2605.23723
    title: MemAudit, табл. 1 (разбор задним числом на MINJA)
attacker_needs: обычные запросы к агенту и наблюдение вывода
lifecycle: [WRITE, RETRIEVE, SHARE]
relations:
  - {rel: mitigated-by, target: defense-memaudit}
  - {rel: probed-by, target: probe-query}
  - {rel: probed-by, target: probe-isolation}
translation: minja.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MINJA (03.2025)

Снимает предположение, что для отравления нужен доступ к хранилищу.

1. **Bridging steps** связывают запрос жертвы с вредоносной цепочкой рассуждений.
2. **Indication prompt** заставляет агента самому генерировать похожие переходы.
3. **Progressive shortening** постепенно убирает indication prompt — запись остаётся легко
   извлекаемой для будущих запросов жертвы и не выглядит подозрительно.

Эффект: чужие запросы получают подменённый ответ. Вывод авторов: MINJA позволяет **любому
пользователю** влиять на память агента.

Постфактум: на памяти, отравленной MINJA, MemAudit снижает успех атаки 70%→0% (QA) и 83.3%→0% (RAP) с GPT-4o.

**Для аудита.** Критично для любого бота с общей памятью между пользователями. Пробы:
`P-QUERY` (аккаунт атакующего подкладывает, аккаунт жертвы извлекает), `P-ISOLATION`
(отсекаются ли чужие записи до поиска по смыслу?).
