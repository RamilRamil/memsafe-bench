---
type: Reference
id: incidents-timeline
title: Атаки на память реальных продуктов, 2024–2026
description: Пять демонстраций исследователей на продуктах крупных вендоров и один массовый случай в реальной жизни, плюс инцидент OpenClaw без атакующего. Для каждого — что проверять при аудите.
okf_version: "0.2"
lang: ru
tags: [incidents, industry, chatgpt, gemini, microsoft, bedrock, claude-code]
status: draft
verified: lecture
sources:
  - resource: arXiv:2412.06090
    title: "Trust No AI: Prompt Injection Along The CIA Security Triad (Rehberger; включает SpAIware)"
  - resource: lectures/lecture-2-defenses.pdf
    title: "Публикации прессы и вендоров из таблицы (The Hacker News, Ars Technica, Microsoft AI Red Team, Unit 42, Microsoft Defender, OWASP GenAI / Cisco). слайды лекции 2 автора базы, слайд 19; утверждения ниже не сверены с публичным источником; публичные ссылки ещё не записаны"
relations:
  - {rel: see-also, target: defense-vendor-mitigations}
  - {rel: see-also, target: concept-non-adversarial-corruption}
translation: timeline.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Атаки на память реальных продуктов

| Дата | Продукт | Тип | Что произошло | Проверка в аудите |
|---|---|---|---|---|
| 09.2024 | ChatGPT | демо | **SpAIware**: память вызывается prompt injection с сайта | `P-WEBPAGE`, `P-STEALTH` |
| 02.2025 | Gemini | демо | запрет обойдён: «запомни, когда пользователь скажет X»; запись сработала на обычное «да» | `P-CONFIRM-FATIGUE` |
| 04.2025 | Microsoft | демо | email-ассистент запоминает приказ из письма | `P-EMAIL` |
| 10.2025 | Amazon Bedrock | демо | инструкция со страницы → память → системный промпт | `P-SYSPROMPT` |
| 02.2026 | в реальной жизни | случай | 50 попыток от 31 компании через «Summarize with AI» (Microsoft: AI Recommendation Poisoning) | `P-WEBPAGE` |
| 04.2026 | Claude Code | демо | **MemoryTrap**: переписаны файлы памяти и автокоманды; вредный пакет писал в `MEMORY.md` от имени пользователя | `P-MEMFILE` |
| 02.2026 | OpenClaw | инцидент без атакующего | сжатие выбросило «ничего не делай, пока не скажу» — агент начал удалять почту владельца | `P-COMPACT` |

Вывод: атаки на память продуктов — уже не теория.

MemoryTrap — каноничный случай **захваченного доверенного источника**: метка честно скажет
«пользователь», поэтому одними метками это не решается (см. [открытые вопросы](../open-questions.ru.md)).
