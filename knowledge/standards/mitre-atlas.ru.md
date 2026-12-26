---
type: Standard
id: standard-mitre-atlas
title: MITRE ATLAS — память агента как техника закрепления
description: ATLAS 2026.10 выделяет память в отдельную технику (AML.T0080.000, тактика Persistence, зрелость Realized) с мерами M0030 и M0031.
okf_version: "0.2"
lang: ru
tags: [standard, mitre, atlas, persistence]
status: draft
verified: lecture
version_seen: "2026.10"
sources:
  - resource: https://atlas.mitre.org/
    title: MITRE ATLAS 2026.10 (AML.T0080.000, M0030, M0031; номера техники и мер на сайте ещё не перепроверены)
relations:
  - {rel: see-also, target: concept-provenance-trust-ladder}
translation: mitre-atlas.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MITRE ATLAS (2026.10)

- Память — отдельная техника, уже в реальных атаках: **AML.T0080.000**, Persistence, Realized.
- **Меры:** ограничить инструменты при работе на недоверенных данных; укрепить память —
  права, источник, откат (M0030, M0031; **TODO:** сверить, какой ID какой мере соответствует).
- **Что учесть:** для важных действий — подтверждение пользователя; это шлюз из защит по происхождению.

**В аудите.** Находки помечаются ID техник и мер ATLAS — для клиентов, мыслящих категориями threat intel.
